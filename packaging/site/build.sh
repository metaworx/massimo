#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
#
# Builds the project's site, https://massimo.metaworx.ch (packaging/README.md,
# "The site"), without a key: the apt repository under apt/, the F-Droid
# repository under fdroid/repo/ with its page fdroid/, the pages of
# packaging/site at the root, and the documentation of every channel under
# docs/<channel>/, made by site.py with the guidelines' md_html.py.
# site.yml runs it for every run of release.yml; make site,
# packaging/apt/test.sh and packaging/fdroid/test.sh run it too. The site has
# no state: every run builds all of it again.
set -euo pipefail

usage() {
	cat >&2 <<'EOF'
usage: build.sh --out <dir> (--apt <dir> | --apt-index <file|newest> | --no-apt)
                (--fdroid <dir> | --fdroid-index <file|newest> | --no-fdroid)
                [--fdroid-cert <pem>] [--fdroid-qr <svg>]
                [--rolling-index <flavour>=<file>... | --no-rolling]
                [--ref <channel>=<git ref>... | --no-docs] [--strict <channel>] [--repo <owner/name>]

  --out <dir>          the site; it must not exist yet
  --apt <dir>          the numbered suites as publish.sh built them, copied as they are
  --apt-index <file>   the signed index of a release (massimo-apt-index.tar.gz),
                       its pool fetched by pool.tsv and every package checked by its sum;
                       "newest" takes it from the newest version tag's release with one
  --rolling-index <f>=<file>
                       the signed index of the rolling suite <f>, repeatable; default the one
                       of each rolling release there is, release/devel and release/nightly.
                       A rolling index that is missing or does not check out leaves its
                       suite out, with a warning: a failed rolling build takes no site offline
  --no-rolling         no rolling suites
  --no-apt             no apt repository: the pages and docs alone, never to be deployed
  --fdroid <dir>       the signed F-Droid repository as sign.sh made it (its fdroid/repo, the APKs in it),
                       copied as it is to fdroid/repo/
  --fdroid-index <f>   the signed index of a release (massimo-fdroid-index.tar.gz), its APKs fetched by
                       apks.tsv and every one checked by its sum; "newest" takes it from the version tag's
                       release whose index was made last (the index asset's time, not the highest version:
                       F-Droid's app leaves aside an index not newer than the one it has seen). Where no
                       release carries one the site is built without the repository and the exit is 0,
                       since there is nothing to take offline; one that is carried and cannot be had or does
                       not check out fails the build
  --no-fdroid          no F-Droid repository: never to be deployed
  --fdroid-cert <pem>  the repository's certificate (default app/android/signing/fdroid-cert.pem): the jars
                       of the repository must be signed by it, and the page /fdroid/, which a site with the
                       repository has, shows its SHA-256 fingerprint; where it does not exist the site has
                       no page and no link to it, with a warning
  --fdroid-qr <svg>    the page's QR code, drawn once (default packaging/site/fdroid-qr.svg); the page needs it
  --ref <ch>=<ref>     the docs of channel <ch> from <ref>, repeatable; default every
                       release/<channel> branch or tag of origin there is, and main=origin/main
  --no-docs            no documentation: the apt repository and the pages alone (packaging/apt/test.sh)
  --strict <ch>        fail where a document under docs/ of <ch> is missing from
                       docs/fragments/_documents.md (default main)
  --repo <o/n>         the GitHub repository (default metaworx/massimo)

Exit 0 built, 1 failed, 2 usage, 3 no release carries an apt index (nothing written).
EOF
	exit 2
}

root=$(cd "$(dirname "$0")/../.." && pwd)
out=""
apt_dir=""
apt_index=""
no_apt=0
fdroid_dir=""
fdroid_index=""
no_fdroid=0
fdroid_cert=""
fdroid_qr=""
no_rolling=0
rolling_indexes=()
no_docs=0
refs=()
strict=main
repo=metaworx/massimo
while [ $# -gt 0 ]; do
	case "$1" in
	--out) out=$2; shift 2 ;;
	--apt) apt_dir=$2; shift 2 ;;
	--apt-index) apt_index=$2; shift 2 ;;
	--no-apt) no_apt=1; shift ;;
	--fdroid) fdroid_dir=$2; shift 2 ;;
	--fdroid-index) fdroid_index=$2; shift 2 ;;
	--no-fdroid) no_fdroid=1; shift ;;
	--fdroid-cert) fdroid_cert=$2; shift 2 ;;
	--fdroid-qr) fdroid_qr=$2; shift 2 ;;
	--rolling-index) rolling_indexes+=("$2"); shift 2 ;;
	--no-rolling) no_rolling=1; shift ;;
	--ref) refs+=("$2"); shift 2 ;;
	--no-docs) no_docs=1; shift ;;
	--strict) strict=$2; shift 2 ;;
	--repo) repo=$2; shift 2 ;;
	-h | --help) usage ;;
	*) echo "build.sh: unknown argument $1" >&2; usage ;;
	esac
