#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
#
# Makes the project's own F-Droid repository, unsigned (AP MobileApp v2.0,
# Blocks 23, 24 and 7; packaging/README.md, "The F-Droid repository"): under
# <out>/repo the APKs the repository holds, each taken from its GitHub release
# and checked against the release's signed SHA256SUMS, and the index
# fdroidserver writes from them with `fdroid update --nosign`, which sign.sh
# then checks and signs; and <out>/apks.tsv, where each APK came from. It runs
# without any key, because it runs where fdroidserver and its Python packages
# are installed (requirements.txt), which should not run beside a secret:
# sign.sh, which has the key and not fdroidserver, re-checks everything this
# made. The tests (test.sh, test-rolling.sh) feed it a gh of their own and
# throwaway keys.
#
# Two kinds of repository (--kind): the NUMBERED one, the app
# ch.metaworx.massimo from the numbered releases that D176-E's rule keeps
# (choose-versions.sh), and the ROLLING one, the app
# ch.metaworx.massimo.nightly from the nightly and the devel build (the
# releases release/nightly and release/devel, which every build replaces in
# place) that choose-rolling.sh's rule keeps. The rolling APKs stay in
# <out>/repo for sign.sh and the site: a build's asset is replaced by the next
# build, so no address of it stays good.
#
# Each holds a second package where a release carries it: the add-on Massimo
# Server (<app's id>.server), its own asset on the same release, the same
# signer, the release's versionCode, chosen by the same rule from the releases
# that carry it. A repository with no add-on release is made as before there
# was one.
set -euo pipefail

FD_PROG=publish.sh
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
# shellcheck source=packaging/fdroid/lib.sh
. "$here/lib.sh"

usage() {
	cat >&2 <<'EOF'
usage: publish.sh [--kind numbered|rolling] --out <dir> [--cert <pem>] [--app-cert <pem>] [--release-key <pem>]
                  [--repo <owner/name>] [--max-size-mb <n>] [--repo-url <url>]
                  [--metadata <dir>] [--addon-metadata <dir>] [--repo-icon <png>]

  --kind <kind>        numbered (the default): the app ch.metaworx.massimo from the numbered releases;
                       rolling: the app ch.metaworx.massimo.nightly from release/nightly and release/devel
  --out <dir>          <dir>/repo is the repository without signatures (sign.sh --in takes <dir>) and
                       <dir>/apks.tsv its list, one line per APK: its path under repo/, its SHA-256 and
                       what it is (numbered: the download URL of the release asset; rolling: nightly or
                       devel); neither may exist yet
  --cert <pem>         the repository key's certificate, whose public key is the index's repo_pubkey; an
                       RSA key (default app/android/signing/fdroid-cert.pem, rolling:
                       app/android/signing/fdroid-rolling-cert.pem)
  --app-cert <pem>     the certificate every APK must be signed by (default app/android/signing/app-cert.pem,
                       rolling: app/android/signing/rolling-cert.pem)
  --release-key <pem>  the release key that signs SHA256SUMS (default internal/update/release-key.pem,
                       rolling: internal/update/rolling-key.pem)
  --repo <o/n>         the GitHub repository the releases come from (default metaworx/massimo)
  --max-size-mb <n>    fail where the APKs come to more than <n> MiB (default 200)
  --repo-url <url>     the repository's address in the index (default https://massimo.metaworx.ch/fdroid/repo,
                       rolling: https://massimo.metaworx.ch/fdroid/rolling/repo)
  --metadata <dir>     the app's texts, <locale>/title.txt, short_description.txt and full_description.txt
                       (default app/android/fastlane/metadata/android, rolling:
                       packaging/fdroid/rolling/metadata/android), and images/ beside them if any
  --addon-metadata <dir>  the add-on's texts, the same files (default
                       app/android/server/fastlane/metadata/android, rolling:
                       packaging/fdroid/rolling/server/metadata/android); read only where a release
                       carries the add-on
  --repo-icon <png>    the repository's icon (default internal/server/ui/brand/tile-192.png)

numbered: the releases are those of a numbered version tag that carry massimo-android.apk; a release without it
is passed over. Each APK is checked: the signature of SHA256SUMS against the release key, the APK's sum against
SHA256SUMS, its package (ch.metaworx.massimo) and its one signer against --app-cert; one that fails fails the
script. The suggested version, CurrentVersionCode in the app's metadata, is the newest stable release's, and
left out while there is none, so that F-Droid marks nothing "Beta" and every user gets the newest. The version
choice is choose-versions.sh's. The add-on, massimo-server-android.apk (ch.metaworx.massimo.server), is taken
from the releases that carry it beside the app: the same checks, the same rule over those releases, its own
suggested version by the same rule; where a release gives both, they have one versionCode.

