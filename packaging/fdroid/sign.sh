#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
#
# Signs the project's own F-Droid repository (AP MobileApp v2.0, Blocks 23, 24
# and 7; packaging/README.md, "The F-Droid repository"): the index publish.sh made
# without a key is checked again, here, where the key is, and then signed
# with it. It needs no fdroidserver: the index is signed as `fdroid
# signindex` signs it, entry.json into entry.jar by apksigner (the JAR
# signature alone, for Android 6 and 7's algorithms) and index-v1.json into
# index-v1.jar by jarsigner (SHA1withRSA, SHA1 digests, which the old clients
# of that index read), and both are read back. Nothing the first job made is
# trusted: a bad package there can spoil a text, and cannot slip an app in.
#
# Run it once the first job's repository (publish.sh --out) is here, in the
# job that holds the repository key. The key is the keystore's alone; its
# password is FDROID_KS_PASS in the environment, never on a command line:
# the script takes it out of the environment at once and gives it to the three
# programs that sign or open the keystore alone (keytool, apksigner sign and
# jarsigner), so that gh, openssl, python3, aapt2 and the rest never see it.
#
# Two kinds (--kind): the NUMBERED repository and the ROLLING one (the nightly
# and devel builds), the same checks under a profile (lib.sh). Each holds the
# app and, where a release carries it, the add-on Massimo Server: two packages,
# every check run for each, the add-on's APK signed like the app's and with the
# versionCode of its release's app where both are in. The numbered
# APKs stay on their versioned releases; the rolling releases are replaced in
# place by every build, so a push can have replaced them between publish.sh
# and this run. Where the line lies, for the rolling repository:
#   - TAMPER fails the run (exit status 1, nothing written): anything wrong with
#     what the first job handed over, taken by itself, which no honest run
#     makes: an APK that is not the list's by its sum, of another signer or
#     package, with another versionCode or versionName than the index says, a
#     list that is not choose-rolling.sh's rule on its own APKs, a field or
#     address or request a client must not be given, a stale or future-dated
#     index, a link, a file the list does not name; anything wrong with a
#     release itself (a SHA256SUMS the rolling key did not sign, an APK of its
#     that fails the checks); a keystore that is not the committed certificate's,
#     or a key, certificate or release key of the numbered repository.
#   - DRIFT warns (exit status 0, nothing signed, nothing written): only that
#     the releases are not what the index was made from. Every APK of the index
#     passed every check by itself first, and what differs is which build is
#     the release's now: a listed APK is not the one a release's signed
#     SHA256SUMS names now, a listed build's release carries none now, or the
#     rule on the builds the releases carry now keeps other builds than the
#     index holds. TAMPER is looked for first, so that a bad index is never
#     passed off as a late one; and what is signed is only what the releases
#     name now, so that an older genuine build cannot be put into a signed index.
#     Two more lines, both in step 2b: a read of the releases that fails is made
#     again after FDROID_RACE_WAIT seconds (60), since the other flavour's job
#     replaces the files of its release one by one, and it is a fault only where
#     it fails again with the files unchanged; and an index that does not hold what
#     the releases carry is drift only where a release file is newer than the
#     index (less 10 minutes), otherwise the releases have not moved and the
#     index is not theirs: a fault.
# The numbered kind has no drift: a numbered release's APK stays what it is, and a
# release published in between is a refusal (see step 2).
set -euo pipefail

FD_PROG=sign.sh
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
# shellcheck source=packaging/fdroid/lib.sh
. "$here/lib.sh"