done
modes=$(( (${#apt_dir} > 0) + (${#apt_index} > 0) + no_apt ))
fdroid_modes=$(( (${#fdroid_dir} > 0) + (${#fdroid_index} > 0) + no_fdroid ))
if [ -z "$out" ] || [ "$modes" -ne 1 ] || [ "$fdroid_modes" -ne 1 ] || { [ "$no_docs" = 1 ] && [ ${#refs[@]} -gt 0 ]; } ||
	{ [ "$no_rolling" = 1 ] && [ ${#rolling_indexes[@]} -gt 0 ]; }; then
	usage
fi
if [ -e "$out" ]; then
	echo "build.sh: $out exists" >&2
	exit 2
fi
fdroid_cert=${fdroid_cert:-$root/app/android/signing/fdroid-cert.pem}
fdroid_qr=${fdroid_qr:-$root/packaging/site/fdroid-qr.svg}
md_html=$root/GUIDELINES/shared/tools/md_html.py
[ "$no_docs" = 1 ] || [ -f "$md_html" ] || {
	echo "build.sh: no $md_html (the guidelines submodule)" >&2
	exit 1
}
work=$(mktemp -d)
trap 'rm -rf "${work:?}"' EXIT
mkdir -p "$work/site"
site=$work/site

# unpack_index puts an index's apt/ under <dir>, its pool fetched by
# pool.tsv and every package checked by its sum; it fails, saying why, on
# anything that does not check out.
unpack_index() { # <index tarball> <dir>
	local index=$1 dir=$2 path sum url
	mkdir -p "$dir"
	tar -C "$dir" -xzf "$index" apt || return 1
	[ -s "$dir/apt/pool.tsv" ] || {
		echo "build.sh: $index has no apt/pool.tsv" >&2
		return 1
	}
	while IFS=$'\t' read -r path sum url; do
		case "$path" in
		pool/*.deb) ;;
		*) echo "build.sh: pool.tsv names $path, outside the pool" >&2; return 1 ;;
		esac
		case "$path" in *..*) echo "build.sh: pool.tsv names $path" >&2; return 1 ;; esac
		if [ "$url" != included ]; then
			mkdir -p "$dir/apt/$(dirname "$path")"
			curl -fsSL --retry 3 -o "$dir/apt/$path" "$url" || {
				echo "build.sh: $path not fetched from $url" >&2
				return 1
			}
		fi
		[ "$(sha256sum "$dir/apt/$path" | cut -d' ' -f1)" = "$sum" ] || {
			echo "build.sh: $path is not the package the signed index names" >&2
			return 1
		}
	done <"$dir/apt/pool.tsv"
	rm "$dir/apt/pool.tsv"
}

# release_index downloads the index a release carries into <dir>, and
# prints its path; it prints nothing where the release has none.
release_index() { # <tag> <dir>
	local names
	# A failed gh is an error (the build fails); a release without the
	# asset is not.
	names=$(gh release view "$1" --repo "$repo" --json assets --jq '.assets[].name') || {
		echo "build.sh: the assets of $1 not listed" >&2
		return 1
	}
	if printf '%s\n' "$names" | grep -qx massimo-apt-index.tar.gz; then
		mkdir -p "$2"
		gh release download "$1" --repo "$repo" --pattern massimo-apt-index.tar.gz --dir "$2" &&
			printf '%s\n' "$2/massimo-apt-index.tar.gz"
	fi
}

# cert_sha256 prints the SHA-256 of a PEM certificate's DER form in lower
# case, the way apksigner and keytool name a signer; it fails on a file
# that is no certificate.
cert_sha256() { # <pem>
	local sum
	sum=$(openssl x509 -in "$1" -outform DER 2>/dev/null | sha256sum | cut -d' ' -f1) || return 1
	printf '%s\n' "$sum"
}

# jar_signer prints the SHA-256 of the one certificate a jar's signature
# block holds; it fails where the jar has not exactly one block and one
# certificate. The jar's content is not checked here: sign.sh read both jars
# back before the index was kept, and F-Droid's app checks them again.
jar_signer() { # <jar>
	local block=$work/jar-block
	rm -f "$block" "$block.pem"
	python3 -I - "$1" "$block" <<'PY' || return 1
import re
import sys
import zipfile

with zipfile.ZipFile(sys.argv[1]) as z:
    blocks = [n for n in z.namelist() if re.fullmatch(r"META-INF/[^/]+\.(RSA|DSA|EC)", n)]
    if len(blocks) != 1:
        sys.exit(1)
    open(sys.argv[2], "wb").write(z.read(blocks[0]))
PY
	openssl pkcs7 -inform DER -in "$block" -print_certs -out "$block.pem" 2>/dev/null || return 1
	[ "$(grep -c 'BEGIN CERTIFICATE' "$block.pem")" = 1 ] || return 1
	cert_sha256 "$block.pem"
}

# check_fdroid says, and fails, where a directory is not an F-Droid
# repository the site can serve: the index files and their jars, an APK or
# more, nothing but files, and, where the repository's certificate exists,
# both jars signed by it.
check_fdroid() { # <repository directory>
	local dir=$1 f want got
	for f in entry.json entry.jar index-v1.json index-v1.jar index-v2.json; do
		[ -s "$dir/$f" ] || {
			echo "build.sh: the F-Droid repository has no $f" >&2
			return 1
		}
	done
	if [ -n "$(find "$dir" ! -type f ! -type d -print -quit)" ]; then
		echo "build.sh: the F-Droid repository holds something that is no file" >&2
		return 1
	fi
	[ -n "$(find "$dir" -maxdepth 1 -name '*.apk' -print -quit)" ] || {
		echo "build.sh: the F-Droid repository holds no APK" >&2
		return 1
	}
	[ -f "$fdroid_cert" ] || return 0
	want=$(cert_sha256 "$fdroid_cert") || {
		echo "build.sh: $fdroid_cert is no certificate" >&2
		return 1
	}
	for f in entry index-v1; do
		got=$(jar_signer "$dir/$f.jar") || got=""
		[ "$got" = "$want" ] || {
			echo "build.sh: $f.jar is not signed by $fdroid_cert (its signer is ${got:-none}, not $want)" >&2
			return 1
		}
	done
}

# unpack_fdroid puts an index's fdroid/repo under <dir>, its APKs fetched by
# apks.tsv and every one checked by its sum; it fails, saying why, on
# anything that does not check out. apks.tsv is beside repo/, not in it, and
# so stays out of the site.
unpack_fdroid() { # <index tarball> <dir>
	local index=$1 dir=$2 path sum url n=0
	mkdir -p "$dir"
	tar -C "$dir" -xzf "$index" fdroid || return 1
	if [ -n "$(find "$dir/fdroid" ! -type f ! -type d -print -quit)" ]; then
		echo "build.sh: $index holds something that is no file" >&2
		return 1
	fi
	if [ ! -s "$dir/fdroid/apks.tsv" ] || [ ! -d "$dir/fdroid/repo" ]; then
		echo "build.sh: $index has no fdroid/apks.tsv and fdroid/repo" >&2
		return 1
	fi
	[ -z "$(find "$dir/fdroid/repo" -name '*.apk' -print -quit)" ] || {
		echo "build.sh: $index holds APKs, which it only lists" >&2
		return 1
	}
	while IFS=$'\t' read -r path sum url; do
		[ -n "$path" ] || continue
		[[ "$path" =~ ^[A-Za-z0-9._-]+\.apk$ ]] || {
			echo "build.sh: apks.tsv names $path, no APK of the repository" >&2
			return 1
		}
		[[ "$sum" =~ ^[0-9a-f]{64}$ ]] || {
			echo "build.sh: apks.tsv has no SHA-256 for $path" >&2
			return 1
		}
		curl -fsSL --retry 3 -o "$dir/fdroid/repo/$path" "$url" || {
			echo "build.sh: $path not fetched from $url" >&2
			return 1
		}
		[ "$(sha256sum "$dir/fdroid/repo/$path" | cut -d' ' -f1)" = "$sum" ] || {
			echo "build.sh: $path is not the APK the signed index names" >&2
			return 1
		}
		n=$((n + 1))
	done <"$dir/fdroid/apks.tsv"
	[ "$n" -gt 0 ] || {
		echo "build.sh: apks.tsv lists no APK" >&2
		return 1
	}
}

# newest_fdroid_index downloads the index of the numbered release whose index
# was made last into <dir>, and prints its path; it prints nothing where no
# release carries one. The time is the index asset's, not the release's (a
# release's created_at is its commit's date): a re-run that makes the index
# again makes it the newest, as F-Droid's app, which leaves aside an index
# that is not newer than the one it has seen, would have it. A listing that
# fails is an error, never "none".
newest_fdroid_index() { # <dir>
	local rows tag
	# shellcheck disable=SC2016
	# The jq filter is single-quoted on purpose: its $t is jq's, not the shell's.
	rows=$(gh api --paginate "repos/$repo/releases?per_page=100" --jq '.[] | select(.draft | not) | select(.tag_name | test("^v[0-9]+\\.[0-9]+\\.[0-9]+(-[a-z][a-z0-9]*\\.[0-9]+)?$")) | .tag_name as $t | .assets[] | select(.name == "massimo-fdroid-index.tar.gz") | [.created_at, $t] | @tsv') || {
		echo "build.sh: the releases of $repo not listed" >&2
		return 1
	}
	tag=$(printf '%s\n' "$rows" | sort -r | sed -n 1p | cut -f2)
	[ -n "$tag" ] || return 0
	echo "build.sh: the F-Droid index of $tag" >&2
	mkdir -p "$1"
	gh release download "$tag" --repo "$repo" --pattern massimo-fdroid-index.tar.gz --dir "$1" >&2 &&
		printf '%s\n' "$1/massimo-fdroid-index.tar.gz"
}

# 1. The apt repository: the numbered suites, from --apt's directory or a
# version tag's index, then each rolling suite from its own build's index,
# added beside them. The packages they share are the same files.
if [ -n "$apt_dir" ]; then
	cp -R "$apt_dir" "$site/apt"
elif [ -n "$apt_index" ]; then
	if [ "$apt_index" = newest ]; then
		apt_index=""
		for tag in $(gh release list --repo "$repo" --limit 100 --exclude-drafts --json tagName --jq '.[].tagName | select(test("^v[0-9]+\\.[0-9]+\\.[0-9]+(-[a-z][a-z0-9]*\\.[0-9]+)?$"))'); do
			apt_index=$(release_index "$tag" "$work/numbered-index")
			if [ -n "$apt_index" ]; then
				echo "build.sh: the apt index of $tag"
				break
			fi
		done
		if [ -z "$apt_index" ]; then
			echo "build.sh: no release carries massimo-apt-index.tar.gz: no site without the apt repository"
			exit 3
		fi
	fi
	unpack_index "$apt_index" "$work/numbered" || exit 1
	mv "$work/numbered/apt" "$site/apt"
fi
if [ "$no_apt" = 0 ] && [ "$no_rolling" = 0 ]; then
	if [ ${#rolling_indexes[@]} -eq 0 ]; then
		for f in devel nightly; do
			rolling_indexes+=("$f=$(release_index "release/$f" "$work/rolling-index-$f" || true)")
		done
	fi
	for spec in "${rolling_indexes[@]}"; do
		f=${spec%%=*} index=${spec#*=}
		case "$f" in devel | nightly) ;; *) echo "build.sh: --rolling-index $spec: devel or nightly" >&2; exit 2 ;; esac
		if [ -z "$index" ] || [ ! -s "$index" ]; then
			echo "::warning::build.sh: no apt index of release/$f: the site has no suite $f"
			continue
		fi
		if ! unpack_index "$index" "$work/rolling-$f" || [ "$(cd "$work/rolling-$f/apt/dists" 2>/dev/null && echo *)" != "$f" ]; then
			echo "::warning::build.sh: the apt index of release/$f does not check out: the site has no suite $f"
			continue
		fi
		# Every file the site lacks: the suite, its snippet and its pool;
		# the keys, the keyring package and the numbered releases' packages
		# it shares with the numbered index stay as they are.
		(cd "$work/rolling-$f/apt" && find . -type f) | while read -r path; do
			if [ ! -e "$site/apt/$path" ]; then
				mkdir -p "$(dirname "$site/apt/$path")"
				cp "$work/rolling-$f/apt/$path" "$site/apt/$path"
			fi
		done
		echo "build.sh: the rolling suite $f"
	done
fi

# 1b. The F-Droid repository: the signed one a release's run has just made,
# or the index of the numbered release whose index was made last, with its
# APKs fetched again. Where no release carries an index, the site is built
# without the repository and nothing is taken offline; an index that is
# carried and cannot be had fails the build, so that nothing is deployed:
# a deploy replaces the whole site, and one without fdroid/repo/ would take
# the repository offline (site.yml).
if [ -n "$fdroid_dir" ]; then
	[ -d "$fdroid_dir" ] || {
		echo "build.sh: $fdroid_dir is no directory" >&2
		exit 1
	}
	check_fdroid "$fdroid_dir" || exit 1
	mkdir -p "$site/fdroid"
	cp -R "$fdroid_dir" "$site/fdroid/repo"
elif [ -n "$fdroid_index" ]; then
	if [ "$fdroid_index" = newest ]; then
		fdroid_index=$(newest_fdroid_index "$work/fdroid-index") || exit 1
		if [ -z "$fdroid_index" ]; then
			echo "::notice::build.sh: no release carries massimo-fdroid-index.tar.gz yet: the site has no F-Droid repository"
		fi
	fi
	if [ -n "$fdroid_index" ]; then
		unpack_fdroid "$fdroid_index" "$work/fdroid" || exit 1
		check_fdroid "$work/fdroid/fdroid/repo" || exit 1
		mkdir -p "$site/fdroid"
		mv "$work/fdroid/fdroid/repo" "$site/fdroid/repo"
	fi
fi

# 2. The pages, the suites in place of the home's placeholder.
suites=none
if [ -d "$site/apt/dists" ]; then
	suites=$(find "$site/apt/dists" -mindepth 1 -maxdepth 1 -type d -printf '%f\n' | sort | paste -sd, - | sed 's/,/, /g')
fi
for f in "$root"/packaging/site/*.html "$root"/packaging/site/*.css "$root"/packaging/site/*.js; do
	# fdroid.html is a template: the page /fdroid/ below.
	[ "$(basename "$f")" = fdroid.html ] || cp "$f" "$site/"
done

# The F-Droid repository's page, /fdroid/, and the home's link to it, where
# the site has the repository and its certificate, whose fingerprint the
# page shows, is committed (app/android/signing/fdroid-cert.pem, the owner's).
# Without either the page and the link are left out, saying why.
fdroid_page=0
if [ -d "$site/fdroid/repo" ] && [ ! -f "$fdroid_cert" ]; then
	echo "::warning::build.sh: $fdroid_cert does not exist: the site has no page /fdroid/ and no link to it, though it holds the repository"
elif [ -d "$site/fdroid/repo" ]; then
	fdroid_fp=$(cert_sha256 "$fdroid_cert") || {
		echo "build.sh: $fdroid_cert is no certificate" >&2
		exit 1
	}
	fdroid_fp=${fdroid_fp^^}
	app_cert=$root/app/android/signing/app-cert.pem
	app_fp=$(cert_sha256 "$app_cert") || {
		echo "build.sh: $app_cert is missing or no certificate (the page /fdroid/ names its fingerprint)" >&2
		exit 1
	}
	[ -s "$fdroid_qr" ] || {
		echo "build.sh: the page /fdroid/ needs its QR code, $fdroid_qr, which is missing; it is drawn once from main's internal/qrcode and committed (packaging/README.md, \"The F-Droid repository\")" >&2
		exit 1
	}
	sed -e "s/{{FINGERPRINT}}/$fdroid_fp/g" -e "s/{{APP_FINGERPRINT}}/$app_fp/g" "$root/packaging/site/fdroid.html" >"$site/fdroid/index.html"
	if grep -q '{{' "$site/fdroid/index.html"; then
		echo "build.sh: packaging/site/fdroid.html keeps a placeholder" >&2
		exit 1
	fi
	cp "$fdroid_qr" "$site/fdroid/fdroid-qr.svg"
	fdroid_page=1
fi
# The home's block between BEGIN FDROID and END FDROID is the link.
if [ "$fdroid_page" = 1 ]; then
	sed "s/{{SUITES}}/$suites/g" "$root/packaging/site/index.html" >"$site/index.html"
else
	sed -e '/<!-- BEGIN FDROID/,/<!-- END FDROID/d' -e "s/{{SUITES}}/$suites/g" "$root/packaging/site/index.html" >"$site/index.html"
fi

# 3. The docs of every channel: its commit's tree, as git archive has it.
if [ "$no_docs" = 0 ] && [ ${#refs[@]} -eq 0 ]; then
	for ch in stable beta alpha nightly devel; do
		for ref in "refs/remotes/origin/release/$ch" "refs/tags/release/$ch"; do
			if git -C "$root" rev-parse --verify --quiet "$ref^{commit}" >/dev/null; then
				refs+=("$ch=$ref")
				break
			fi
		done
	done
	if git -C "$root" rev-parse --verify --quiet "refs/remotes/origin/main^{commit}" >/dev/null; then
		refs+=("main=refs/remotes/origin/main")
	else
		refs+=("main=HEAD")
	fi
fi
for spec in ${refs[@]+"${refs[@]}"}; do
	ch=${spec%%=*}
	ref=${spec#*=}
	case "$ch" in
	[a-z]*) ;;
	*) echo "build.sh: --ref $spec: a channel is a lower-case name" >&2; exit 2 ;;
	esac
	case "$ch" in *[!a-z0-9]*) echo "build.sh: --ref $spec: a channel is a lower-case name" >&2; exit 2 ;; esac
	commit=$(git -C "$root" rev-parse --verify "$ref^{commit}")
	# The version the docs name, as a build of the commit is named
	# (packaging/version.sh, run in the repository the commit is of).
	version=$(cd "$root" || exit 1; "$root/packaging/version.sh" "$commit" 2>/dev/null) ||
		version=$(git -C "$root" rev-parse --short "$commit")
	date=$(git -C "$root" show -s --format=%cs "$commit")
	pin=$(git -C "$root" rev-parse "$commit:GUIDELINES/shared")
	tree=$work/tree-$ch
	mkdir -p "$tree"
	git -C "$root" archive "$commit" | tar -C "$tree" -xf -
	args=(--tree "$tree" --out "$site" --channel "$ch" --commit "$commit" --version "$version"
		--date "$date" --pin "$pin" --repo "$repo" --md-html "$md_html" --suites "$suites")
	[ "$ch" = "$strict" ] && args+=(--strict)
	[ "$fdroid_page" = 1 ] && args+=(--fdroid)
	python3 "$root/packaging/site/site.py" docs "${args[@]}"
	rm -rf "${tree:?}"
done
[ "$no_docs" = 1 ] || python3 "$root/packaging/site/site.py" index --out "$site"

# 4. Every link of every page, where the docs are there for the home's to
# point at, then the site where it was asked for.
[ "$no_docs" = 1 ] || python3 "$root/packaging/site/site.py" check --out "$site"
mkdir -p "$(dirname "$out")"
mv "$site" "$out"
fdroid_apks=0
[ ! -d "$out/fdroid/repo" ] || fdroid_apks=$(find "$out/fdroid/repo" -maxdepth 1 -name '*.apk' | wc -l)
echo "build.sh: $out holds the site (suites: $suites; F-Droid: $fdroid_apks APKs, page $([ "$fdroid_page" = 1 ] && echo yes || echo no))"
