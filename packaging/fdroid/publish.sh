#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
#
# Makes the project's own F-Droid repository, unsigned (AP MobileApp v2.0,
# Block 23; packaging/README.md, "The F-Droid repository"): under <out>/repo
# the APKs of the numbered releases that D176-E's rule keeps
# (choose-versions.sh), each taken from its GitHub release and checked against
# the release's signed SHA256SUMS, and the index fdroidserver writes from
# them with `fdroid update --nosign`, which sign.sh then checks and signs; and
# <out>/apks.tsv, where each APK came from. It runs without any key, because
# it runs where fdroidserver and its Python packages are installed
# (requirements.txt), which should not run beside a secret: sign.sh, which
# has the key and not fdroidserver, re-checks everything this made. The test
# (test.sh) feeds it a gh of its own and throwaway keys.
set -euo pipefail

FD_PROG=publish.sh
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
# shellcheck source=packaging/fdroid/lib.sh
. "$here/lib.sh"

usage() {
	cat >&2 <<'EOF'
usage: publish.sh --out <dir> --cert <fdroid-cert.pem> [--app-cert <app-cert.pem>] [--release-key <pem>]
                  [--repo <owner/name>] [--max-size-mb <n>] [--repo-url <url>]
                  [--metadata <dir>] [--repo-icon <png>]

  --out <dir>          <dir>/repo is the repository without signatures (sign.sh --in takes <dir>) and
                       <dir>/apks.tsv its list, one line per APK: its path under repo/, its SHA-256 and
                       the download URL of the release asset it is; neither may exist yet
  --cert <pem>         the repository key's certificate (app/android/signing/fdroid-cert.pem): its
                       public key is the index's repo_pubkey; an RSA key
  --app-cert <pem>     the certificate every APK must be signed by (default
                       app/android/signing/app-cert.pem)
  --release-key <pem>  the release key that signs SHA256SUMS (default internal/update/release-key.pem)
  --repo <o/n>         the GitHub repository the releases come from (default metaworx/massimo)
  --max-size-mb <n>    fail where the APKs come to more than <n> MiB (default 200)
  --repo-url <url>     the repository's address in the index (default https://massimo.metaworx.ch/fdroid/repo)
  --metadata <dir>     the app's texts, <locale>/title.txt, short_description.txt and full_description.txt
                       (default app/android/fastlane/metadata/android), and images/ beside them if any
  --repo-icon <png>    the repository's icon (default internal/server/ui/brand/tile-192.png)

The releases are those of a numbered version tag that carry massimo-android.apk; a release without it
is passed over. Each APK is checked: the signature of SHA256SUMS against the release key, the APK's sum
against SHA256SUMS, its package (ch.metaworx.massimo) and its one signer against --app-cert; one that
fails fails the script. The suggested version, CurrentVersionCode in the app's metadata, is the newest
stable release's, and left out while there is none, so that F-Droid marks nothing "Beta" and every user
gets the newest. The version choice is choose-versions.sh's.

Needs gh (GH_TOKEN where it must), openssl, the JDK's keytool and jar, the SDK's apksigner and aapt2
(BUILD_TOOLS, or ANDROID_HOME's build-tools/36.0.0), and fdroidserver's command, `fdroid`, or FDROID.
EOF
	exit 2
}

out=""
cert=""
app_cert=$root/app/android/signing/app-cert.pem
release_key=$root/internal/update/release-key.pem
repo=metaworx/massimo
max_mb=200
repo_url=https://massimo.metaworx.ch/fdroid/repo
metadata=$root/app/android/fastlane/metadata/android
repo_icon=$root/internal/server/ui/brand/tile-192.png
while [ $# -gt 0 ]; do
	case "$1" in
	--out) out=${2:?--out needs a directory}; shift 2 ;;
	--cert) cert=${2:?--cert needs a file}; shift 2 ;;
	--app-cert) app_cert=${2:?--app-cert needs a file}; shift 2 ;;
	--release-key) release_key=${2:?--release-key needs a file}; shift 2 ;;
	--repo) repo=${2:?--repo needs owner/name}; shift 2 ;;
	--max-size-mb) max_mb=${2:?--max-size-mb needs a number}; shift 2 ;;
	--repo-url) repo_url=${2:?--repo-url needs a URL}; shift 2 ;;
	--metadata) metadata=${2:?--metadata needs a directory}; shift 2 ;;
	--repo-icon) repo_icon=${2:?--repo-icon needs a file}; shift 2 ;;
	-h | --help) usage ;;
	*) echo "publish.sh: unknown argument $1" >&2; usage ;;
	esac