usage() {
	cat >&2 <<'EOF'
usage: sign.sh [--kind numbered|rolling] --in <dir> --out <dir> --keystore <p12> [--cert <pem>] [--alias <alias>]
               [--app-cert <pem>] [--release-key <pem>] [--repo <owner/name>]
               [--repo-url <url>] [--index-asset <file>]

  --kind <kind>        numbered (the default) or rolling: the app ch.metaworx.massimo.nightly from release/nightly
                       and release/devel
  --in <dir>           what publish.sh --out made: repo/ and apks.tsv
  --out <dir>          <dir>/fdroid/repo is the signed repository, with the APKs, which a site serves,
                       and <dir>/fdroid/apks.tsv the list of the APKs, which is not served (numbered: path
                       under repo/, SHA-256 and the download URL of the release asset; rolling: path and
                       SHA-256); <dir>/fdroid must not exist yet
  --keystore <p12>     the PKCS#12 keystore holding the repository key; its password is FDROID_KS_PASS
  --alias <alias>      the key's alias in it (default fdroid, rolling: fdroid-rolling)
  --cert <pem>         the committed certificate of the repository key (default
                       app/android/signing/fdroid-cert.pem, rolling: app/android/signing/fdroid-rolling-cert.pem):
                       a keystore whose certificate is another is refused, and nothing is signed
  --app-cert <pem>     the certificate every APK must be signed by (default app/android/signing/app-cert.pem,
                       rolling: app/android/signing/rolling-cert.pem)
  --release-key <pem>  the release key that signs SHA256SUMS (default internal/update/release-key.pem,
                       rolling: internal/update/rolling-key.pem)
  --repo <o/n>         the GitHub repository the releases come from (default metaworx/massimo)
  --repo-url <url>     the repository's address, which the index must carry (default
                       https://massimo.metaworx.ch/fdroid/repo, rolling:
                       https://massimo.metaworx.ch/fdroid/rolling/repo)
  --index-asset <f>    also write the signed index as a tarball, the release asset
                       massimo-fdroid-index.tar.gz (rolling: massimo-fdroid-rolling-index.tar.gz), for a site
                       built without the key: fdroid/repo/ without the APKs, and fdroid/apks.tsv, from which
                       the site fetches each APK by its URL and checks its SHA-256; rolling: with the
                       APKs, which no address of the release keeps good

Checked again before it signs, numbered: which releases are in it, of the app and of the add-on (the
releases of --repo are listed here, as publish.sh lists them, and choose-versions.sh's rule is run on them:
apks.tsv must name exactly those, each by the release asset's own URL; a release published since publish.sh
ran fails this, and the run is made again); every APK of apks.tsv against its release's SHA256SUMS, fetched
here and verified with the release key, its package, the one signer, and its versionCode and versionName,
which the index must carry, and its name; the index of fdroid update named by entry.json, with the sum it
names, listing those APKs and no other package, address or request, with timestamps at most 7 days in the
past and 1 hour in the future (the job takes an index about an hour old, or one up to a day old where it is
run again alone within its artifact's day), each package's newest stable release as its suggested version
(and no other as one) and no file but the APKs; and no link among the index files, the list and the APKs.
Signed: entry.jar and index-v1.jar, read back with apksigner and jarsigner against --cert.

Checked again before it signs, rolling: every APK of the list, which is in repo/, by itself, trusting nothing of
the first job: its SHA-256 against the list, the package, the one signer (--app-cert), its versionCode and
versionName, which the index must carry, and its name; the builds the list holds against choose-rolling.sh's
rule on their versionCodes (the nightly always, the devel only above it); the index as above, the nightly
as the suggested version and the devel above it as an unstable update. Any of that failing fails the run. Then
the releases as they are now: each listed APK's SHA-256 against the signed SHA256SUMS of its release (the
rolling key), and the rule again on the builds the releases carry now (an APK the list leaves out is fetched
and checked, to know its versionCode). Where the releases have moved on since publish.sh ran, the run warns
and signs nothing, with an exit status of 0, and writes neither --out nor --index-asset. That is so where
a release file (SHA256SUMS, an APK) is newer than the index, less 10 minutes, or where the releases were
being replaced while they were read: a read that fails is made again after FDROID_RACE_WAIT seconds
(60) and counts as a fault only if it fails again with the files of the releases unchanged. An index that
does not hold what the releases carry, with no file of them newer than the index, fails it; so does a
SHA256SUMS that the rolling key did not sign, or an APK that fails the checks, which stay as they are.

Needs gh, openssl, python3, keytool, jarsigner, tar and gzip, and the SDK's apksigner and aapt2
(BUILD_TOOLS, or ANDROID_HOME's build-tools/36.0.0).
EOF
	exit 2
}

kind=numbered
in=""
out=""
ks=""
alias=""
cert=""
app_cert=""
release_key=""
repo=metaworx/massimo
repo_url=""
index_asset=""
while [ $# -gt 0 ]; do
	case "$1" in
	--kind) kind=${2:?--kind needs numbered or rolling}; shift 2 ;;
	--in) in=${2:?--in needs a directory}; shift 2 ;;
	--out) out=${2:?--out needs a directory}; shift 2 ;;
	--keystore) ks=${2:?--keystore needs a file}; shift 2 ;;
	--alias) alias=${2:?--alias needs a name}; shift 2 ;;
	--cert) cert=${2:?--cert needs a file}; shift 2 ;;
	--app-cert) app_cert=${2:?--app-cert needs a file}; shift 2 ;;
	--release-key) release_key=${2:?--release-key needs a file}; shift 2 ;;
	--repo) repo=${2:?--repo needs owner/name}; shift 2 ;;
	--repo-url) repo_url=${2:?--repo-url needs a URL}; shift 2 ;;
	--index-asset) index_asset=${2:?--index-asset needs a file}; shift 2 ;;
	-h | --help) usage ;;
	*) echo "sign.sh: unknown argument $1" >&2; usage ;;
	esac
done
if [ -z "$in" ] || [ -z "$out" ] || [ -z "$ks" ]; then
	usage