rolling: the builds are the releases release/nightly and release/devel that carry their APK
(massimo-android-nightly.apk, massimo-android-devel.apk) with SHA256SUMS and its signature; a release without
them is passed over. Each APK is checked as above (package ch.metaworx.massimo.nightly, signer rolling-cert.pem,
SHA256SUMS signed by the rolling key); one that fails fails the script, whether the repository keeps it or not.
The nightly's APK is kept and suggested; the devel's is kept where its versionCode is above the nightly's, and
then offered as an unstable update (choose-rolling.sh); with no nightly APK nothing is suggested and the devel's
stands alone. A build whose SHA256SUMS does not name the APK it holds (a release in the middle of its next
build) fails the script: the next run is made from the finished one. The add-on,
massimo-server-android-<flavour>.apk (ch.metaworx.massimo.nightly.server), is taken the same way from the
builds that carry it, by the same rule on its versionCodes, and a build's add-on has its app's versionCode.

Needs gh (GH_TOKEN where it must), openssl, the JDK's keytool and jar, the SDK's apksigner and aapt2
(BUILD_TOOLS, or ANDROID_HOME's build-tools/36.0.0), and fdroidserver's command, `fdroid`, or FDROID.
EOF
	exit 2
}

kind=numbered
out=""
cert=""
app_cert=""
release_key=""
repo=metaworx/massimo
max_mb=200
repo_url=""
metadata=""
addon_metadata=""
repo_icon=$root/internal/server/ui/brand/tile-192.png
while [ $# -gt 0 ]; do
	case "$1" in
	--kind) kind=${2:?--kind needs numbered or rolling}; shift 2 ;;
	--out) out=${2:?--out needs a directory}; shift 2 ;;
	--cert) cert=${2:?--cert needs a file}; shift 2 ;;
	--app-cert) app_cert=${2:?--app-cert needs a file}; shift 2 ;;
	--release-key) release_key=${2:?--release-key needs a file}; shift 2 ;;
	--repo) repo=${2:?--repo needs owner/name}; shift 2 ;;
	--max-size-mb) max_mb=${2:?--max-size-mb needs a number}; shift 2 ;;
	--repo-url) repo_url=${2:?--repo-url needs a URL}; shift 2 ;;
	--metadata) metadata=${2:?--metadata needs a directory}; shift 2 ;;
	--addon-metadata) addon_metadata=${2:?--addon-metadata needs a directory}; shift 2 ;;
	--repo-icon) repo_icon=${2:?--repo-icon needs a file}; shift 2 ;;
	-h | --help) usage ;;
	*) echo "publish.sh: unknown argument $1" >&2; usage ;;
	esac
done
if [ -z "$out" ]; then
	usage