done
if [ -z "$out" ] || [ -z "$cert" ]; then
	usage
fi
[[ "$repo" =~ ^[A-Za-z0-9._-]+/[A-Za-z0-9._-]+$ ]] || fd_die "--repo $repo is no owner/name"
[[ "$max_mb" =~ ^[0-9]+$ ]] || fd_die "--max-size-mb $max_mb is no number"
[[ "$repo_url" =~ ^https?://[A-Za-z0-9._:/@-]+$ ]] || fd_die "--repo-url $repo_url is no plain URL"
for f in "$cert" "$app_cert" "$release_key" "$repo_icon"; do
	[ -f "$f" ] || fd_die "$f is missing"
done
[ -d "$metadata" ] || fd_die "$metadata is missing: the app's texts"
if [ -e "$out/repo" ] || [ -e "$out/apks.tsv" ]; then
	fd_die "$out holds a repository already"
fi
FDROID=${FDROID:-fdroid}
for tool in gh openssl sha256sum base64 keytool jar "$FDROID"; do
	command -v "$tool" >/dev/null || fd_die "$tool is not installed"
done
fd_require_rsa "$cert"
cert_pub=$(openssl x509 -in "$cert" -outform DER | od -An -v -tx1 | tr -d ' \n')
app_sum=$(fd_cert_sha256 "$app_cert")

work=$(mktemp -d)
trap 'rm -rf "${work:?}"' EXIT
fd=$work/fd
mkdir -p "$fd/repo" "$fd/metadata/$FD_PACKAGE"

# 1. The releases that carry the app, by the tags of numbered versions, and
# the ones the rule keeps. One call lists them all with their asset URLs.
# shellcheck disable=SC2016
# The jq filter is single-quoted on purpose: its $t is jq's, not the shell's.
rows=$(gh api --paginate "repos/$repo/releases?per_page=100" --jq '.[] | select(.draft | not) | select(.tag_name | test("^v[0-9]+\\.[0-9]+\\.[0-9]+(-[a-z][a-z0-9]*\\.[0-9]+)?$")) | .tag_name as $t | .assets[] | select(.name == "massimo-android.apk") | [$t, .browser_download_url] | @tsv') ||
	fd_die "the releases of $repo are not listed"
declare -A url_of=()
tags=()
while IFS=$'\t' read -r tag url; do
	[ -n "$tag" ] || continue
	url_of[$tag]=$url
	tags+=("$tag")
done <<<"$rows"
[ "${#tags[@]}" -gt 0 ] || fd_die "no release of $repo carries $FD_APK"
chosen=$("$here/choose-versions.sh" "${tags[@]}")
[ -n "$chosen" ] || fd_die "no release is chosen"

# 2. Each chosen release: the APK, the signed sums, the checks; the APK
# under the name F-Droid uses, <package>_<versionCode>.apk.
declare -A code_of=()
: >"$work/apks.tsv"
stable_tag=""
total=0
while read -r tag; do
	d=$work/dl/$tag
	mkdir -p "$d"
	gh release download "$tag" --repo "$repo" --pattern "$FD_APK" --dir "$d" --clobber >/dev/null ||
		fd_die "$tag: $FD_APK not downloaded"
	want=$(fd_release_sum "$repo" "$tag" "$release_key" "$d")
	got=$(sha256sum "$d/$FD_APK" | cut -d' ' -f1)
	[ "$got" = "$want" ] || fd_die "$tag: $FD_APK has the SHA-256 $got, SHA256SUMS names $want"
	fd_check_apk "$d/$FD_APK" "$app_sum"
	version=$(fd_apk_version "$d/$FD_APK")
	read -r code name <<<"$version"
	[ -z "${code_of[$code]:-}" ] || fd_die "$tag and ${code_of[$code]} have the same versionCode $code"
	code_of[$code]=$tag
	apk=${FD_PACKAGE}_${code}.apk
	cp "$d/$FD_APK" "$fd/repo/$apk"
	printf '%s\t%s\t%s\n' "$apk" "$got" "${url_of[$tag]}" >>"$work/apks.tsv"
	total=$((total + $(wc -c <"$d/$FD_APK")))
	# The newest stable release is the first stable tag, the list being newest first.
	if [ -z "$stable_tag" ] && [[ "$tag" != *-* ]]; then
		stable_tag=$tag
		stable_code=$code
		stable_name=$name
	fi
	echo "publish.sh: $tag is versionCode $code"
done <<<"$chosen"

# 3. The size limit (D176-E): a person decides what goes, not the script.
limit=$((max_mb * 1024 * 1024))
if [ "$total" -gt "$limit" ]; then
	fd_die "the APKs come to $total bytes ($((total / 1024 / 1024)) MiB), above the limit of $max_mb MiB (--max-size-mb)"
fi

# 4. fdroidserver's workspace: the repository's settings, the app's metadata
# with the suggested version, the texts and the icon. The metadata names no
# Name, Summary or Description: one of them would replace the texts of every
# locale in index-v2 with its own, in the default locale alone.
cat >"$fd/config.yml" <<EOF
repo_url: '$repo_url'
repo_name: Massimo
repo_description: 'The Massimo app for Android, released by the Massimo project: https://massimo.metaworx.ch'
repo_icon: icon.png
repo_pubkey: $cert_pub
archive_older: 0
update_stats: false
make_current_version_link: false
EOF
chmod 600 "$fd/config.yml"
cp "$repo_icon" "$fd/icon.png"
{
	cat <<EOF
Categories:
  - Smart Home
License: AGPL-3.0-or-later
WebSite: https://massimo.metaworx.ch
SourceCode: https://github.com/$repo
IssueTracker: https://github.com/$repo/issues
AuthorName: The Massimo Authors
EOF
	if [ -n "$stable_tag" ]; then
		printf "CurrentVersion: '%s'\nCurrentVersionCode: %s\n" "$stable_name" "$stable_code"
	fi
} >"$fd/metadata/$FD_PACKAGE.yml"
# The texts are kept once, in Fastlane's layout (app/android/fastlane/metadata/android),
# which F-Droid's own build reads too. fdroidserver cuts a text at its limit without a word.
limit_of() { # <file name>
	case "$1" in title.txt) echo 50 ;; short_description.txt) echo 80 ;; full_description.txt) echo 4000 ;; esac
}
locales=0
for dir in "$metadata"/*/; do
	[ -d "$dir" ] || continue
	loc=$(basename "$dir")
	[[ "$loc" =~ ^[a-z]{2}(-[A-Z][A-Za-z]{1,3})?$ ]] || fd_die "$dir is no locale"
	for f in title.txt short_description.txt full_description.txt; do
		[ -s "$dir/$f" ] || fd_die "$dir$f is missing"
		n=$(LC_ALL=C.UTF-8 wc -m <"$dir/$f")
		[ "$n" -le "$(limit_of "$f")" ] || fd_die "$dir$f has $n characters, F-Droid's limit is $(limit_of "$f")"
	done
	mkdir -p "$fd/metadata/$FD_PACKAGE/$loc"
	cp -R "$dir." "$fd/metadata/$FD_PACKAGE/$loc/"
	locales=$((locales + 1))
done
[ "$locales" -gt 0 ] || fd_die "$metadata holds no locale"

# 5. The index. fdroidserver prints a great deal; it is shown where it fails.
if ! (cd "$fd" && "$FDROID" update --nosign >"$work/fdroid.log" 2>&1); then
	cat "$work/fdroid.log" >&2
	fd_die "fdroid update failed"
fi
for f in entry.json index-v1.json index-v2.json; do
	[ -s "$fd/repo/$f" ] || fd_die "fdroid update wrote no $f"
done

# 6. What sign.sh takes: the index files, the APKs, the icons and graphics.
# Not the v0 index (index.xml, index_unsigned.jar), which nothing here signs,
# nor fdroidserver's page of the repository, its status files of the build host
# or its diffs.
mkdir -p "$out"
cp -R "$fd/repo" "$out/repo"
rm -rf "${out:?}/repo/index.xml" "${out:?}/repo/index_unsigned.jar" "${out:?}/repo/index.jar" \
	"${out:?}/repo/index.html" "${out:?}/repo/index.css" "${out:?}/repo/index.png" \
	"${out:?}/repo/status" "${out:?}/repo/diff"
cp "$work/apks.tsv" "$out/apks.tsv"
echo "publish.sh: $out holds the repository: $(grep -c . "$work/apks.tsv") APKs, the suggested version ${stable_tag:-none}"