fi
# The kind's own, where an option is not given.
fd_profile "$kind"
: "${alias:=$FD_ALIAS}"
: "${cert:=$root/$FD_CERT_REL}"
: "${app_cert:=$root/$FD_APP_CERT_REL}"
: "${release_key:=$root/$FD_RELEASE_KEY_REL}"
: "${repo_url:=$FD_REPO_URL}"
[[ "$repo" =~ ^[A-Za-z0-9._-]+/[A-Za-z0-9._-]+$ ]] || fd_die "--repo $repo is no owner/name"
[[ "$repo_url" =~ ^https?://[A-Za-z0-9._:/@-]+$ ]] || fd_die "--repo-url $repo_url is no plain URL"
[ -n "${FDROID_KS_PASS:-}" ] || fd_die "FDROID_KS_PASS is empty"
# The password is kept in a variable of the shell and left out of the
# environment, which every program started here would be given: with_pass
# hands it to the one command that opens the keystore, and to none other.
ks_pass=$FDROID_KS_PASS
unset FDROID_KS_PASS
with_pass() { FDROID_KS_PASS=$ks_pass "$@"; }
for f in "$ks" "$cert" "$app_cert" "$release_key"; do
	[ -f "$f" ] || fd_die "$f is missing"
done
# One kind never takes the other's keys.
fd_not_other_kind --cert "$cert" "$root/$FD_OTHER_CERT_REL"
fd_not_other_kind --app-cert "$app_cert" "$root/$FD_OTHER_APP_CERT_REL"
fd_not_other_kind --release-key "$release_key" "$root/$FD_OTHER_RELEASE_KEY_REL"
[ -d "$in/repo" ] || fd_die "$in/repo is missing"
# What the first job made is read and copied as plain files: a link would
# be followed to whatever it names, here, where the key is.
for f in "$in/apks.tsv" "$in/repo/entry.json" "$in/repo/index-v1.json" "$in/repo/index-v2.json"; do
	if [ ! -f "$f" ] || [ -L "$f" ]; then
		fd_die "$f is not a plain file (it is missing, or a link)"
	fi
done
if [ -e "$out/fdroid" ]; then
	fd_die "$out/fdroid exists"
fi
for tool in gh openssl python3 keytool jarsigner tar gzip sha256sum base64; do
	command -v "$tool" >/dev/null || fd_die "$tool is not installed"
done
bt=$(fd_build_tools)
if [ ! -x "$bt/apksigner" ] || [ ! -x "$bt/aapt2" ]; then
	fd_die "$bt has no apksigner and aapt2"
fi

work=$(mktemp -d)
trap 'rm -rf "${work:?}"' EXIT

# 1. The key is the committed one, or nothing is signed: the keystore's
# certificate under the alias must be --cert, as apt's publish.sh refuses a
# key that is not the committed one. Before anything is made.
fd_require_rsa "$cert"
cert_sum=$(fd_cert_sha256 "$cert")
app_sum=$(fd_cert_sha256 "$app_cert")
with_pass keytool -exportcert -alias "$alias" -keystore "$ks" -storetype PKCS12 -storepass:env FDROID_KS_PASS \
	-file "$work/key-cert.der" >/dev/null 2>"$work/keytool.log" ||
	fd_die "the key $alias is not read from $ks (the password in FDROID_KS_PASS, the alias)"
key_sum=$(sha256sum "$work/key-cert.der" | cut -d' ' -f1)
if [ "$key_sum" != "$cert_sum" ]; then
	fd_die "the key $alias of $ks has the certificate $key_sum, not $cert's ($cert_sum); nothing signed"
fi

repo_in=$in/repo
if [ "$FD_KIND" = numbered ]; then
	# 2. The first job's output again, from the releases. WHICH releases first,
	# of the app and of the add-on: the releases of --repo are listed here, with
	# publish.sh's own list, and choose-versions.sh's rule (D176-E) run on them;
	# apks.tsv must name exactly those that come out, each by the asset's own URL.
	# The first job lists the releases too, and it is not trusted with the choice:
	# it could leave the newest out, keep only old ones, keep a pre-release the
	# rule drops, leave the add-on out or add one, or point a suggested version at
	# an old release with a known flaw. A release published between the two jobs
	# makes the lists differ: that is a refusal, and the site then keeps the index
	# made last, which is the cost of not trusting the first job.
	chosen=()      # "<package> <tag>", each package's newest first
	for pkg in "$FD_PACKAGE" "$FD_ADDON_PACKAGE"; do
		rows=$(fd_chosen_releases "$repo" "$pkg")
		while IFS=$'\t' read -r tag _; do
			[ -z "$tag" ] || chosen+=("$pkg $tag")
		done <<<"$rows"
	done
	declare -A seen=()
	listed_pairs=()
	paths=()
	sums=()
	tags=()
	pkgs=()
	while IFS=$'\t' read -r path total url; do
		[ -n "$path" ] || continue
		if ! [[ "$path" =~ ^[A-Za-z0-9._-]+\.apk$ ]] || ! pkg=$(fd_package_of_apk "$path"); then
			fd_die "apks.tsv names $path, no APK of the repository"
		fi
		tag=$(fd_tag_of_url "$url")
		want_url=$(fd_asset_url "$repo" "$tag" "$(fd_asset_name "$pkg")")
		if [ "$url" != "$want_url" ]; then
			fd_die "apks.tsv: $url is not the asset of the release $tag of $repo ($want_url)"
		fi
		[ -z "${seen[$pkg $tag]:-}" ] || fd_die "apks.tsv names the release $tag twice for $pkg"
		seen[$pkg $tag]=1
		listed_pairs+=("$pkg $tag")
		paths+=("$path")
		sums+=("$total")
		tags+=("$tag")
		pkgs+=("$pkg")
	done <"$in/apks.tsv"
	[ "${#paths[@]}" -gt 0 ] || fd_die "apks.tsv lists no APK"
	if [ "$(printf '%s\n' "${chosen[@]}" | sort)" != "$(printf '%s\n' "${listed_pairs[@]}" | sort)" ]; then
		fd_die "apks.tsv names the releases $(printf '%s; ' "${listed_pairs[@]}")and the rule keeps $(printf '%s; ' "${chosen[@]}")of the releases of $repo now (a release published since publish.sh ran also fails this: sign again from a new run)"
	fi
	# Then each APK: the one its release's signed SHA256SUMS name, of its package
	# and signed by the app's certificate, with the versionCode and versionName
	# that the index has to carry and the name of its versionCode; nothing in
	# repo/ is an APK that the list does not name. A release's add-on has its
	# app's versionCode.
	declare -A code_of_pair=()
	declare -A listed=()
	: >"$work/versions.tsv"
	for i in "${!paths[@]}"; do
		path=${paths[$i]}
		total=${sums[$i]}
		tag=${tags[$i]}
		pkg=${pkgs[$i]}
		if [ ! -f "$repo_in/$path" ] || [ -L "$repo_in/$path" ]; then
			fd_die "$path is not a plain file of $repo_in (it is missing, or a link)"
		fi
		want=$(fd_release_sum "$repo" "$tag" "$release_key" "$work/release/$tag" "$(fd_asset_name "$pkg")")
		got=$(sha256sum "$repo_in/$path" | cut -d' ' -f1)
		if [ "$got" != "$want" ] || [ "$got" != "$total" ]; then
			fd_die "$path has the SHA-256 $got; $tag's signed SHA256SUMS name $want, apks.tsv $total"
		fi
		fd_check_apk "$repo_in/$path" "$app_sum" "$pkg"
		version=$(fd_apk_version "$repo_in/$path")
		read -r code name <<<"$version"
		[ "$path" = "${pkg}_${code}.apk" ] || fd_die "$path is not the name of its versionCode $code"
		code_of_pair[$pkg $tag]=$code
		printf '%s\t%s\t%s\n' "$path" "$code" "$name" >>"$work/versions.tsv"
		listed[$path]=1
	done
	for apk in "$repo_in"/*.apk; do
		if [ -e "$apk" ] && [ -z "${listed[$(basename "$apk")]:-}" ]; then
			fd_die "$(basename "$apk") is in $repo_in and not in apks.tsv"
		fi
	done
	for tag in "${tags[@]}"; do
		app_code=${code_of_pair[$FD_PACKAGE $tag]:-}
		addon_code=${code_of_pair[$FD_ADDON_PACKAGE $tag]:-}
		[ -z "$app_code" ] || [ -z "$addon_code" ] || [ "$app_code" = "$addon_code" ] ||
			fd_die "$tag: the add-on has the versionCode $addon_code, the app $app_code; a release's two have one"
	done
	# The suggested version of a package is its newest stable release's, the
	# first stable tag of the chosen list, which is newest first; none while no
	# release of it is stable.
	declare -A suggested_of=()
	for pair in "${chosen[@]}"; do
		read -r pkg tag <<<"$pair"
		if [ -z "${suggested_of[$pkg]:-}" ] && [[ "$tag" != *-* ]]; then
			suggested_of[$pkg]=${code_of_pair[$pair]}
		fi
	done
	suggested=${suggested_of[$FD_PACKAGE]:-none}
	suggested_addon=${suggested_of[$FD_ADDON_PACKAGE]:-none}

else
	# 2. The rolling repository. The first job's list is path, SHA-256 and
	# the build (nightly or devel); each APK in it is held by itself to
	# everything the numbered repository holds its APKs to, trusting nothing
	# of the first job: that is where a TAMPER fails the run. What the
	# releases are NOW is read after the index passed: that is where DRIFT is
	# found, which warns and signs nothing. The maps are by "<package> <build>".
	declare -A code_of=()
	declare -A sum_of=()
	declare -A listed=()
	paths=()
	sums=()
	flavours=()
	pkgs=()
	while IFS=$'\t' read -r path total flavour; do
		[ -n "$path" ] || continue
		if ! pkg=$(fd_package_of_apk "$path"); then
			fd_die "apks.tsv names $path, no APK of the repository"
		fi
		[[ "$total" =~ ^[0-9a-f]{64}$ ]] || fd_die "apks.tsv: $path has no SHA-256"
		[[ "$flavour" =~ ^(nightly|devel)$ ]] || fd_die "apks.tsv: ${flavour:-nothing} is no rolling build (nightly or devel)"
		[ -z "${code_of[$pkg $flavour]:-}" ] || fd_die "apks.tsv names the build $flavour twice for $pkg"
		code_of[$pkg $flavour]=unread
		paths+=("$path")
		sums+=("$total")
		flavours+=("$flavour")
		pkgs+=("$pkg")
	done <"$in/apks.tsv"
	[ "${#paths[@]}" -gt 0 ] || fd_die "apks.tsv lists no APK"
	: >"$work/versions.tsv"
	for i in "${!paths[@]}"; do
		path=${paths[$i]}
		flavour=${flavours[$i]}
		pkg=${pkgs[$i]}
		if [ ! -f "$repo_in/$path" ] || [ -L "$repo_in/$path" ]; then
			fd_die "$path is not a plain file of $repo_in (it is missing, or a link)"
		fi
		got=$(sha256sum "$repo_in/$path" | cut -d' ' -f1)
		[ "$got" = "${sums[$i]}" ] || fd_die "$path has the SHA-256 $got, apks.tsv ${sums[$i]}"
		fd_check_apk "$repo_in/$path" "$app_sum" "$pkg"
		version=$(fd_apk_version "$repo_in/$path")
		read -r code name <<<"$version"
		[ "$path" = "${pkg}_${code}.apk" ] || fd_die "$path is not the name of its versionCode $code"
		code_of[$pkg $flavour]=$code
		sum_of[$pkg $flavour]=$got
		printf '%s\t%s\t%s\n' "$path" "$code" "$name" >>"$work/versions.tsv"
		listed[$path]=1
	done
	for apk in "$repo_in"/*.apk; do
		if [ -e "$apk" ] && [ -z "${listed[$(basename "$apk")]:-}" ]; then
			fd_die "$(basename "$apk") is in $repo_in and not in apks.tsv"
		fi
	done
	# A build's add-on has its app's versionCode.
	for flavour in nightly devel; do
		app_code=${code_of[$FD_PACKAGE $flavour]:-}
		addon_code=${code_of[$FD_ADDON_PACKAGE $flavour]:-}
		[ -z "$app_code" ] || [ -z "$addon_code" ] || [ "$app_code" = "$addon_code" ] ||
			fd_die "$flavour: the add-on has the versionCode $addon_code, the app $app_code; a build's two have one"
	done
	# The builds the list holds of each package are the rule's on their
	# versionCodes: the nightly, and the devel only above it. The app is always
	# there. The suggested version is the nightly's, whenever the list holds one.
	builds_of() { # <package>: the builds the list holds of it, sorted, on one line
		local i builds=()
		for i in "${!paths[@]}"; do
			[ "${pkgs[$i]}" != "$1" ] || builds+=("${flavours[$i]}")
		done
		printf '%s\n' "${builds[@]}" | sort | tr '\n' ' '
	}
	declare -A have_builds=()
	declare -A suggested_of=()
	for pkg in "$FD_PACKAGE" "$FD_ADDON_PACKAGE"; do
		rule=$(fd_rolling_choose "${code_of[$pkg nightly]:-none}" "${code_of[$pkg devel]:-none}")
		want_builds=$(cut -d' ' -f1 <<<"$rule" | sort | tr '\n' ' ')
		have_builds[$pkg]=$(builds_of "$pkg")
		[ "${want_builds% }" = "${have_builds[$pkg]% }" ] ||
			fd_die "apks.tsv holds the builds ${have_builds[$pkg]% } of $pkg, and the rule keeps ${want_builds% } of those versionCodes"
		suggested_of[$pkg]=${code_of[$pkg nightly]:-none}
	done
	[ -n "${have_builds[$FD_PACKAGE]% }" ] || fd_die "apks.tsv lists no APK of the app"
	suggested=${suggested_of[$FD_PACKAGE]}
	suggested_addon=${suggested_of[$FD_ADDON_PACKAGE]}
fi
python3 -I "$here/check-index.py" --repo "$repo_in" --apks "$in/apks.tsv" --versions "$work/versions.tsv" \
	--suggested "$suggested" --suggested-addon "$suggested_addon" --signer "$app_sum" --address "$repo_url" \
	--kind "$FD_KIND" ||
	fd_die "the index is not the one of the releases"

# 2b. The rolling releases as they are now, against the list: the drift. Only
# an index that passed everything above gets here, so that what differs is
# which build is the release's, and nothing else. Each listed APK's SHA-256
# is the one the release's signed SHA256SUMS name; and the rule, run again on
# the builds the releases carry now, keeps the builds the list holds (an APK
# the list leaves out is fetched, checked and read for its versionCode). A
# newer build, or one that came between the two jobs, is none of the first
# job's fault: warn, sign nothing, and let the next run make the index again.
#
# Two things make a difference look like a fault, and neither is one.
#   - A race. The other flavour's `rolling` job replaces the files of its
#     release one by one, outside this job's concurrency group, so a read can
#     meet a release half replaced: the new APK with the old SHA256SUMS, or
#     the new SHA256SUMS with the old signature. A live check that fails is
#     therefore made again, once, after FDROID_RACE_WAIT seconds (60), and the
#     run is a fault only where it fails again with the assets of the two
#     releases (name, id, time: an asset replaced is a new asset) unchanged
#     since before the first reading. Changed, or passing the second time, it
#     is drift: the releases were being replaced.
#   - A tamper that looks late. An index that does not hold what the releases
#     carry is drift only where some release file (SHA256SUMS, an APK) is
#     newer than the index, less 10 minutes for the clocks; where nothing is,
#     the releases are what they were when the index was made, and an index
#     that is not theirs is a fault: an older genuine build, a swapped or a
#     dropped one. A genuine build put into the signed index must not pass for
#     a late one.
RACE_SLACK=600 # seconds of clock between the index's timestamp and a release file's
rolling_drift() { # <what>: warns, signs nothing, writes nothing, exits 0
	local msg="the releases have moved on since the index was made ($1): nothing signed, and the next run makes the index again"
	echo "sign.sh: warning: $msg" >&2
	if [ -n "${GITHUB_ACTIONS:-}" ]; then
		echo "::warning::sign.sh: $msg"
	fi
	exit 0
}
# The files of the two rolling releases as listed now, one a line: the tag, the
# name, the id and the time (seconds since the epoch), tabs between. A file
# that is replaced is a new asset, with an id and a time of its own.
rolling_assets() {
	local rows
	# shellcheck disable=SC2016  # the jq program's variables
	rows=$(gh api --paginate "repos/$repo/releases?per_page=100" --jq '.[] | select(.draft | not) | select(.tag_name | test("^release/(nightly|devel)$")) | .tag_name as $t | .assets[] | [$t, .name, (.id | tostring), ((.updated_at // .created_at) | fromdateiso8601 | tostring)] | @tsv') ||
		fd_die "the releases of $repo are not listed"
	LC_ALL=C sort <<<"$rows"
}
# The live checks, in a subshell of their own (a check that fails ends it): the
# drift they find is printed, nothing where the index is the releases' still.
# Each package is held by itself: the builds the releases carry of it now.
rolling_live() {
	local carrier_rows pkg flavour code version drift live_nightly live_devel live_rule live_builds key i
	local -A carriers_of=()
	local -A live_sum=()
	for pkg in "$FD_PACKAGE" "$FD_ADDON_PACKAGE"; do
		carrier_rows=$(fd_rolling_carriers "$repo" "$pkg")
		carriers_of[$pkg]=$carrier_rows
		for flavour in $carrier_rows; do
			live_sum[$pkg $flavour]=$(fd_release_sum "$repo" "$(fd_rolling_tag "$flavour")" "$release_key" \
				"$work/release/$flavour" "$(fd_rolling_asset "$flavour" "$pkg")")
		done
	done
	drift=""
	for i in "${!flavours[@]}"; do
		flavour=${flavours[$i]}
		key="${pkgs[$i]} $flavour"
		if [ -z "${live_sum[$key]:-}" ]; then
			drift+="the release of $flavour carries no APK of ${pkgs[$i]} now; "
		elif [ "${live_sum[$key]}" != "${sum_of[$key]}" ]; then
			drift+="the APK of ${pkgs[$i]} of $flavour is another build now (SHA-256 ${live_sum[$key]}, the index has ${sum_of[$key]}); "
		fi
	done
	if [ -z "$drift" ]; then
		for pkg in "$FD_PACKAGE" "$FD_ADDON_PACKAGE"; do
			live_nightly=none
			live_devel=none
			for flavour in ${carriers_of[$pkg]}; do
				if [ -n "${code_of[$pkg $flavour]:-}" ]; then
					code=${code_of[$pkg $flavour]}
				else
					fd_fetch_apk "$repo" "$(fd_rolling_tag "$flavour")" "$(fd_rolling_asset "$flavour" "$pkg")" "$release_key" \
						"$app_sum" "$work/live/$flavour" "$pkg" >/dev/null
					version=$(fd_apk_version "$work/live/$flavour/$(fd_rolling_asset "$flavour" "$pkg")")
					read -r code _ <<<"$version"
				fi
				case "$flavour" in
				nightly) live_nightly=$code ;;
				devel) live_devel=$code ;;
				esac
			done
			live_rule=$(fd_rolling_choose "$live_nightly" "$live_devel")
			live_builds=$(cut -d' ' -f1 <<<"$live_rule" | sort | tr '\n' ' ')
			if [ "${live_builds% }" != "${have_builds[$pkg]% }" ]; then
				drift+="the releases now carry the builds ${live_builds% } of $pkg, which the rule keeps, and the index holds ${have_builds[$pkg]% }; "
			fi
		done
	fi
	printf '%s' "${drift%; }"
}
# live_run: rolling_live once, its status, drift and messages kept. errexit is
# off around the subshell (a status taken in a condition would switch it off
# inside, and a check that fails would be passed over) and on within.
live_rc=0
live_drift=""
live_run() {
	set +e
	(
		set -e
		rolling_live
	) >"$work/live.out" 2>"$work/live.err"
	live_rc=$?
	set -e
	live_drift=$(cat "$work/live.out")
}
if [ "$FD_KIND" = rolling ]; then
	race_wait=${FDROID_RACE_WAIT:-60}
	[[ "$race_wait" =~ ^[0-9]+$ ]] || fd_die "FDROID_RACE_WAIT=$race_wait is no number of seconds"
	index_s=$(python3 -I -c 'import json, sys; print(int(json.load(open(sys.argv[1]))["timestamp"]) // 1000)' "$repo_in/entry.json") ||
		fd_die "entry.json has no timestamp"
	assets_before=$(rolling_assets)
	live_run
	if [ "$live_rc" != 0 ]; then
		first_failure=$(tail -n 1 "$work/live.err")
		sleep "$race_wait"
		live_run
		assets_after=$(rolling_assets)
		if [ "$live_rc" != 0 ] && [ "$assets_after" = "$assets_before" ]; then
			cat "$work/live.err" >&2
			fd_die "the releases fail the checks, read twice ${race_wait} s apart with their files unchanged between: nothing signed"
		fi
		if [ "$live_rc" != 0 ]; then
			rolling_drift "the releases were being replaced while they were read: $first_failure; and then $(tail -n 1 "$work/live.err")"
		fi
		rolling_drift "the releases were being replaced when they were first read: $first_failure"
	fi
	cat "$work/live.err" >&2
	assets_after=$(rolling_assets)
	if [ "$assets_after" != "$assets_before" ]; then
		rolling_drift "the files of the releases were replaced while they were read"
	fi
	if [ -n "$live_drift" ]; then
		newest=$(awk -F'\t' '$2 == "SHA256SUMS" || $2 ~ /^massimo(-server)?-android-(nightly|devel)\.apk$/ { if ($4 + 0 > m) m = $4 + 0 } END { print m + 0 }' <<<"$assets_after")
		if [ "$newest" -le $((index_s - RACE_SLACK)) ]; then
			fd_die "the index does not hold what the releases carry ($live_drift), and no file of the releases is newer than the index (their newest is from $(date -u -d "@$newest" +%Y-%m-%dT%H:%M:%SZ), the index from $(date -u -d "@$index_s" +%Y-%m-%dT%H:%M:%SZ), less $((RACE_SLACK / 60)) minutes): the releases have not moved on, the index is not theirs; nothing signed"
		fi
		rolling_drift "$live_drift"
	fi
fi

# 3. What is passed on, by a list: the three index files, the APKs of the
# list, and the icons and graphics, PNG and JPEG alone, under the directories
# fdroid update makes for them. Nothing else of the first job's directory.
stage=$work/stage
mkdir -p "$stage/fdroid/repo"
repo_out=$stage/fdroid/repo
for f in entry.json index-v1.json index-v2.json; do
	cp "$repo_in/$f" "$repo_out/$f"
done
for path in "${paths[@]}"; do
	cp "$repo_in/$path" "$repo_out/$path"
done
rel_re="^(icons(-[0-9]+)?|${FD_PACKAGE//./\\.}|${FD_ADDON_PACKAGE//./\\.})/[A-Za-z0-9._/-]+\\.(png|jpg|jpeg)\$"
while IFS= read -r -d '' f; do
	rel=${f#"$repo_in"/}
	[[ "$rel" =~ $rel_re ]] || continue
	[[ "$rel" != *..* ]] || continue
	mkdir -p "$repo_out/$(dirname "$rel")"
	cp "$f" "$repo_out/$rel"
done < <(find "$repo_in" -mindepth 2 -type f -print0)
# The list the site checks again: the numbered one with the address of each
# release asset the APK is fetched from, the rolling one with no address (the
# APKs are in the tarball, see 6): its path and its SHA-256 alone.
if [ "$FD_KIND" = numbered ]; then
	cp "$in/apks.tsv" "$stage/fdroid/apks.tsv"
else
	cut -f1,2 "$in/apks.tsv" >"$stage/fdroid/apks.tsv"
fi

# 4. The signatures, as fdroidserver makes them: a jar of the JSON file, then
# the signature. entry.jar by apksigner, min SDK 23 and max SDK 24, the JAR
# signature alone; index-v1.jar by jarsigner, SHA1withRSA and SHA1 digests.
python3 -I - "$repo_out" <<'PY'
import sys
import zipfile

repo = sys.argv[1]
for name in ("entry", "index-v1"):
    with zipfile.ZipFile("%s/%s.jar" % (repo, name), "w", zipfile.ZIP_DEFLATED) as jar:
        jar.write("%s/%s.json" % (repo, name), "%s.json" % name)
PY
log=$work/signing.log
sign_failed() {
	cat "$log" >&2
	fd_die "$1"
}
with_pass "$bt/apksigner" sign --ks "$ks" --ks-type PKCS12 --ks-key-alias "$alias" --ks-pass env:FDROID_KS_PASS \
	--min-sdk-version 23 --max-sdk-version 24 --v1-signing-enabled true --v2-signing-enabled false \
	--v3-signing-enabled false --v4-signing-enabled false "$repo_out/entry.jar" >"$log" 2>&1 ||
	sign_failed "apksigner does not sign entry.jar"
with_pass jarsigner -keystore "$ks" -storetype PKCS12 -storepass:env FDROID_KS_PASS -digestalg SHA1 -sigalg SHA1withRSA \
	"$repo_out/index-v1.jar" "$alias" >"$log" 2>&1 || sign_failed "jarsigner does not sign index-v1.jar"

# 5. Read back, against the committed certificate: each jar holds its JSON
# file as it was checked and is signed by one signer, which is --cert's.
for name in entry index-v1; do
	python3 -I - "$repo_out/$name.jar" "$repo_out/$name.json" "$name.json" <<'PY' || fd_die "$name.jar does not hold $name.json as it was checked"
import sys
import zipfile

jar, path, name = sys.argv[1:4]
with zipfile.ZipFile(jar) as z:
    content = [n for n in z.namelist() if not n.startswith("META-INF/")]
    if content != [name] or z.read(name) != open(path, "rb").read():
        sys.exit(1)
PY
done
report=$("$bt/apksigner" verify --min-sdk-version 23 --max-sdk-version 24 --verbose --print-certs "$repo_out/entry.jar" 2>&1) ||
	fd_die "apksigner does not verify entry.jar"
grep -qx 'Verified using v1 scheme (JAR signing): true' <<<"$report" || fd_die "entry.jar carries no JAR signature"
[ "$(grep -c '^Signer #[0-9]* certificate SHA-256 digest:' <<<"$report")" = 1 ] || fd_die "entry.jar has not one signer"
got=$(sed -n 's/^Signer #1 certificate SHA-256 digest: //p' <<<"$report" | fd_hex)
[ "$got" = "$cert_sum" ] || fd_die "apksigner reads entry.jar as signed by ${got:-none}, not by $cert ($cert_sum)"
# jarsigner holds a SHA1 signature of a jar to be weak and disabled, as it is,
# and says so with an exit status of 0: the check is the line it prints, with
# that one rule lifted for this run. What is read in the tools' output is
# English: "jar verified." and "Signer #1:" are not said so under another locale.
printf 'jdk.jar.disabledAlgorithms=MD2, MD5, RSA keySize < 1024, DSA keySize < 1024\n' >"$work/jar.security"
jdk_en=(-J-Duser.language=en -J-Duser.country=US)
for name in entry index-v1; do
	report=$(jarsigner "${jdk_en[@]}" -verify -J-Djava.security.properties="$work/jar.security" "$repo_out/$name.jar" 2>&1) || true
	grep -qx 'jar verified\.' <<<"$report" || fd_die "jarsigner does not verify $name.jar"
	report=$(keytool "${jdk_en[@]}" -printcert -jarfile "$repo_out/$name.jar" 2>&1)
	[ "$(grep -c '^Signer #[0-9]*:' <<<"$report")" = 1 ] || fd_die "$name.jar has not one signer"
	got=$(sed -n 's/^[[:space:]]*SHA256: //p' <<<"$report" | fd_hex)
	[ "$got" = "$cert_sum" ] || fd_die "keytool reads $name.jar as signed by ${got:-none}, not by $cert ($cert_sum)"
done

# 6. Done: the signed repository, and the index. The numbered release's APKs
# stay on their releases, at an address each, which the site fetches them from:
# the asset is the index without them. The rolling releases are replaced in
# place by every build, so no address of an APK stays good until the site is
# built: the asset holds them.
if [ -n "$index_asset" ]; then
	asset=$work/asset
	mkdir -p "$asset"
	cp -R "$stage/fdroid" "$asset/fdroid"
	if [ "$FD_KIND" = numbered ]; then
		for path in "${paths[@]}"; do
			rm -f "$asset/fdroid/repo/$path"
		done
	fi
	tar -C "$asset" --sort=name --mtime=@0 --owner=0 --group=0 --numeric-owner -cf - fdroid | gzip -9 -n >"$work/asset.tar.gz"
fi
mkdir -p "$out"
mv "$stage/fdroid" "$out/fdroid"
if [ -n "$index_asset" ]; then
	mv "$work/asset.tar.gz" "$index_asset"
	echo "sign.sh: $index_asset holds the signed index and apks.tsv"
fi
echo "sign.sh: $out/fdroid holds the repository, signed by the certificate $cert_sum: ${#paths[@]} APKs"