fi
# The kind's own, where an option is not given.
fd_profile "$kind"
: "${cert:=$root/$FD_CERT_REL}"
: "${app_cert:=$root/$FD_APP_CERT_REL}"
: "${release_key:=$root/$FD_RELEASE_KEY_REL}"
: "${repo_url:=$FD_REPO_URL}"
: "${metadata:=$root/$FD_METADATA_REL}"
: "${addon_metadata:=$root/$FD_ADDON_METADATA_REL}"
[[ "$repo" =~ ^[A-Za-z0-9._-]+/[A-Za-z0-9._-]+$ ]] || fd_die "--repo $repo is no owner/name"
[[ "$max_mb" =~ ^[0-9]+$ ]] || fd_die "--max-size-mb $max_mb is no number"
[[ "$repo_url" =~ ^https?://[A-Za-z0-9._:/@-]+$ ]] || fd_die "--repo-url $repo_url is no plain URL"
for f in "$cert" "$app_cert" "$release_key" "$repo_icon"; do
	[ -f "$f" ] || fd_die "$f is missing"
done
[ -d "$metadata" ] || fd_die "$metadata is missing: the app's texts"
# One kind never takes the other's keys.
fd_not_other_kind --cert "$cert" "$root/$FD_OTHER_CERT_REL"
fd_not_other_kind --app-cert "$app_cert" "$root/$FD_OTHER_APP_CERT_REL"
fd_not_other_kind --release-key "$release_key" "$root/$FD_OTHER_RELEASE_KEY_REL"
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
mkdir -p "$fd/repo" "$fd/metadata"
# The two packages the repository can hold: the app first, then the add-on.
packages=("$FD_PACKAGE" "$FD_ADDON_PACKAGE")
# addon_word <package>: what a message adds to name the package, nothing for
# the app.
addon_word() { [ "$1" = "$FD_PACKAGE" ] || printf ' the add-on'; }

# 1. The builds the repository can hold, per package. Numbered: the releases
# that carry it, by the tags of numbered versions, and the ones the rule keeps:
# lib.sh's list, which sign.sh makes again; the URL written for each is the one
# form sign.sh accepts. Rolling: the releases of the two flavours that carry its
# APK; which of them stay is known once the APKs' versionCodes are
# (choose-rolling.sh).
src_pkg=()     # which package
src_label=()   # what a message calls it: the tag, or the flavour
src_tag=()     # the release
src_asset=()   # the APK's name on the release
src_extra=()   # the third field of apks.tsv: the URL, or the flavour
if [ "$FD_KIND" = numbered ]; then
	for pkg in "${packages[@]}"; do
		rows=$(fd_chosen_releases "$repo" "$pkg")
		[ -n "$rows" ] || continue
		while IFS=$'\t' read -r tag url; do
			src_pkg+=("$pkg")
			src_label+=("$tag")
			src_tag+=("$tag")
			src_asset+=("$(fd_asset_name "$pkg")")
			src_extra+=("$url")
		done <<<"$rows"
	done
else
	carriers=$(fd_rolling_carriers "$repo")
	[ -n "$carriers" ] || fd_die "no release of $repo carries a rolling APK (release/nightly or release/devel with massimo-android-<flavour>.apk, SHA256SUMS and its signature)"
	for pkg in "${packages[@]}"; do
		carriers=$(fd_rolling_carriers "$repo" "$pkg")
		[ -n "$carriers" ] || continue
		while IFS= read -r flavour; do
			src_pkg+=("$pkg")
			src_label+=("$flavour")
			src_tag+=("$(fd_rolling_tag "$flavour")")
			src_asset+=("$(fd_rolling_asset "$flavour" "$pkg")")
			src_extra+=("$flavour")
		done <<<"$carriers"
	done
fi

# 2. Each build: the APK, the signed sums, the checks. The versionCode of a
# package is its own, and a release's add-on has its app's.
src_sum=()
src_code=()
src_name=()
src_file=()
declare -A code_of=()
declare -A app_code=()
for i in "${!src_label[@]}"; do
	pkg=${src_pkg[$i]}
	label=${src_label[$i]}
	d=$work/dl/${src_tag[$i]}
	got=$(fd_fetch_apk "$repo" "${src_tag[$i]}" "${src_asset[$i]}" "$release_key" "$app_sum" "$d" "$pkg")
	version=$(fd_apk_version "$d/${src_asset[$i]}")
	read -r code name <<<"$version"
	if [ "$FD_KIND" = numbered ]; then
		[ -z "${code_of[$pkg $code]:-}" ] || fd_die "$label and ${code_of[$pkg $code]} have the same versionCode $code"
		code_of[$pkg $code]=$label
	fi
	if [ "$pkg" = "$FD_PACKAGE" ]; then
		app_code[$label]=$code
	else
		[ -z "${app_code[$label]:-}" ] || [ "${app_code[$label]}" = "$code" ] ||
			fd_die "$label: the add-on has the versionCode $code, the app ${app_code[$label]}; a release's two have one"
	fi
	src_sum+=("$got")
	src_code+=("$code")
	src_name+=("$name")
	src_file+=("$d/${src_asset[$i]}")
	echo "publish.sh: $label$(addon_word "$pkg") is versionCode $code"
done

# 3. Which of them the repository holds, and which is the suggested version,
# per package. Numbered: all of them (the choice was made on the tags), and the
# suggested version is the newest stable release's, the first stable tag, the
# list being newest first. Rolling: choose-rolling.sh's rule on the two
# versionCodes; the suggested version is the nightly's, whenever there is one.
keep=()
declare -A suggested_label=()
declare -A suggested_code=()
declare -A suggested_name=()
suggest() { # <index of the source>
	suggested_label[${src_pkg[$1]}]=${src_label[$1]}
	suggested_code[${src_pkg[$1]}]=${src_code[$1]}
	suggested_name[${src_pkg[$1]}]=${src_name[$1]}
}
if [ "$FD_KIND" = numbered ]; then
	for i in "${!src_label[@]}"; do
		keep+=("$i")
		if [ -z "${suggested_label[${src_pkg[$i]}]:-}" ] && [[ "${src_tag[$i]}" != *-* ]]; then
			suggest "$i"
		fi
	done
else
	for pkg in "${packages[@]}"; do
		nightly=none
		devel=none
		for i in "${!src_label[@]}"; do
			[ "${src_pkg[$i]}" = "$pkg" ] || continue
			case "${src_label[$i]}" in
			nightly) nightly=${src_code[$i]} ;;
			devel) devel=${src_code[$i]} ;;
			esac
		done
		rule=$(fd_rolling_choose "$nightly" "$devel")
		for i in "${!src_label[@]}"; do
			[ "${src_pkg[$i]}" = "$pkg" ] || continue
			role=$(sed -n "s/^${src_label[$i]} //p" <<<"$rule")
			if [ -z "$role" ]; then
				echo "publish.sh: ${src_label[$i]}$(addon_word "$pkg") (versionCode ${src_code[$i]}) is left out: not above the nightly's $nightly"
				continue
			fi
			keep+=("$i")
			if [ "$role" = suggested ]; then
				suggest "$i"
			fi
		done
	done
fi
[ "${#keep[@]}" -gt 0 ] || fd_die "no APK is kept"

# The APKs under the name F-Droid uses, <package>_<versionCode>.apk, and the
# list; the size limit (D176-E): a person decides what goes, not the script.
: >"$work/apks.tsv"
total=0
declare -A held=()
for i in "${keep[@]}"; do
	apk=${src_pkg[$i]}_${src_code[$i]}.apk
	cp "${src_file[$i]}" "$fd/repo/$apk"
	printf '%s\t%s\t%s\n' "$apk" "${src_sum[$i]}" "${src_extra[$i]}" >>"$work/apks.tsv"
	total=$((total + $(wc -c <"${src_file[$i]}")))
	held[${src_pkg[$i]}]=1
done
limit=$((max_mb * 1024 * 1024))
if [ "$total" -gt "$limit" ]; then
	fd_die "the APKs come to $total bytes ($((total / 1024 / 1024)) MiB), above the limit of $max_mb MiB (--max-size-mb)"
fi

# 4. fdroidserver's workspace: the repository's settings, the metadata of each
# package it holds with its suggested version, the texts and the icon. The
# metadata names no Name, Summary or Description: one of them would replace the
# texts of every locale in index-v2 with its own, in the default locale alone.
cat >"$fd/config.yml" <<EOF
repo_url: '$repo_url'
repo_name: '$FD_REPO_NAME'
repo_description: '$FD_REPO_DESCRIPTION'
repo_icon: icon.png
repo_pubkey: $cert_pub
archive_older: 0
update_stats: false
make_current_version_link: false
EOF
chmod 600 "$fd/config.yml"
cp "$repo_icon" "$fd/icon.png"
# The texts are kept once, in Fastlane's layout (app/android/fastlane/metadata/android,
# the add-on's in app/android/server/fastlane/metadata/android, the nightly
# apps' in packaging/fdroid/rolling), and read from there, or from the directory
# --metadata or --addon-metadata names. fdroidserver cuts a text at its limit
# without a word.
limit_of() { # <file name>
	case "$1" in title.txt) echo 50 ;; short_description.txt) echo 80 ;; full_description.txt) echo 4000 ;; esac
}
# metadata_of <package> <texts>: the package's metadata and texts.
metadata_of() {
	local pkg=$1 texts=$2 dir loc f n locales=0
	[ -d "$texts" ] || fd_die "$texts is missing: the texts of $pkg"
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
		if [ -n "${suggested_label[$pkg]:-}" ]; then
			printf "CurrentVersion: '%s'\nCurrentVersionCode: %s\n" "${suggested_name[$pkg]}" "${suggested_code[$pkg]}"
		fi
	} >"$fd/metadata/$pkg.yml"
	for dir in "$texts"/*/; do
		[ -d "$dir" ] || continue
		loc=$(basename "$dir")
		[[ "$loc" =~ ^[a-z]{2}(-[A-Z][A-Za-z]{1,3})?$ ]] || fd_die "$dir is no locale"
		for f in title.txt short_description.txt full_description.txt; do
			[ -s "$dir/$f" ] || fd_die "$dir$f is missing"
			n=$(LC_ALL=C.UTF-8 wc -m <"$dir/$f")
			[ "$n" -le "$(limit_of "$f")" ] || fd_die "$dir$f has $n characters, F-Droid's limit is $(limit_of "$f")"
		done
		mkdir -p "$fd/metadata/$pkg/$loc"
		cp -R "$dir." "$fd/metadata/$pkg/$loc/"
		locales=$((locales + 1))
	done
	[ "$locales" -gt 0 ] || fd_die "$texts holds no locale"
}
if [ -n "${held[$FD_PACKAGE]:-}" ]; then
	metadata_of "$FD_PACKAGE" "$metadata"
fi
if [ -n "${held[$FD_ADDON_PACKAGE]:-}" ]; then
	metadata_of "$FD_ADDON_PACKAGE" "$addon_metadata"
fi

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
addon_note=""
if [ -n "${held[$FD_ADDON_PACKAGE]:-}" ]; then
	addon_note="; the add-on's ${suggested_label[$FD_ADDON_PACKAGE]:-none}"
fi
echo "publish.sh: $out holds the repository: $(grep -c . "$work/apks.tsv") APKs, the suggested version ${suggested_label[$FD_PACKAGE]:-none}$addon_note"
