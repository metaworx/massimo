#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
#
# The F-Droid repository made and signed with throwaway keys from releases
# of a gh of the test's own, and checked (`make fdroid-test`, CI's "Debian
# package" job; AP MobileApp v2.0, Block 23): which releases D176-E's rule
# keeps, from a table of tags; the repository publish.sh makes from small
# APKs made and signed here, and the index it writes; what publish.sh and
# sign.sh refuse (an APK of another signer, another package, a sum that
# SHA256SUMS does not name, a SHA256SUMS the release key did not sign, a key
# that is not the committed one, an index that is not the releases': other
# releases than the rule keeps, another URL, another versionCode or
# versionName than the APK's, a suggested version that is not the newest
# stable release's, fields and timestamps a client must not be given, links
# among the files; the size limit); the signed result read back (entry.jar
# and index-v1.jar, signed by the certificate, which a signing with another
# key is refused for), the keystore's password reaching no program but the
# three that open the keystore, and the signed index asset, from which a site
# could serve the repository again; the site's build (packaging/site/build.sh)
# from the repository and from the asset, and what it refuses; and that the
# certificate of the repository is committed together with the QR code of its
# page. The releases of sections 6 to 12 carry the app alone, so the repository
# and the site are held to what they were before there was an add-on; section 13
# adds the add-on, Massimo Server, a second package of the repository. No key of
# the project's is used.
#
# Needs a JDK 17 or later (keytool, jarsigner, jar; JAVA_HOME's, else the
# PATH's), the Android SDK's build-tools 36.0.0 (aapt2, apksigner, as
# app-sign.sh finds them: BUILD_TOOLS, or ANDROID_HOME, which is
# $HOME/Android/Sdk where it is not set) and a platform's android.jar
# (ANDROID_JAR, or the newest under ANDROID_HOME/platforms), openssl, jq and
# python3. fdroidserver is installed from requirements.txt, with its hashes,
# into a virtual environment in the test's temporary directory, which needs
# the network; FDROID_VENV names a virtual environment that has it already.
set -euo pipefail

root=$(cd "$(dirname "$0")/../.." && pwd)
here=$root/packaging/fdroid
work=$(mktemp -d)
# FDROID_TEST_KEEP=1 keeps the temporary directory, to read what a failure left.
trap '[ -n "${FDROID_TEST_KEEP:-}" ] && echo "fdroid test: $work kept" || rm -rf "${work:?}"' EXIT

fail() {
	echo "FAIL: $*" >&2
	exit 1
}

# 0. The certificate of the repository and the QR code of its page are
# committed together. The QR code is drawn from the link with the certificate's
# fingerprint, and the site's build (packaging/site/build.sh) fails without it
# once a release carries an index: too late to find out. Here a commit that
# adds the certificate and not the QR code fails the Debian package job of its
# own run, which runs this test for any change to the packaging.
committed_pair() { # <root>
	local r=$1
	if [ -f "$r/app/android/signing/fdroid-cert.pem" ] && [ ! -s "$r/packaging/site/fdroid-qr.svg" ]; then
		echo "app/android/signing/fdroid-cert.pem is committed without packaging/site/fdroid-qr.svg: the QR code is drawn from the fingerprint of that certificate and committed in the same commit as the certificate (packaging/README.md, \"The F-Droid repository\")" >&2
		return 1
	fi
}
committed_pair "$root" || fail "the certificate of the F-Droid repository is committed without the QR code of its page"

# 1. What the test runs on.
if [ -n "${JAVA_HOME:-}" ]; then
	PATH=$JAVA_HOME/bin:$PATH
fi
: "${ANDROID_HOME:=$HOME/Android/Sdk}"
export ANDROID_HOME
export BUILD_TOOLS=${BUILD_TOOLS:-$ANDROID_HOME/build-tools/36.0.0}
bt=$BUILD_TOOLS
android_jar=${ANDROID_JAR:-$(find "$ANDROID_HOME/platforms" -name android.jar 2>/dev/null | sort -V | tail -n 1)}
for tool in keytool jarsigner jar openssl jq python3 "$bt/aapt2" "$bt/apksigner"; do
	command -v "$tool" >/dev/null || fail "$tool is not installed (packaging/fdroid/test.sh, the head of the file)"
done
[ -f "$android_jar" ] || fail "no android.jar under $ANDROID_HOME/platforms: set ANDROID_JAR"
if [ -n "${FDROID_VENV:-}" ]; then
	venv=$FDROID_VENV
else
	venv=$work/venv
	python3 -m venv "$venv"
	"$venv/bin/pip" install --disable-pip-version-check -q --timeout 120 --retries 5 --require-hashes -r "$here/requirements.txt"
fi
FDROID=$venv/bin/fdroid
export FDROID
pinned=$(sed -n 's/^fdroidserver==//p' "$here/requirements.in")
[ "$("$FDROID" --version)" = "$pinned" ] || fail "fdroid is $("$FDROID" --version), requirements.in pins $pinned"

# 2. Throwaway keys: the app's, another signer's, the repository's and a
# second one that is not the committed one, and two Ed25519 release keys.
keys=$work/keys
mkdir "$keys"
APP_KS_PASS=app-$(openssl rand -hex 8)
FDROID_KS_PASS=fdroid-$(openssl rand -hex 8)
export APP_KS_PASS FDROID_KS_PASS
genkey() { # <name> <alias> <password variable>
	keytool -genkeypair -alias "$2" -keyalg RSA -keysize 2048 -validity 2 -dname "CN=Massimo CI $1" \
		-storetype PKCS12 -keystore "$keys/$1.p12" -storepass:env "$3" >/dev/null 2>&1
	keytool -exportcert -rfc -alias "$2" -keystore "$keys/$1.p12" -storetype PKCS12 -storepass:env "$3" \
		-file "$keys/$1.pem" >/dev/null 2>&1
}
genkey app massimo APP_KS_PASS
genkey other massimo APP_KS_PASS
genkey fdroid fdroid FDROID_KS_PASS
genkey fdroid2 fdroid FDROID_KS_PASS
for k in release release2; do
	openssl genpkey -algorithm ed25519 -out "$keys/$k.key" 2>/dev/null
	openssl pkey -in "$keys/$k.key" -pubout -out "$keys/$k.pem" 2>/dev/null
done
cert_sha() { openssl x509 -in "$1" -outform DER | sha256sum | cut -d' ' -f1; }
app_sum=$(cert_sha "$keys/app.pem")
fdroid_sum=$(cert_sha "$keys/fdroid.pem")
export APP_SUM=$app_sum

# 3. Choosing the releases: the table of tags. Each row is the tags the
# releases with an app have, then the tags chosen, the newest first.
choose() { "$here/choose-versions.sh" "$@" | tr '\n' ' ' | sed 's/ $//'; }
table() { # <tags> | <chosen>
	local tags=${1%% | *} want=${1##* | } got
	# shellcheck disable=SC2086
	got=$(choose $tags)
	[ "$got" = "$want" ] || fail "the tags $tags give $got, not $want"
}
# alphas alone: the newest of each minor, no stable release to leave any out
table "v0.17.0-alpha.1 v0.18.0-alpha.1 v0.18.0-alpha.2 v0.18.0-alpha.3 | v0.18.0-alpha.3 v0.17.0-alpha.1"
# a version's alpha, beta and rc come in semantic order, the numbers as numbers
table "v0.18.0-alpha.9 v0.18.0-alpha.10 v0.18.0-alpha.2 | v0.18.0-alpha.10"
table "v0.18.0-rc.1 v0.18.0-beta.2 v0.18.0-alpha.10 | v0.18.0-rc.1"
# a first stable release leaves out the pre-releases of its own version
table "v0.18.0-alpha.3 v0.18.0-beta.1 v0.18.0-rc.1 v0.18.0 | v0.18.0"
# a pre-release older than the newest stable release is left out, an older
# stable one stands for its minor
table "v0.17.0-alpha.1 v0.17.0 v0.18.0-alpha.1 v0.18.0 v0.18.1 | v0.18.1 v0.17.0"
# a patch of a stable release: the newest of the minor
table "v0.18.0 v0.18.1 v0.18.2 | v0.18.2"
# the numbers of a version compare as numbers, not as text
table "v0.18.9 v0.18.10 v0.18.2 | v0.18.10"
table "v0.9.0 v0.10.0 v0.2.0 | v0.10.0 v0.9.0 v0.2.0"
table "v9.0.0 v10.0.0 | v10.0.0 v9.0.0"
# the next line's alphas come in above the stable line, as unstable updates
table "v0.18.0 v0.18.1 v0.19.0-alpha.1 v0.19.0-alpha.2 v0.17.3 v0.17.3-rc.1 | v0.19.0-alpha.2 v0.18.1 v0.17.3"
# the newest stable release stays, since it is the suggested version, where
# a later patch's pre-release is the newest of its minor
table "v0.18.0 v0.18.1-rc.1 | v0.18.1-rc.1 v0.18.0"
# every minor of the highest major, the newest of an earlier major alone
table "v1.2.0 v1.2.1 v1.1.0 v1.0.5 v0.18.2 v0.18.1 v0.17.0 | v1.2.1 v1.1.0 v1.0.5 v0.18.2"
# a second major whose first versions are pre-releases keeps the older major's newest
table "v1.0.0-alpha.1 v0.18.5 v0.18.4 | v1.0.0-alpha.1 v0.18.5"
# only numbered releases count: no release/devel, no v1.2, no stray names;
# v0.1.0-alpha.1 is older than the stable v1.2.3
table "release/devel release/nightly v1.2 verification-test v1..2-alpha.1 v1.2.3-rc v0.1.0-alpha.1 v1.2.3 | v1.2.3"
# a second major's alpha keeps the first major's newest stable release
table "v1.0.0-alpha.1 v0.1.0 | v1.0.0-alpha.1 v0.1.0"
# the current major is the newest stable release's: a new major's first
# pre-release leaves the stable line its minors, whichever its stage
table "v1.0.0-rc.1 v0.18.2 v0.17.5 v0.16.0 | v1.0.0-rc.1 v0.18.2 v0.17.5 v0.16.0"
table "v1.0.0-alpha.1 v0.18.2 v0.18.1 v0.17.5 v0.16.0 | v1.0.0-alpha.1 v0.18.2 v0.17.5 v0.16.0"
# a major above the current one holds the newest version of that major, as an earlier one does
table "v2.0.0-alpha.1 v1.1.0-alpha.1 v1.0.0-rc.1 v1.0.0-beta.1 v0.18.2 v0.17.5 | v2.0.0-alpha.1 v1.1.0-alpha.1 v0.18.2 v0.17.5"
table "v1.1.0-alpha.1 v1.0.0-rc.1 v0.18.2 v0.17.5 | v1.1.0-alpha.1 v0.18.2 v0.17.5"
# the new major's first stable release makes it the current one: the older major keeps its newest alone
table "v1.0.0 v1.0.0-rc.1 v0.18.2 v0.17.5 | v1.0.0 v0.18.2"
table "v1.1.0 v1.0.0 v0.18.2 v0.17.5 | v1.1.0 v1.0.0 v0.18.2"
# no stable release: the highest major is the current one, whichever stage
table "v1.0.0-alpha.1 v0.18.0-alpha.2 v0.18.0-alpha.1 v0.17.0-alpha.1 | v1.0.0-alpha.1 v0.18.0-alpha.2"
[ -z "$(choose release/devel v1.2)" ] || fail "choose-versions.sh chose something where no tag is a release"
echo "fdroid test: the table of tags: ok"

# 4. APKs made and signed here: a manifest linked by aapt2 against a
# platform's android.jar, signed by app-sign.sh as the release signs the app.
apkdir=$work/apks
mkdir "$apkdir"
# The signer is app (the committed certificate's key), other, both (a v2
# signature of those two keys) or v2only (the app's, with no v3 signature).
mkapk() { # <package> <versionCode> <versionName> <signer: app|other|both|v2only> [<padding in KiB> [icon]]
	local pkg=$1 code=$2 name=$3 signer=$4 pad=${5:-0} icon=${6:-} out iconattr="" res=""
	out=$apkdir/$signer-$pkg-$code-$pad${icon:+-icon}.apk
	[ ! -f "$out" ] || { echo "$out"; return; }
	if [ -n "$icon" ]; then
		# A launcher icon, as the app's APK has: fdroid update takes it out in
		# every density, besides the images of the metadata.
		iconattr='android:icon="@mipmap/ic"'
		mkdir -p "$apkdir/res/mipmap-mdpi"
		cp "$root/internal/server/ui/brand/tile-192.png" "$apkdir/res/mipmap-mdpi/ic.png"
		"$bt/aapt2" compile "$apkdir/res/mipmap-mdpi/ic.png" -o "$apkdir/res.zip"
		res=$apkdir/res.zip
	fi
	cat >"$apkdir/AndroidManifest.xml" <<EOF
<?xml version="1.0" encoding="utf-8"?>
<manifest xmlns:android="http://schemas.android.com/apk/res/android" package="$pkg"
    android:versionCode="$code" android:versionName="$name">
    <uses-sdk android:minSdkVersion="26" android:targetSdkVersion="36" />
    <application android:label="Massimo" $iconattr />
</manifest>
EOF
	"$bt/aapt2" link --manifest "$apkdir/AndroidManifest.xml" -I "$android_jar" -o "$apkdir/unsigned.apk" ${res:+"$res"}
	rm -f "$apkdir/res.zip"
	if [ "$pad" -gt 0 ]; then
		python3 -I - "$apkdir/unsigned.apk" "$pad" <<'PY'
import os
import sys
import zipfile

with zipfile.ZipFile(sys.argv[1], "a") as z:
    z.writestr("assets/padding.bin", os.urandom(1024 * int(sys.argv[2])), zipfile.ZIP_STORED)
PY
	fi
	case "$signer" in
	app | other) "$root/packaging/app-sign.sh" apk "$apkdir/unsigned.apk" "$out" "$keys/$signer.p12" massimo "$keys/$signer.pem" >/dev/null ;;
	both)
		"$bt/apksigner" sign --ks "$keys/app.p12" --ks-key-alias massimo --ks-pass env:APP_KS_PASS \
			--next-signer --ks "$keys/other.p12" --ks-key-alias massimo --ks-pass env:APP_KS_PASS \
			--min-sdk-version 26 --v1-signing-enabled false --v2-signing-enabled true --v3-signing-enabled false \
			--v4-signing-enabled false --out "$out" "$apkdir/unsigned.apk"
		;;
	v2only)
		"$bt/apksigner" sign --ks "$keys/app.p12" --ks-key-alias massimo --ks-pass env:APP_KS_PASS \
			--min-sdk-version 26 --v1-signing-enabled false --v2-signing-enabled true --v3-signing-enabled false \
			--v4-signing-enabled false --out "$out" "$apkdir/unsigned.apk"
		;;
	*) fail "mkapk: no signer $signer" ;;
	esac
	rm -f "$apkdir/unsigned.apk"
	echo "$out"
}
# The versionCode of a release as app-version.sh counts it, MMmmPPbbbb, the
# last four digits made up here: a pre-release below its release.
code_of() { # <tag>
	local re='^v([0-9]+)\.([0-9]+)\.([0-9]+)(-([a-z]+)\.([0-9]+))?$' n=300
	[[ "$1" =~ $re ]] || fail "$1 is no tag"
	case "${BASH_REMATCH[5]:-}" in
	alpha) n=$((10 + BASH_REMATCH[6])) ;;
	beta) n=$((100 + BASH_REMATCH[6])) ;;
	rc) n=$((200 + BASH_REMATCH[6])) ;;
	esac
	echo $((BASH_REMATCH[1] * 100000000 + BASH_REMATCH[2] * 1000000 + BASH_REMATCH[3] * 10000 + n))
}

# 5. A gh of the test's own: the releases of $STUB_DIR, one directory a
# release holding the files it has as assets (a file .draft makes it a draft;
# the tags are in the file tags, since a tag may hold a slash). It answers
# what the scripts ask: the list of releases, through the jq filter they pass
# (so that the filter is the scripts' own), and the download of assets.
mkdir "$work/bin"
cat >"$work/bin/gh" <<'GH'
#!/usr/bin/env bash
# gh for the F-Droid checks: the releases of $STUB_DIR.
set -euo pipefail
printf '%s\n' "$*" >>"$STUB_LOG"
cmd="$1 ${2:-}" jq="" dir="" patterns=() tag="${3:-}" repo=metaworx/massimo
shift
while [ $# -gt 0 ]; do
	case "$1" in
	--jq) jq=$2; shift ;;
	--dir) dir=$2; shift ;;
	--pattern) patterns+=("$2"); shift ;;
	--repo) repo=$2; shift ;;
	esac
	shift
done
dir_of() { echo "$STUB_DIR/releases/${1//\//_}"; }
case "$cmd" in
"api --paginate")
	# STUB_FAIL: the listing fails, as at an HTTP 502.
	[ -z "${STUB_FAIL:-}" ] || { echo "gh: HTTP 502" >&2; exit 1; }
	while IFS= read -r t; do
		d=$(dir_of "$t")
		draft=false
		[ ! -e "$d/.draft" ] || draft=true
		# Each asset with the time of its file, as GitHub gives created_at.
		assets=$(cd "$d" && for n in *; do
			printf '%s\t%s\n' "$n" "$(date -u -d "@$(stat -c %Y "$n")" +%Y-%m-%dT%H:%M:%SZ)"
		done | jq -R --arg base "https://github.com/$repo/releases/download/$t" \
			'split("\t") | {name: .[0], created_at: .[1], browser_download_url: ($base + "/" + .[0])}' | jq -s '.')
		jq -nc --arg tag "$t" --argjson draft "$draft" --argjson assets "$assets" '{tag_name: $tag, draft: $draft, assets: $assets}'
	done <"$STUB_DIR/tags" | jq -s '.' | jq -r "$jq"
	;;
"release download")
	d=$(dir_of "$tag")
	[ -d "$d" ] || { echo "release not found" >&2; exit 1; }
	found=0
	for f in "$d"/*; do
		for p in "${patterns[@]}"; do
			# shellcheck disable=SC2053
			if [[ "$(basename "$f")" == $p ]]; then
				cp "$f" "$dir/"
				found=1
			fi
		done
	done
	[ "$found" = 1 ] || { echo "no assets match the file pattern" >&2; exit 1; }
	;;
*) echo "gh stub: $cmd" >&2; exit 1 ;;
esac
GH
chmod +x "$work/bin/gh"
export PATH=$work/bin:$PATH STUB_LOG=$work/gh.log
: >"$STUB_LOG"

new_stub() { # <name>: an empty set of releases
	mkdir -p "$work/stub-$1/releases"
	: >"$work/stub-$1/tags"
	echo "$work/stub-$1"
}
# add_release <stub> <tag> [<apk> [<release key> [<the sum SHA256SUMS names>]]]:
# a release with the app: the APK, a SHA256SUMS that names it, and the
# signature of a release key, base64 as release.yml writes it. Without an
# APK, a release without an app: SHA256SUMS of other files alone.
add_release() {
	local stub=$1 tag=$2 apk=${3:-} key=${4:-release} named=${5:-} d
	d=$stub/releases/${tag//\//_}
	rm -rf "$d"
	mkdir -p "$d"
	grep -qxF "$tag" "$stub/tags" || echo "$tag" >>"$stub/tags"
	printf '%s  massimo_%s_linux_amd64.tar.gz\n' "$(printf '%s' "$tag" | sha256sum | cut -d' ' -f1)" "${tag#v}" >"$d/SHA256SUMS"
	if [ -n "$apk" ]; then
		cp "$apk" "$d/massimo-android.apk"
		printf '%s  massimo-android.apk\n' "${named:-$(sha256sum "$apk" | cut -d' ' -f1)}" >>"$d/SHA256SUMS"
	fi
	resign "$d" "$key"
}
# resign <release directory> [<release key>]: the signature of the directory's
# SHA256SUMS, base64 as release.yml writes it.
resign() {
	openssl pkeyutl -sign -inkey "$keys/${2:-release}.key" -rawin -in "$1/SHA256SUMS" | base64 -w0 >"$1/SHA256SUMS.sig"
	echo >>"$1/SHA256SUMS.sig"
}
publish() { # <out> [<publish.sh options>]
	local out=$1
	shift
	"$here/publish.sh" --out "$out" --cert "$keys/fdroid.pem" --app-cert "$keys/app.pem" \
		--release-key "$keys/release.pem" "$@"
}
sign() { # <in> <out> [<sign.sh options>]
	local in=$1 out=$2
	shift 2
	"$here/sign.sh" --in "$in" --out "$out" --keystore "$keys/fdroid.p12" --cert "$keys/fdroid.pem" \
		--app-cert "$keys/app.pem" --release-key "$keys/release.pem" "$@"
}
# refuses <what> <the message it must give> <command...>: the command fails,
# saying why, and the why is the one named; a refusal for another reason
# proves nothing about this check.
refuses() {
	local what=$1 message=$2
	shift 2
	if "$@" >"$work/refused.out" 2>&1; then
		cat "$work/refused.out" >&2
		fail "$what was accepted"
	fi
	grep -q -- "$message" "$work/refused.out" || {
		cat "$work/refused.out" >&2
		fail "$what was refused, but not with '$message'"
	}
}

# The check of section 0, on trees of its own: neither file, the QR code alone
# and both pass; the certificate alone, or with an empty QR code, does not.
pair_root=$work/pair-root
mkdir -p "$pair_root/app/android/signing" "$pair_root/packaging/site"
committed_pair "$pair_root" || fail "a tree with neither the certificate nor the QR code was refused"
echo '<svg xmlns="http://www.w3.org/2000/svg"/>' >"$pair_root/packaging/site/fdroid-qr.svg"
committed_pair "$pair_root" || fail "a tree with the QR code and no certificate was refused"
cp "$keys/fdroid.pem" "$pair_root/app/android/signing/fdroid-cert.pem"
committed_pair "$pair_root" || fail "a tree with the certificate and the QR code was refused"
rm "$pair_root/packaging/site/fdroid-qr.svg"
refuses "a certificate committed without the QR code" "in the same commit as the certificate" committed_pair "$pair_root"
: >"$pair_root/packaging/site/fdroid-qr.svg"
refuses "a certificate committed with an empty QR code" "in the same commit as the certificate" committed_pair "$pair_root"
echo "fdroid test: the certificate and the QR code are committed together: ok"

# 6. The releases of a repository: alphas of 0.18 and 0.17, a 0.17 stable
# release and its patch, a release without an app, which is newer than the
# rest of its line, the rolling releases (which a numbered rule must not take,
# though they carry an APK) and a draft.
app_apk() { mkapk ch.metaworx.massimo "$(code_of "$1")" "${1#v}" app "${2:-0}"; }
good=$(new_stub good)
for tag in v0.17.0-alpha.1 v0.17.0 v0.17.1 v0.18.0-alpha.1 v0.18.0-alpha.2 v0.18.0-alpha.3; do
	add_release "$good" "$tag" "$(app_apk "$tag")"
done
add_release "$good" v0.18.0-alpha.4
add_release "$good" release/devel "$(app_apk v0.99.0-alpha.1)"
add_release "$good" v0.19.0-alpha.1 "$(app_apk v0.19.0-alpha.1)"
touch "$good/releases/v0.19.0-alpha.1/.draft"
export STUB_DIR=$good

pub=$work/pub
: >"$STUB_LOG"
publish "$pub" >"$work/publish.out"
cat "$work/publish.out"
# Version choice, D176-E: the newest stable release (v0.17.1, the newest of
# its minor 17, which also leaves out v0.17.0 and v0.17.0-alpha.1 as older
# than it) and the 0.18 line's newest alpha, above it; neither a release
# without the app, nor a rolling release, nor a draft is taken.
code_stable=$(code_of v0.17.1)
code_alpha=$(code_of v0.18.0-alpha.3)
want_apks="ch.metaworx.massimo_$code_alpha.apk ch.metaworx.massimo_$code_stable.apk"
[ "$(cut -f1 "$pub/apks.tsv" | sort | tr '\n' ' ' | sed 's/ $//')" = "$(echo "$want_apks" | tr ' ' '\n' | sort | tr '\n' ' ' | sed 's/ $//')" ] ||
	fail "apks.tsv lists $(cut -f1 "$pub/apks.tsv" | tr '\n' ' ')not $want_apks"
if grep -E '^release download ' "$STUB_LOG" | grep -Ev '^release download (v0\.17\.1|v0\.18\.0-alpha\.3) '; then
	fail "publish.sh took a release that the rule leaves out, or one without the app, or a draft"
fi
while IFS=$'\t' read -r path sum url; do
	[ "$(sha256sum "$pub/repo/$path" | cut -d' ' -f1)" = "$sum" ] || fail "apks.tsv: $path is not the file with the sum $sum"
	case "$path" in
	*_"$code_stable".apk) tag=v0.17.1 ;;
	*) tag=v0.18.0-alpha.3 ;;
	esac
	[ "$url" = "https://github.com/metaworx/massimo/releases/download/$tag/massimo-android.apk" ] ||
		fail "apks.tsv: $path comes from $url, not release $tag"
done <"$pub/apks.tsv"
# What is in repo/: the index files, the APKs, the icons; nothing of the
# build host and nothing unsigned that is not to be signed.
for f in entry.json index-v1.json index-v2.json icons/icon.png; do
	[ -s "$pub/repo/$f" ] || fail "publish.sh wrote no repo/$f"
done
for f in index.xml index_unsigned.jar index.jar index.html status diff entry.jar index-v1.jar; do
	[ ! -e "$pub/repo/$f" ] || fail "publish.sh left repo/$f"
done
cmp -s "$root/internal/server/ui/brand/tile-192.png" "$pub/repo/icons/icon.png" || fail "the repository's icon is not the mark's tile"
# The index: the two versions, the newer one marked as an update beyond the
# suggested version (what F-Droid's app offers beta-minded users only), its
# address, the app's name and the texts of both locales, as they are kept.
python3 -I - "$pub/repo" "$code_stable" "$code_alpha" "$root/app/android/fastlane/metadata/android" <<'PY' || fail "the index is not the one the releases give (above)"
import hashlib
import json
import os
import sys

repo, stable, alpha, texts = sys.argv[1], int(sys.argv[2]), int(sys.argv[3]), sys.argv[4]
entry = json.load(open(repo + "/entry.json"))
raw = open(repo + "/index-v2.json", "rb").read()
assert entry["index"] == {"name": "/index-v2.json", "sha256": hashlib.sha256(raw).hexdigest(), "size": len(raw), "numPackages": 1}, entry
v2 = json.loads(raw)
assert v2["repo"]["address"] == "https://massimo.metaworx.ch/fdroid/repo", v2["repo"]
pkg = v2["packages"]["ch.metaworx.massimo"]
versions = {v["manifest"]["versionCode"]: v for v in pkg["versions"].values()}
assert sorted(versions) == [stable, alpha], sorted(versions)
assert "releaseChannels" not in versions[stable], versions[stable]
assert versions[alpha]["releaseChannels"] == ["Beta"], versions[alpha]
for v in versions.values():
    assert v["manifest"]["signer"]["sha256"] == [os.environ["APP_SUM"]], v["manifest"]
meta = pkg["metadata"]
assert meta["license"] == "AGPL-3.0-or-later", meta


def text(locale, name):
    return open("%s/%s/%s.txt" % (texts, locale, name), encoding="utf-8").read()


for locale in ("en-US", "de-DE"):
    assert meta["name"][locale] == text(locale, "title").strip(), (locale, meta["name"])
    assert meta["summary"][locale] == text(locale, "short_description").strip(), (locale, meta["summary"])
    assert meta["description"][locale] == text(locale, "full_description"), (locale, "description")
v1 = json.load(open(repo + "/index-v1.json"))
assert v1["apps"][0]["suggestedVersionCode"] == str(stable), v1["apps"][0]
assert v1["apps"][0].get("suggestedVersionName") == "0.17.1", v1["apps"][0]
assert v1["requests"] == {"install": [], "uninstall": []}, v1["requests"]
assert sorted(p["versionCode"] for p in v1["packages"]["ch.metaworx.massimo"]) == [stable, alpha]
PY
echo "fdroid test: the repository publish.sh makes: ok"

# 7. What publish.sh refuses, each with its own reason, and nothing left
# behind: an APK of another signer, another package, a sum that SHA256SUMS
# does not name, a SHA256SUMS the release key did not sign, no signature at
# all, the size limit, a text beyond F-Droid's limit.
tag=v0.18.0-alpha.3
name=${tag#v}
code=$(code_of "$tag")
nothing() { [ ! -e "$1" ] || fail "a refused run left $1"; }
bad=$(new_stub signer)
add_release "$bad" "$tag" "$(mkapk ch.metaworx.massimo "$code" "$name" other)"
STUB_DIR=$bad refuses "an APK of another signer" "is signed by the certificate" publish "$work/r1"
nothing "$work/r1"
bad=$(new_stub package)
add_release "$bad" "$tag" "$(mkapk ch.example.other "$code" "$name" app)"
STUB_DIR=$bad refuses "an APK of another package" "is the package ch.example.other" publish "$work/r2"
nothing "$work/r2"
bad=$(new_stub sum)
add_release "$bad" "$tag" "$(app_apk "$tag")" release "$(printf 'another file' | sha256sum | cut -d' ' -f1)"
STUB_DIR=$bad refuses "an APK that SHA256SUMS does not name by its sum" "SHA256SUMS names" publish "$work/r3"
nothing "$work/r3"
bad=$(new_stub foreignkey)
add_release "$bad" "$tag" "$(app_apk "$tag")" release2
STUB_DIR=$bad refuses "a SHA256SUMS of a foreign key" "not the release key's" publish "$work/r4"
nothing "$work/r4"
bad=$(new_stub nosig)
add_release "$bad" "$tag" "$(app_apk "$tag")"
rm "$bad/releases/$tag/SHA256SUMS.sig"
STUB_DIR=$bad refuses "a release without a signature" "no SHA256SUMS with a signature" publish "$work/r5"
nothing "$work/r5"
bad=$(new_stub big)
# two minors, so that both are kept: 1.4 MiB of APKs together
for t in v0.17.0-alpha.1 v0.18.0-alpha.3; do
	add_release "$bad" "$t" "$(app_apk "$t" 700)"
done
STUB_DIR=$bad publish "$work/r6" --max-size-mb 2 >/dev/null || fail "publish.sh refused APKs of 1.4 MiB under a limit of 2 MiB"
STUB_DIR=$bad refuses "APKs above the size limit" "above the limit of 1 MiB" publish "$work/r7" --max-size-mb 1
nothing "$work/r7"
bad=$(new_stub twice)
add_release "$bad" "$tag" "$(app_apk "$tag")"
printf '%s  massimo-android.apk\n' "$(printf 'another' | sha256sum | cut -d' ' -f1)" >>"$bad/releases/$tag/SHA256SUMS"
resign "$bad/releases/$tag"
STUB_DIR=$bad refuses "a SHA256SUMS that names the app twice" "exactly once" publish "$work/r14"
nothing "$work/r14"
bad=$(new_stub never)
add_release "$bad" "$tag" "$(app_apk "$tag")"
sed -i '/massimo-android\.apk$/d' "$bad/releases/$tag/SHA256SUMS"
resign "$bad/releases/$tag"
STUB_DIR=$bad refuses "a SHA256SUMS that does not name the app" "exactly once" publish "$work/r15"
nothing "$work/r15"
bad=$(new_stub twosigners)
add_release "$bad" "$tag" "$(mkapk ch.metaworx.massimo "$code" "$name" both)"
STUB_DIR=$bad refuses "an APK of two signers" "has 2 signers" publish "$work/r11"
nothing "$work/r11"
bad=$(new_stub v2only)
add_release "$bad" "$tag" "$(mkapk ch.metaworx.massimo "$code" "$name" v2only)"
STUB_DIR=$bad refuses "an APK with no v3 signature" "carries no v3 signature" publish "$work/r12"
nothing "$work/r12"
bad=$(new_stub samecode)
for t in v0.17.0-alpha.1 v0.18.0-alpha.3; do
	add_release "$bad" "$t" "$(mkapk ch.metaworx.massimo "$code" "$name" app)"
done
STUB_DIR=$bad refuses "two releases of one versionCode" "have the same versionCode" publish "$work/r13"
nothing "$work/r13"
bad=$(new_stub empty)
add_release "$bad" v0.16.0-alpha.1
STUB_DIR=$bad refuses "a repository of no app" "carries massimo-android.apk" publish "$work/r8"
refuses "a certificate that is no RSA key's" "RSA key" publish "$work/r9" --cert "$keys/release.pem"
refuses "an output directory that holds a repository" "holds a repository already" publish "$pub"
mkdir -p "$work/long-texts"
cp -R "$root/app/android/fastlane/metadata/android/." "$work/long-texts/"
head -c 4100 /dev/zero | tr '\0' 'x' >"$work/long-texts/de-DE/full_description.txt"
refuses "a text beyond F-Droid's limit" "limit is 4000" publish "$work/r10" --metadata "$work/long-texts"
for s in publish sign; do
	"$here/$s.sh" --help >/dev/null 2>&1 && fail "$s.sh --help exits 0"
	[ "$("$here/$s.sh" --help >/dev/null 2>&1; echo $?)" = 2 ] || fail "$s.sh --help does not exit 2"
done
echo "fdroid test: what publish.sh refuses: ok"

# 8. Alphas alone: no stable release, so no suggested version is named and
# F-Droid marks nothing as unstable.
bad=$(new_stub alphas)
for t in v0.17.0-alpha.1 v0.18.0-alpha.1 v0.18.0-alpha.2 v0.18.0-alpha.3; do
	add_release "$bad" "$t" "$(app_apk "$t")"
done
STUB_DIR=$bad publish "$work/alphas" >/dev/null
python3 -I - "$work/alphas/repo" "$(code_of v0.17.0-alpha.1)" "$code" <<'PY' || fail "the index of alphas alone is not the one without a suggested version"
import json
import sys

repo, first, last = sys.argv[1], int(sys.argv[2]), int(sys.argv[3])
v2 = json.load(open(repo + "/index-v2.json"))
versions = v2["packages"]["ch.metaworx.massimo"]["versions"].values()
assert sorted(v["manifest"]["versionCode"] for v in versions) == [first, last]
assert not any("releaseChannels" in v for v in versions), "a version is marked unstable"
v1 = json.load(open(repo + "/index-v1.json"))
assert v1["apps"][0]["suggestedVersionCode"] == str(last), v1["apps"][0]
assert "suggestedVersionName" not in v1["apps"][0], v1["apps"][0]
PY
echo "fdroid test: alphas alone: ok"

# 9. Signing. The first job's repository, checked again and signed; the key
# of the keystore is the certificate given, and the result reads back.
digest() { (cd "$1" && find . -type f | sort | xargs sha256sum); }
before=$(digest "$pub")
signed=$work/signed
asset=$work/massimo-fdroid-index.tar.gz
sign "$pub" "$signed" --index-asset "$asset" >"$work/sign.out"
cat "$work/sign.out"
[ "$(digest "$pub")" = "$before" ] || fail "sign.sh changed what it was given"
! grep -qF "$FDROID_KS_PASS" "$work/sign.out" || fail "sign.sh printed the keystore's password"
want_files=$(printf '%s\n' fdroid/apks.tsv fdroid/repo/entry.jar fdroid/repo/entry.json fdroid/repo/icons/icon.png \
	fdroid/repo/index-v1.jar fdroid/repo/index-v1.json fdroid/repo/index-v2.json \
	"fdroid/repo/ch.metaworx.massimo_$code.apk" "fdroid/repo/ch.metaworx.massimo_$code_stable.apk" | sort)
[ "$(cd "$signed" && find . -type f | sed 's#^\./##' | sort)" = "$want_files" ] ||
	fail "sign.sh wrote $(cd "$signed" && find . -type f | sort | tr '\n' ' ')not $(echo "$want_files" | tr '\n' ' ')"

# jarsigner holds a SHA1 signature of a jar to be disabled, which index-v1.jar
# has by design, and exits 0 either way: its line is the verdict, with that
# one rule lifted.
printf 'jdk.jar.disabledAlgorithms=MD2, MD5, RSA keySize < 1024, DSA keySize < 1024\n' >"$work/jar.security"
jar_verified() { # <jar>: not a pipe into grep -q, which ends the writer, and fails pipefail, once it has its line
	local report
	report=$(jarsigner -J-Duser.language=en -J-Duser.country=US -verify -J-Djava.security.properties="$work/jar.security" "$1" 2>&1) || true
	grep -qx 'jar verified\.' <<<"$report"
}
jar_signer() { # <jar>: the SHA-256 of the signing certificate, of one signer
	local report
	report=$(keytool -J-Duser.language=en -J-Duser.country=US -printcert -jarfile "$1" 2>&1)
	[ "$(grep -c '^Signer #[0-9]*:' <<<"$report")" = 1 ] || { echo none; return; }
	sed -n 's/^[[:space:]]*SHA256: //p' <<<"$report" | tr -d ': ' | tr 'A-F' 'a-f'
}
repo_signed=$signed/fdroid/repo
for j in entry index-v1; do
	jar_verified "$repo_signed/$j.jar" || fail "jarsigner does not verify $j.jar"
	[ "$(jar_signer "$repo_signed/$j.jar")" = "$fdroid_sum" ] || fail "$j.jar is not signed by the repository's certificate"
	cmp -s <(python3 -I -c 'import sys, zipfile; sys.stdout.buffer.write(zipfile.ZipFile(sys.argv[1]).read(sys.argv[2]))' "$repo_signed/$j.jar" "$j.json") \
		"$repo_signed/$j.json" || fail "$j.jar does not hold $j.json"
done
[ "$fdroid_sum" != "$(cert_sha "$keys/fdroid2.pem")" ] || fail "the second repository key is the first"
# index-v1.jar as the old clients read it: SHA1 digests, SHA1withRSA
mkdir "$work/v1jar"
python3 -I -c 'import sys, zipfile; zipfile.ZipFile(sys.argv[1]).extractall(sys.argv[2])' "$repo_signed/index-v1.jar" "$work/v1jar"
grep -q '^SHA1-Digest: ' "$work/v1jar/META-INF/MANIFEST.MF" || fail "index-v1.jar's manifest has no SHA1 digest"
grep -q '^SHA1-Digest-Manifest: ' "$work/v1jar/META-INF/FDROID.SF" || fail "index-v1.jar's signature file has no SHA1 digest of the manifest"
report=$(openssl pkcs7 -inform DER -in "$work/v1jar/META-INF/FDROID.RSA" -print 2>/dev/null) || report=""
grep -q 'algorithm: sha1 ' <<<"$report" || fail "index-v1.jar is not signed with SHA1"
# entry.jar by apksigner, the JAR signature alone, for the algorithms of Android 6 and 7
report=$("$bt/apksigner" verify --min-sdk-version 23 --max-sdk-version 24 --verbose --print-certs "$repo_signed/entry.jar")
grep -qx 'Verified using v1 scheme (JAR signing): true' <<<"$report" || fail "entry.jar has no valid JAR signature"
# the JAR signature alone, which the clients of Android 6 and 7 read
grep -qx 'Verified using v2 scheme (APK Signature Scheme v2): false' <<<"$report" || fail "entry.jar carries a v2 signature"
grep -qx 'Verified using v3 scheme (APK Signature Scheme v3): false' <<<"$report" || fail "entry.jar carries a v3 signature"
grep -qx "Signer #1 certificate SHA-256 digest: $fdroid_sum" <<<"$report" || fail "entry.jar's signer is not the repository's certificate"
# the verdict is worth something: a jar whose content changed after the signing fails it
python3 -I - "$repo_signed/entry.jar" "$work/entry-tampered.jar" <<'PY'
import sys
import zipfile

with zipfile.ZipFile(sys.argv[1]) as src, zipfile.ZipFile(sys.argv[2], "w") as dst:
    for item in src.infolist():
        data = src.read(item.filename)
        if item.filename == "entry.json":
            data = data.replace(b'"numPackages"', b'"numPackagez"')
        dst.writestr(item, data)
PY
if jar_verified "$work/entry-tampered.jar" || "$bt/apksigner" verify --min-sdk-version 23 --max-sdk-version 24 "$work/entry-tampered.jar" >/dev/null 2>&1; then
	fail "a jar changed after its signing verifies"
fi
[ "$(jar_signer "$repo_signed/entry.jar")" != "$(cert_sha "$keys/fdroid2.pem")" ] || fail "entry.jar is signed by the second key"
echo "fdroid test: the signed repository reads back: ok"

# The index asset: the signed index without the APKs, and the list from which
# a site fetches them; rebuilt here from the asset and the releases' URLs, it
# is the signed repository.
mkdir "$work/asset"
tar -C "$work/asset" -xzf "$asset"
[ "$(cd "$work/asset" && find . -type f | sed 's#^\./##' | sort | grep -c '\.apk$' || true)" = 0 ] || fail "the index asset holds APKs"
if [ ! -s "$work/asset/fdroid/apks.tsv" ] || [ ! -s "$work/asset/fdroid/repo/entry.jar" ]; then
	fail "the index asset lacks apks.tsv or entry.jar"
fi
cmp -s "$work/asset/fdroid/apks.tsv" "$pub/apks.tsv" || fail "the asset's apks.tsv is not publish.sh's"
while IFS=$'\t' read -r path sum url; do
	rel=${url#https://github.com/metaworx/massimo/releases/download/}
	cp "$good/releases/${rel%/massimo-android.apk}/massimo-android.apk" "$work/asset/fdroid/repo/$path"
	[ "$(sha256sum "$work/asset/fdroid/repo/$path" | cut -d' ' -f1)" = "$sum" ] || fail "the asset's list: $path is not the release's APK"
done <"$work/asset/fdroid/apks.tsv"
diff -r "$work/asset/fdroid/repo" "$signed/fdroid/repo" >/dev/null || fail "the repository rebuilt from the asset is not the signed one"
echo "fdroid test: the index asset: ok"

# 10. What sign.sh refuses. A keystore whose key is not the committed
# certificate's signs nothing and leaves nothing; the first job's
# repository altered in each way that could put something in is refused,
# each for its own reason.
sign_refused() { # <what> <message> <in> [<sign.sh options>]
	local what=$1 message=$2 in=$3
	shift 3
	refuses "$what" "$message" sign "$in" "$work/refused-out" --index-asset "$work/refused.tar.gz" "$@"
	nothing "$work/refused-out"
	nothing "$work/refused.tar.gz"
}
sign_refused "a keystore of another key" "nothing signed" "$pub" --keystore "$keys/fdroid2.p12"
FDROID_KS_PASS=not-the-password sign_refused "a wrong password" "is not read from" "$pub"
sign_refused "a certificate that is no RSA key's" "RSA key" "$pub" --cert "$keys/release.pem"
FDROID_KS_PASS='' sign_refused "an empty password" "FDROID_KS_PASS is empty" "$pub"
sign_refused "a release key that did not sign SHA256SUMS" "not the release key's" "$pub" --release-key "$keys/release2.pem"
sign_refused "a repository to be at another address" "the repository's address" "$pub" --repo-url https://other.example/fdroid/repo
# The JDK's tools speak the language of the machine, and sign.sh reads their
# output in English, as it asks for: where they would speak German it signs.
JAVA_TOOL_OPTIONS='-Duser.language=de -Duser.country=DE' sign "$pub" "$work/signed-de" >"$work/signed-de.out" 2>&1 || {
	cat "$work/signed-de.out" >&2
	fail "sign.sh failed where the JDK's tools speak German"
}
rm -rf "${work:?}/signed-de"

copy_in() { rm -rf "$work/in"; cp -R "$pub" "$work/in"; }
patch_index() { # <in dir>: edits e (entry.json), v1 and v2 by the Python in $PATCH, entry.json taking index-v2.json's sum
	python3 -I - "$1/repo" <<'PY'
import hashlib
import json
import os
import sys

repo = sys.argv[1]
e = json.load(open(repo + "/entry.json"))
v1 = json.load(open(repo + "/index-v1.json"))
v2 = json.load(open(repo + "/index-v2.json"))
exec(os.environ["PATCH"])
json.dump(v1, open(repo + "/index-v1.json", "w"))
raw = json.dumps(v2).encode()
open(repo + "/index-v2.json", "wb").write(raw)
e["index"]["sha256"] = hashlib.sha256(raw).hexdigest()
e["index"]["size"] = len(raw)
json.dump(e, open(repo + "/entry.json", "w"))
PY
}
copy_in
echo ' ' >>"$work/in/repo/index-v2.json"
refuses "a second signing into the same directory" "exists" sign "$pub" "$signed"
sign_refused "an index that is not the one entry.json names" "is not the file entry.json names" "$work/in"
copy_in
PATCH='v2["packages"]["ch.example.evil"] = v2["packages"]["ch.metaworx.massimo"]' patch_index "$work/in"
sign_refused "an index with another package" "not ch.metaworx.massimo alone" "$work/in"
copy_in
PATCH='v1["requests"]["uninstall"] = ["ch.example.victim"]' patch_index "$work/in"
sign_refused "an index that asks a client to uninstall an app" "install or uninstall" "$work/in"
copy_in
PATCH='v2["repo"]["address"] = "https://other.example/fdroid/repo"; v1["repo"]["address"] = v2["repo"]["address"]' patch_index "$work/in"
sign_refused "an index at another address" "the repository's address" "$work/in"
copy_in
PATCH='v2["repo"]["mirrors"] = [{"url": "https://other.example/fdroid/repo"}]' patch_index "$work/in"
sign_refused "an index with a mirror" "or it names a mirror" "$work/in"
copy_in
PATCH='v1["repo"]["address"] = "https://other.example/fdroid/repo"' patch_index "$work/in"
sign_refused "an index-v1 at another address" "index-v1.json: the repository's address" "$work/in"
copy_in
PATCH='v1["repo"]["mirrors"] = ["https://other.example/fdroid/repo"]' patch_index "$work/in"
sign_refused "an index-v1 with a mirror" "index-v1.json: the repository's address" "$work/in"
copy_in
PATCH='e["index"]["name"] = "/index-v1.json"' patch_index "$work/in"
sign_refused "an entry.json that names another index" "not /index-v2.json" "$work/in"
copy_in
PATCH='for v in v2["packages"]["ch.metaworx.massimo"]["versions"].values(): v["manifest"]["signer"]["sha256"] = ["0" * 64]' patch_index "$work/in"
sign_refused "an index that names another signer" "not signed by the one certificate" "$work/in"
copy_in
PATCH='for p in v1["packages"]["ch.metaworx.massimo"]: p["signer"] = "0" * 64' patch_index "$work/in"
sign_refused "an index-v1 that names another signer" "another sum or signer" "$work/in"
copy_in
PATCH='v1["apps"].append({"packageName": "ch.example.evil"})' patch_index "$work/in"
sign_refused "an index-v1 with another app" "has apps other than" "$work/in"
copy_in
PATCH='v1["packages"]["ch.example.evil"] = []' patch_index "$work/in"
sign_refused "an index-v1 with packages of another" "holds packages other than" "$work/in"
copy_in
PATCH='del v1["packages"]["ch.metaworx.massimo"][0]' patch_index "$work/in"
sign_refused "an index-v1 that lacks an APK of the list" "index-v1.json lists" "$work/in"
copy_in
PATCH='vs = v2["packages"]["ch.metaworx.massimo"]["versions"]; del vs[next(iter(vs))]' patch_index "$work/in"
sign_refused "an index-v2 that lacks an APK of the list" "index-v2.json lists" "$work/in"
copy_in
PATCH='vs = v2["packages"]["ch.metaworx.massimo"]["versions"]; vs["0" * 64] = dict(next(iter(vs.values())))' patch_index "$work/in"
sign_refused "an index-v2 with a version of no sum of the list" "is not an APK of the list" "$work/in"
copy_in
PATCH='for v in v2["packages"]["ch.metaworx.massimo"]["versions"].values(): v["file"]["size"] += 1' patch_index "$work/in"
sign_refused "an index-v2 that names another size" "has another size than the file" "$work/in"
copy_in
PATCH='e["diffs"] = {"1": {"name": "/diff/1.json"}}' patch_index "$work/in"
sign_refused "an entry.json that names diffs" "names diffs" "$work/in"
copy_in
sed -i 's#/releases/download/v0.18.0-alpha.3/#/releases/download/devel/#' "$work/in/apks.tsv"
sign_refused "a list that names an asset of no numbered release" "numbered release" "$work/in"
copy_in
cp "$work/in/repo/ch.metaworx.massimo_$code.apk" "$work/in/repo/ch.metaworx.massimo_1.apk"
sign_refused "an APK in the repository that the list does not name" "not in apks.tsv" "$work/in"

# An APK that the signed SHA256SUMS of its release do not name, whatever the
# index says of it.
swap_apk() { # <in dir> <apk name> <new apk file>: the file, its sums in the list and in both indexes
	local in=$1 apk=$2 new=$3 old newsum
	old=$(sha256sum "$in/repo/$apk" | cut -d' ' -f1)
	newsum=$(sha256sum "$new" | cut -d' ' -f1)
	cp "$new" "$in/repo/$apk"
	sed -i "s/$old/$newsum/" "$in/apks.tsv"
	OLD=$old NEW=$newsum SIZE=$(wc -c <"$new") PATCH='
versions = v2["packages"]["ch.metaworx.massimo"]["versions"]
for key in list(versions):
    if versions[key]["file"]["sha256"] == os.environ["OLD"]:
        version = versions.pop(key)
        version["file"]["sha256"] = os.environ["NEW"]
        version["file"]["size"] = int(os.environ["SIZE"])
        versions[os.environ["NEW"]] = version
for p in v1["packages"]["ch.metaworx.massimo"]:
    if p["hash"] == os.environ["OLD"]:
        p["hash"] = os.environ["NEW"]
        p["size"] = int(os.environ["SIZE"])
' patch_index "$in"
}
copy_in
swap_apk "$work/in" "ch.metaworx.massimo_$code.apk" "$(app_apk "$tag" 1)"
sign_refused "an APK that the signed SHA256SUMS do not name" "signed SHA256SUMS name" "$work/in"
# The same, where the releases' SHA256SUMS do name the APK, and it is of
# another signer or another package: sign.sh looks at the APK, not at what
# the index says of it.
for case in "another signer:is signed by the certificate:ch.metaworx.massimo:other" "another package:is the package ch.example.other:ch.example.other:app"; do
	IFS=: read -r what message pkg signer <<<"$case"
	foreign=$(mkapk "$pkg" "$code" "$name" "$signer")
	stub2=$work/stub-swap
	rm -rf "$stub2"
	cp -R "$good" "$stub2"
	add_release "$stub2" "$tag" "$foreign"
	copy_in
	swap_apk "$work/in" "ch.metaworx.massimo_$code.apk" "$foreign"
	STUB_DIR=$stub2 sign_refused "an APK of $what that the releases' SHA256SUMS name" "$message" "$work/in"
done
# 10b. WHICH releases the repository holds. The job that holds the key lists
# the releases itself and runs the rule on them; the first job's list is not
# taken as it is. A list that is not the rule's is refused, whether it leaves
# out the newest release, keeps only old ones, keeps a pre-release that the
# rule leaves out, or adds an old release: and so is a list that was right
# until a release was published, which a new run makes again.
asset_url() { echo "https://github.com/metaworx/massimo/releases/download/$1/massimo-android.apk"; }
good_plus() { # <name> <tag>: a copy of the stub $good with one more release, with the app
	local stub=$work/stub-$1
	rm -rf "$stub"
	cp -R "$good" "$stub"
	add_release "$stub" "$2" "$(app_apk "$2")"
	echo "$stub"
}
copy_from() { rm -rf "$work/in"; cp -R "$1" "$work/in"; }
copy_in
newer=$(good_plus newer v0.17.2)
STUB_DIR=$newer sign_refused "a list that leaves out the newest release" "and the rule keeps" "$work/in"
newer=$(good_plus stable18 v0.18.0)
STUB_DIR=$newer sign_refused "a list that keeps a pre-release older than the newest stable release" "and the rule keeps" "$work/in"
sed -i '\#/v0.18.0-alpha.3/#d' "$work/in/apks.tsv"
sign_refused "a list of old releases alone" "and the rule keeps" "$work/in"
copy_in
printf 'ch.metaworx.massimo_17000300.apk\t%064d\t%s\n' 0 "$(asset_url v0.17.0)" >>"$work/in/apks.tsv"
sign_refused "a list that adds an old release" "and the rule keeps" "$work/in"
copy_in
cp "$work/in/apks.tsv" "$work/apks-once.tsv"
cat "$work/apks-once.tsv" >>"$work/in/apks.tsv"
sign_refused "a list that names a release twice" "twice" "$work/in"

# The URL of each APK is the asset of its release in the repository, and none else.
copy_in
sed -i 's#github.com/metaworx/massimo/#github.com/other/massimo/#' "$work/in/apks.tsv"
sign_refused "a list that names another repository's asset" "is not the asset of the release" "$work/in"
copy_in
sed -i 's#https://github.com/#https://example.invalid/#' "$work/in/apks.tsv"
sign_refused "a list that names another host" "is not the asset of the release" "$work/in"
copy_in
sed -i 's#massimo-android.apk$#massimo-android.apk?x=1#' "$work/in/apks.tsv"
sign_refused "a list whose URL carries a query" "is not the asset of the release" "$work/in"

# The suggested version is the newest stable release's, and no other. The
# index of two versions, a stable release and an alpha above it.
copy_in
CODE_ALPHA=$code_alpha PATCH='a = v1["apps"][0]; a["suggestedVersionCode"] = os.environ["CODE_ALPHA"]; a["suggestedVersionName"] = "0.18.0-alpha.3"' patch_index "$work/in"
sign_refused "an index-v1 that suggests the alpha" "index-v1.json suggests the versionCode" "$work/in"
copy_in
PATCH='v1["apps"][0]["suggestedVersionName"] = "0.17.0"' patch_index "$work/in"
sign_refused "an index-v1 that suggests another version name" "index-v1.json suggests the version name" "$work/in"
copy_in
PATCH='for v in v2["packages"]["ch.metaworx.massimo"]["versions"].values(): v.pop("releaseChannels", None)' patch_index "$work/in"
sign_refused "an index-v2 that leaves the alpha unmarked" "has the release channels" "$work/in"
copy_in
PATCH='for v in v2["packages"]["ch.metaworx.massimo"]["versions"].values(): v["releaseChannels"] = ["Beta"]' patch_index "$work/in"
sign_refused "an index-v2 that marks the stable release as Beta" "has the release channels" "$work/in"
# ... where an older stable release is in the repository too: it is not the suggested one.
three=$(good_plus three v0.16.0)
STUB_DIR=$three publish "$work/pub3" >/dev/null
code_old=$(code_of v0.16.0)
copy_from "$work/pub3"
CODE_OLD=$code_old PATCH='a = v1["apps"][0]; a["suggestedVersionCode"] = os.environ["CODE_OLD"]; a["suggestedVersionName"] = "0.16.0"' patch_index "$work/in"
STUB_DIR=$three sign_refused "an index-v1 that suggests an older stable release" "index-v1.json suggests the versionCode" "$work/in"
copy_from "$work/pub3"
CODE_OLD=$code_old PATCH='
for v in v2["packages"]["ch.metaworx.massimo"]["versions"].values():
    if v["manifest"]["versionCode"] > int(os.environ["CODE_OLD"]):
        v["releaseChannels"] = ["Beta"]
' patch_index "$work/in"
STUB_DIR=$three sign_refused "an index-v2 that marks the stable release above an older one as Beta" "has the release channels" "$work/in"
# Alphas alone: no suggestion, and an index that makes one is refused; the one that does not is signed.
alphas_stub=$work/stub-alphas
STUB_DIR=$alphas_stub sign "$work/alphas" "$work/signed-alphas-only" >/dev/null || fail "sign.sh refused the repository of alphas alone"
code_first=$(code_of v0.17.0-alpha.1)
copy_from "$work/alphas"
CODE_FIRST=$code_first PATCH='a = v1["apps"][0]; a["suggestedVersionCode"] = os.environ["CODE_FIRST"]' patch_index "$work/in"
STUB_DIR=$alphas_stub sign_refused "an index-v1 of alphas alone that suggests the older one" "index-v1.json suggests the versionCode" "$work/in"
copy_from "$work/alphas"
CODE_FIRST=$code_first PATCH='for v in v2["packages"]["ch.metaworx.massimo"]["versions"].values():
    if v["manifest"]["versionCode"] > int(os.environ["CODE_FIRST"]):
        v["releaseChannels"] = ["Beta"]' patch_index "$work/in"
STUB_DIR=$alphas_stub sign_refused "an index-v2 of alphas alone that marks the newer one as Beta" "has the release channels" "$work/in"

# check-index.py itself, one defect at a time: what each index says of its
# APKs, the fields it may carry, its timestamps and its files. Called as sign.sh
# calls it, with the versions the APKs have (aapt2) and the suggested one.
versions_of() { # <in dir>: file name, versionCode and versionName of each APK of its apks.tsv
	local path badging
	while IFS=$'\t' read -r path _; do
		badging=$("$bt/aapt2" dump badging "$1/repo/$path" 2>/dev/null)
		printf '%s\t' "$path"
		sed -n "/^package: /{s/^package: name='[^']*' versionCode='\([0-9]*\)' versionName='\([^']*\)'.*/\1\t\2/p;q;}" <<<"$badging"
	done <"$1/apks.tsv"
}
versions_pub=$work/versions-pub.tsv
versions_of "$pub" >"$versions_pub"
[ "$(wc -l <"$versions_pub")" = 2 ] || fail "no versions read from the APKs of $pub"
check_index() { # <in dir> [<check-index.py options>]
	local in=$1
	shift
	python3 -I "$here/check-index.py" --repo "$in/repo" --apks "$in/apks.tsv" --versions "$versions_pub" \
		--suggested "$code_stable" --signer "$app_sum" --address https://massimo.metaworx.ch/fdroid/repo "$@"
}
index_refused() { # <what> <message> <in dir> [<check-index.py options>]
	local what=$1 message=$2 in=$3
	shift 3
	refuses "$what" "$message" check_index "$in" "$@"
}
check_index "$pub" || fail "check-index.py refuses the index publish.sh made"
versions_alphas=$work/versions-alphas.tsv
versions_of "$work/alphas" >"$versions_alphas"
check_index "$work/alphas" --versions "$versions_alphas" --suggested none ||
	fail "check-index.py refuses the index of alphas alone, with no suggested version"
index_refused "an index of alphas alone, held to the older one as the suggested version" "has the release channels" "$work/alphas" \
	--versions "$versions_alphas" --suggested "$code_first"

# The version the index names is the one the APK has, in both indexes.
copy_in
PATCH='for v in v2["packages"]["ch.metaworx.massimo"]["versions"].values(): v["manifest"]["versionCode"] += 1' patch_index "$work/in"
index_refused "an index-v2 with another versionCode than its APK's" "index-v2.json: .* has the versionCode" "$work/in"
copy_in
PATCH='for v in v2["packages"]["ch.metaworx.massimo"]["versions"].values(): v["manifest"]["versionName"] = "9.9.9"' patch_index "$work/in"
index_refused "an index-v2 with another versionName than its APK's" "index-v2.json: .* has the versionName" "$work/in"
copy_in
PATCH='for p in v1["packages"]["ch.metaworx.massimo"]: p["versionCode"] += 1' patch_index "$work/in"
index_refused "an index-v1 with another versionCode than its APK's" "index-v1.json: .* has the versionCode" "$work/in"
copy_in
PATCH='for p in v1["packages"]["ch.metaworx.massimo"]: p["versionName"] = "9.9.9"' patch_index "$work/in"
index_refused "an index-v1 with another versionName than its APK's" "index-v1.json: .* has the versionName" "$work/in"
copy_in
PATCH='for p in v1["packages"]["ch.metaworx.massimo"]: p["packageName"] = "ch.example.evil"' patch_index "$work/in"
index_refused "an index-v1 package of another packageName" "another sum or signer" "$work/in"

# Fields that a version of an APK alone does not have: a source archive and
# OBB files name files besides the APK, a preferred signer another key.
for field in src obbMainFile obbPatchFile; do
	copy_in
	FIELD=$field PATCH='for v in v2["packages"]["ch.metaworx.massimo"]["versions"].values(): v[os.environ["FIELD"]] = {"name": "/evil.bin", "sha256": "0" * 64, "size": 1}' patch_index "$work/in"
	index_refused "an index-v2 version with a $field" "has the field $field" "$work/in"
done
for field in srcname obbMainFile obbPatchFile; do
	copy_in
	FIELD=$field PATCH='for p in v1["packages"]["ch.metaworx.massimo"]: p[os.environ["FIELD"]] = "evil.bin"' patch_index "$work/in"
	index_refused "an index-v1 package with a $field" "has the field $field" "$work/in"
done
copy_in
PATCH='v2["packages"]["ch.metaworx.massimo"]["metadata"]["preferredSigner"] = "0" * 64' patch_index "$work/in"
index_refused "an index-v2 with another preferred signer" "preferred signer" "$work/in"
copy_in
PATCH='for v in v2["packages"]["ch.metaworx.massimo"]["versions"].values(): v["releaseChannels"] = ["Alpha"]' patch_index "$work/in"
index_refused "an index-v2 with a release channel other than Beta" "has the release channels" "$work/in"

# The timestamps, which F-Droid's client compares with the ones it holds: a
# date in the future would leave every later index unread. At most 7 days in
# the past (the signing job takes the index about an hour after it was made, or
# up to a day after, where it is run again alone within its artifact's one day)
# and at most 1 hour in the future.
ts_refused() { # <what> <message> <python: the assignment>
	copy_in
	PATCH="import time
$3" patch_index "$work/in"
	index_refused "$1" "$2" "$work/in"
}
ts_accepted() { # <what> <python: the assignment>
	copy_in
	PATCH="import time
$2" patch_index "$work/in"
	check_index "$work/in" || fail "$1 was refused"
}
ts_refused "an entry.json dated in the year 2100" "entry.json's timestamp is" 'e["timestamp"] = 4102444800000'
ts_refused "an entry.json dated in the year 2000" "entry.json's timestamp is" 'e["timestamp"] = 946684800000'
ts_refused "an entry.json dated an hour and a minute ahead" "entry.json's timestamp is" 'e["timestamp"] = int(time.time() * 1000) + 61 * 60 * 1000'
ts_refused "an entry.json dated 7 days and a minute back" "entry.json's timestamp is" 'e["timestamp"] = int(time.time() * 1000) - (7 * 24 * 60 + 1) * 60 * 1000'
ts_refused "an entry.json dated in seconds" "entry.json's timestamp is" 'e["timestamp"] = int(time.time())'
ts_refused "an index-v2 dated in the year 2100" "index-v2.json's repo.timestamp is" 'v2["repo"]["timestamp"] = 4102444800000'
ts_refused "an index-v2 dated in the year 2000" "index-v2.json's repo.timestamp is" 'v2["repo"]["timestamp"] = 946684800000'
ts_refused "an index-v2 dated an hour and a minute ahead" "index-v2.json's repo.timestamp is" 'v2["repo"]["timestamp"] = int(time.time() * 1000) + 61 * 60 * 1000'
ts_refused "an index-v2 dated 7 days and a minute back" "index-v2.json's repo.timestamp is" 'v2["repo"]["timestamp"] = int(time.time() * 1000) - (7 * 24 * 60 + 1) * 60 * 1000'
ts_refused "an index-v1 dated in the year 2100" "index-v1.json's repo.timestamp is" 'v1["repo"]["timestamp"] = 4102444800000'
ts_refused "an index-v1 dated in the year 2000" "index-v1.json's repo.timestamp is" 'v1["repo"]["timestamp"] = 946684800000'
ts_refused "an index-v1 dated an hour and a minute ahead" "index-v1.json's repo.timestamp is" 'v1["repo"]["timestamp"] = int(time.time() * 1000) + 61 * 60 * 1000'
ts_refused "an index-v1 dated 7 days and a minute back" "index-v1.json's repo.timestamp is" 'v1["repo"]["timestamp"] = int(time.time() * 1000) - (7 * 24 * 60 + 1) * 60 * 1000'
# Within the window: the job that signs ran days after the one that made the
# index, which it does not, or the runner's clock is a little ahead of this one's.
ts_accepted "every timestamp 6 days back" 'e["timestamp"] = int(time.time() * 1000) - 6 * 24 * 3600 * 1000; v2["repo"]["timestamp"] = e["timestamp"]; v1["repo"]["timestamp"] = e["timestamp"]'
ts_accepted "every timestamp half an hour ahead" 'e["timestamp"] = int(time.time() * 1000) + 30 * 60 * 1000; v2["repo"]["timestamp"] = e["timestamp"]; v1["repo"]["timestamp"] = e["timestamp"]'
copy_in
PATCH='e["timestamp"] = 4102444800000; v2["repo"]["timestamp"] = e["timestamp"]; v1["repo"]["timestamp"] = e["timestamp"]' patch_index "$work/in"
sign_refused "an index of every timestamp in the year 2100" "entry.json's timestamp is" "$work/in"

# No link among the index files, here or in sign.sh, which copies them.
for f in entry.json index-v1.json index-v2.json; do
	copy_in
	mv "$work/in/repo/$f" "$work/in/repo/$f.real"
	ln -s "$f.real" "$work/in/repo/$f"
	sign_refused "$f as a link" "is not a plain file (it is missing, or a link)" "$work/in"
done
copy_in
mv "$work/in/apks.tsv" "$work/in/apks.tsv.real"
ln -s apks.tsv.real "$work/in/apks.tsv"
sign_refused "apks.tsv as a link" "is not a plain file (it is missing, or a link)" "$work/in"
copy_in
mv "$work/in/repo/ch.metaworx.massimo_$code.apk" "$work/in/repo/apk.real"
ln -s apk.real "$work/in/repo/ch.metaworx.massimo_$code.apk"
sign_refused "an APK as a link" "is not a plain file of" "$work/in"
for f in entry.json index-v1.json; do
	copy_in
	mv "$work/in/repo/$f" "$work/in/repo/$f.real"
	ln -s "$f.real" "$work/in/repo/$f"
	index_refused "$f as a link, for check-index.py" "$f is a link" "$work/in"
done
copy_in
mv "$work/in/repo/index-v2.json" "$work/in/repo/index-v2.json.real"
ln -s index-v2.json.real "$work/in/repo/index-v2.json"
index_refused "index-v2.json as a link, for check-index.py" "index-v2.json is missing" "$work/in"
copy_in
mv "$work/in/repo/ch.metaworx.massimo_$code.apk" "$work/in/repo/apk.real"
ln -s apk.real "$work/in/repo/ch.metaworx.massimo_$code.apk"
index_refused "an APK as a link, for check-index.py" "is not in the repository" "$work/in"

# The keystore's password is given to the programs that open the keystore,
# keytool, apksigner sign and jarsigner, and to no other, though the caller
# has it in its environment: every program here is stood in for by a spy that
# notes it, and that is the real one otherwise. The spies also sign with a
# second key where told to, which the signature read back must refuse.
spy=$work/spy
mkdir "$spy" "$work/bt-spy"
cat >"$spy/spy" <<'SPY'
#!/usr/bin/env bash
# The real program, noting that it ran and whether it had FDROID_KS_PASS.
name=$(basename "$0")
echo "$name" >>"$SPY_CALLS"
args=("$@")
signing=0
alt=""
case "$name" in
apksigner)
	[ "${1:-}" != sign ] || signing=1
	alt=${SPY_KS_APKSIGNER:-}
	;;
jarsigner)
	signing=1
	for a in "$@"; do [ "$a" != -verify ] || signing=0; done
	alt=${SPY_KS_JARSIGNER:-}
	;;
keytool) [ "${1:-}" != -exportcert ] || signing=1 ;;
esac
if [ "$signing" = 0 ] && [ -n "${FDROID_KS_PASS:-}" ]; then
	echo "$name $*" >>"$SPY_SEEN"
fi
if [ "$signing" = 1 ] && [ -n "$alt" ]; then
	for i in "${!args[@]}"; do
		case "${args[$i]}" in --ks | -keystore) args[i + 1]=$alt ;; esac
	done
fi
if [ -x "$SPY_BT/$name" ]; then
	exec "$SPY_BT/$name" "${args[@]}"
fi
PATH=${PATH#"$SPY_DIR:"}
exec "$name" "${args[@]}"
SPY
chmod +x "$spy/spy"
for n in gh openssl python3 sha256sum base64 tar gzip keytool jarsigner; do ln -s spy "$spy/$n"; done
for n in aapt2 apksigner; do ln -s "$spy/spy" "$work/bt-spy/$n"; done
spied() { # <command...>: with the spies in front, noting in $SPY_SEEN what saw the password
	PATH=$spy:$PATH BUILD_TOOLS=$work/bt-spy SPY_DIR=$spy SPY_BT=$bt SPY_CALLS=$work/spy-calls SPY_SEEN=$work/spy-seen "$@"
}
: >"$work/spy-calls"
: >"$work/spy-seen"
spied sign "$pub" "$work/signed-spied" --index-asset "$work/spied.tar.gz" >/dev/null || fail "sign.sh failed beside the spies"
[ -n "$FDROID_KS_PASS" ] || fail "the test has no password to look for"
[ ! -s "$work/spy-seen" ] || { cat "$work/spy-seen" >&2; fail "a program that does not open the keystore had the keystore's password"; }
for n in gh openssl python3 sha256sum base64 tar gzip keytool jarsigner aapt2 apksigner; do
	grep -qx "$n" "$work/spy-calls" || fail "the spy of $n never ran: the check of the password's reach looks at nothing"
done
rm -rf "$work/signed-spied" "$work/spied.tar.gz"
# apksigner signing entry.jar with another key than the committed one
SPY_KS_APKSIGNER=$keys/fdroid2.p12 spied sign_refused "an entry.jar signed by another key" "apksigner reads entry.jar as signed by" "$pub"
# jarsigner signing index-v1.jar with another key than the committed one
SPY_KS_JARSIGNER=$keys/fdroid2.p12 spied sign_refused "an index-v1.jar signed by another key" "keytool reads index-v1.jar as signed by" "$pub"
echo "fdroid test: what sign.sh refuses: ok"

# 11. What is passed on is a list: whatever else the first job's directory
# holds (the v0 index, a page, status files, a script, a web page among the
# icons) stays behind, and the icons and graphics, PNG and JPEG, go on.
copy_in
mkdir -p "$work/in/repo/status" "$work/in/repo/icons-120" "$work/in/repo/ch.metaworx.massimo/en-US/phoneScreenshots" "$work/in/extra"
echo x >"$work/in/repo/index.xml"
echo x >"$work/in/repo/index.html"
echo x >"$work/in/repo/status/build.json"
echo x >"$work/in/repo/icons/evil.html"
echo x >"$work/in/repo/icons/evil.sh"
echo x >"$work/in/extra/evil.sh"
cp "$root/internal/server/ui/brand/tile-192.png" "$work/in/repo/icons-120/ch.metaworx.massimo.png"
cp "$root/internal/server/ui/brand/tile-192.png" "$work/in/repo/ch.metaworx.massimo/en-US/phoneScreenshots/1.png"
sign "$work/in" "$work/signed2" >/dev/null
extra=$(cd "$work/signed2" && find . -type f | sed 's#^\./##' | sort)
[ "$extra" = "$(printf '%s\n' "$want_files" fdroid/repo/icons-120/ch.metaworx.massimo.png \
	fdroid/repo/ch.metaworx.massimo/en-US/phoneScreenshots/1.png | sort)" ] ||
	fail "sign.sh passed on $(echo "$extra" | tr '\n' ' ')"
echo "fdroid test: what sign.sh passes on: ok"

# 12. The site (packaging/site/build.sh) from the signed repository and from
# its index alone, as a run of main builds it: the APKs fetched again by the
# list from files standing in for GitHub's, each checked by the sum the signed
# index names; the page /fdroid/ with the fingerprint of the throwaway
# certificate, and a stand-in for the QR code, which is drawn once from main's
# internal/qrcode; the page at the repository's own address, /fdroid/repo/,
# which is the site's file and no part of the repository; and what the build
# refuses, each for its own reason: the jars (their signatures, their signer,
# what they hold), the index against entry.json, the list against the index,
# the tarball's files, the APKs. No apt repository and no docs here:
# --no-apt --no-docs.
site_sh=$root/packaging/site/build.sh
site_stub=$work/stub-site
cp -R "$good" "$site_stub"
qr=$work/fdroid-qr.svg
printf '<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1"><title>stand-in</title></svg>\n' >"$qr"
fp=${fdroid_sum^^}
# A curl of the test's own, first on the PATH for the site's build and nowhere
# else: the one address GitHub gives a release's app, and only where --proto
# and --proto-redir are both =https, is a file of the release in $STUB_DIR;
# every other address is refused, whatever its scheme.
mkdir "$work/curl-bin"
cat >"$work/curl-bin/curl" <<'CURL'
#!/usr/bin/env bash
# curl for the site's build: the releases of $STUB_DIR.
set -euo pipefail
out="" url="" proto="" redir=""
while [ $# -gt 0 ]; do
	case "$1" in
	-o) out=$2; shift ;;
	--proto) proto=$2; shift ;;
	--proto-redir) redir=$2; shift ;;
	--retry) shift ;;
	-*) ;;
	*) url=$1 ;;
	esac
	shift
done
if [ "$proto" != =https ] || [ "$redir" != =https ]; then
	echo "curl stub: --proto and --proto-redir are not both =https" >&2
	exit 2
fi
prefix=https://github.com/metaworx/massimo/releases/download/
case "$url" in
"$prefix"*/massimo-android.apk) asset=massimo-android.apk ;;
"$prefix"*/massimo-server-android.apk) asset=massimo-server-android.apk ;;
*)
	echo "curl stub: $url is no asset of a release of metaworx/massimo" >&2
	exit 3
	;;
esac
src=${url#"$prefix"}
src=$STUB_DIR/releases/${src%"/$asset"}/$asset
[ -f "$src" ] || { echo "curl stub: (22) the requested URL returned error: 404" >&2; exit 22; }
cp "$src" "$out"
CURL
chmod +x "$work/curl-bin/curl"
build_site() { # <out> [<build.sh options>]
	local out=$1
	shift
	PATH=$work/curl-bin:$PATH "$site_sh" --out "$out" --no-apt --no-docs --fdroid-cert "$keys/fdroid.pem" --fdroid-qr "$qr" "$@"
}
# edit_asset <index asset> <out> <command run in the unpacked asset>: the asset
# again, packed as sign.sh packs it, after the command.
edit_asset() {
	local t=$work/edit-asset
	rm -rf "$t"
	mkdir "$t"
	tar -C "$t" -xzf "$1"
	(cd "$t" && eval "$3")
	tar -C "$t" --sort=name --mtime=@0 --owner=0 --group=0 --numeric-owner -cf - fdroid | gzip -9 -n >"$2"
}
repo_apks() { find "$1" -maxdepth 1 -name '*.apk' -printf '%f ' | tr ' ' '\n' | sort | tr '\n' ' '; }
# repo_copy <dir>: a fresh copy of the signed repository, which the tests then spoil.
repo_copy() {
	rm -rf "${1:?}"
	mkdir "$1"
	cp -R "$signed/fdroid/repo/." "$1/"
}
# sign_jar <repository directory> <entry|index-v1> <key>: the jar of the JSON file
# beside it, made again and signed by $keys/<key>.p12 as sign.sh signs it:
# entry.jar by apksigner (the JAR signature alone), index-v1.jar by jarsigner
# (SHA1 digests, SHA1withRSA).
sign_jar() {
	local dir=$1 name=$2 key=$3
	rm -f "${dir:?}/$name.jar"
	python3 -I - "$dir/$name.jar" "$dir/$name.json" "$name.json" <<'PY'
import sys
import zipfile

with zipfile.ZipFile(sys.argv[1], "w") as z:
    z.write(sys.argv[2], sys.argv[3])
PY
	if [ "$name" = entry ]; then
		"$bt/apksigner" sign --ks "$keys/$key.p12" --ks-key-alias fdroid --ks-pass env:FDROID_KS_PASS --min-sdk-version 23 \
			--max-sdk-version 24 --v1-signing-enabled true --v2-signing-enabled false --v3-signing-enabled false \
			--v4-signing-enabled false "$dir/$name.jar" >/dev/null
	else
		jarsigner -keystore "$keys/$key.p12" -storetype PKCS12 -storepass:env FDROID_KS_PASS -digestalg SHA1 \
			-sigalg SHA1withRSA "$dir/$name.jar" fdroid >/dev/null
	fi
}
# forge_jar <repository directory> <entry|index-v1>: the jar of the JSON file
# beside it, signed by ANOTHER key ($keys/fdroid2.p12) under the signature name
# X, its block then renamed X.rsa, and the genuine jar's block, FDROID.RSA, put
# in beside it with no signature file. Java pairs X.SF with X.rsa, whatever the
# case, and verifies the other key's signature; a reader that looks for the
# block by its capitals finds the genuine one.
forge_jar() {
	local dir=$1 name=$2 genuine=$work/genuine-$2.jar
	local -a alg=()
	cp "$dir/$name.jar" "$genuine"
	rm -f "${dir:?}/$name.jar"
	python3 -I - "$dir/$name.jar" "$dir/$name.json" "$name.json" <<'PY'
import sys
import zipfile

with zipfile.ZipFile(sys.argv[1], "w") as z:
    z.write(sys.argv[2], sys.argv[3])
PY
	if [ "$name" = index-v1 ]; then
		alg=(-digestalg SHA1 -sigalg SHA1withRSA)
	fi
	jarsigner -keystore "$keys/fdroid2.p12" -storetype PKCS12 -storepass:env FDROID_KS_PASS "${alg[@]}" -sigfile X \
		"$dir/$name.jar" fdroid >/dev/null
	python3 -I - "$genuine" "$dir/$name.jar" <<'PY'
import sys
import zipfile

with zipfile.ZipFile(sys.argv[1]) as genuine, zipfile.ZipFile(sys.argv[2]) as src, zipfile.ZipFile(sys.argv[2] + ".new", "w") as dst:
    for item in src.infolist():
        dst.writestr(item.filename.replace("META-INF/X.RSA", "META-INF/X.rsa"), src.read(item.filename))
    dst.writestr("META-INF/FDROID.RSA", genuine.read("META-INF/FDROID.RSA"))
PY
	mv "$dir/$name.jar.new" "$dir/$name.jar"
}
# add_member <repository directory> <entry|index-v1> <member> <content file>: the
# genuine jar with one more member.
add_member() {
	python3 -I - "$1/$2.jar" "$3" "$4" <<'PY'
import sys
import zipfile

jar, member, source = sys.argv[1:4]
with zipfile.ZipFile(jar) as src, zipfile.ZipFile(jar + ".new", "w") as dst:
    for item in src.infolist():
        dst.writestr(item, src.read(item.filename))
    dst.writestr(member, open(source, "rb").read())
PY
	mv "$1/$2.jar.new" "$1/$2.jar"
}
# polyglot_jar <genuine jar> <forged file> <name> <out jar>: the genuine jar, as
# Java reads it, with a second archive in its end-of-archive comment: the forged
# file under <name>, a manifest, a signature file and a block (the last two
# junk). The second archive's own end-of-archive record is the last in the file,
# with a comment length of 1 that nothing follows and a central directory offset
# that no local file header stands at: Java passes over it and finds the genuine
# jar's record, where a reader that takes the last record in the file (Python's
# zipfile) reads the second archive.
polyglot_jar() {
	python3 -I - "$@" <<'PY'
import io
import struct
import sys
import zipfile

genuine, forged, name, out = sys.argv[1:5]
with open(genuine, "rb") as f:
    jar = f.read()
assert jar[-22:-18] == b"PK\x05\x06" and jar[-2:] == b"\0\0", "the genuine jar ends with a record that has no comment"
buf = io.BytesIO()
with zipfile.ZipFile(buf, "w", zipfile.ZIP_STORED) as z:
    with open(forged, "rb") as f:
        z.writestr(name, f.read())
    z.writestr("META-INF/MANIFEST.MF", b"Manifest-Version: 1.0\r\n\r\n")
    z.writestr("META-INF/A.SF", b"x")
    z.writestr("META-INF/A.RSA", b"x")
second = buf.getvalue()
_, _, _, entries, _, cd_size, cd_offset, _ = struct.unpack("<4sHHHHIIH", second[-22:])
body = second[:-22]
# Four junk bytes lead the second archive: its offsets are shifted by them, so
# that the offset of its central directory, taken from the last record's own
# position, falls on the junk and not on a local file header.
pad = 4
cd = bytearray(body[cd_offset:cd_offset + cd_size])
i = 0
while i < len(cd):
    assert cd[i:i + 4] == b"PK\x01\x02"
    name_len, extra_len, comment_len = struct.unpack("<HHH", cd[i + 28:i + 34])
    offset = struct.unpack("<I", cd[i + 42:i + 46])[0]
    cd[i + 42:i + 46] = struct.pack("<I", offset + pad)
    i += 46 + name_len + extra_len + comment_len
rest = b"JUNK" + body[:cd_offset] + bytes(cd)
rest += struct.pack("<4sHHHHIIH", b"PK\x05\x06", 0, 0, entries, entries, cd_size, pad + cd_offset, 1)
with open(out, "wb") as f:
    f.write(jar[:-2] + struct.pack("<H", len(rest)) + rest)
PY
}
# What the site keeps of packaging/site/fdroid-repo.html: the whole of it where
# the repository holds the add-on (ADDON=1), and without the add-on's blocks
# where it does not.
ADDON=0
repo_template() { # prints what the page at the repository's address is to be
	if [ "$ADDON" = 1 ]; then
		cat "$root/packaging/site/fdroid-repo.html"
	else
		sed '/<!-- BEGIN ADDON /,/<!-- END ADDON /d' "$root/packaging/site/fdroid-repo.html"
	fi
}
# repo_page_ok <site>: the page at the repository's address, fdroid/repo/index.html, which a browser that
# opens the address finds in place of a 404: English and German, the address, a link to /fdroid/ in each
# language, and no fingerprint (/fdroid/ is the one place of it), no placeholder; the committed template
# as it is, so that it is the site's own file and none of the repository's; and neither template of the
# pages /fdroid/ and /fdroid/repo/ at the site's root.
repo_page_ok() {
	local site=$1 page=$1/fdroid/repo/index.html t
	[ -s "$page" ] || fail "$site has no page at the repository's address, fdroid/repo/index.html"
	grep -q 'id="en"' "$page" || fail "the page at the repository's address has no English"
	grep -q 'id="de"' "$page" || fail "the page at the repository's address has no German"
	[ "$(grep -cF '<pre><code>https://massimo.metaworx.ch/fdroid/repo</code></pre>' "$page")" = 2 ] ||
		fail "the page at the repository's address does not show the address in both languages"
	[ "$(grep -cF 'href="/fdroid/"' "$page")" = 2 ] ||
		fail "the page at the repository's address does not link /fdroid/ in both languages"
	# A fingerprint of either certificate, as a run of 64 hex digits or in pairs with colons, is not in the page.
	! grep -qE '[0-9A-Fa-f]{64}|([0-9A-Fa-f]{2}:){7}[0-9A-Fa-f]{2}' "$page" ||
		fail "the page at the repository's address shows a fingerprint: /fdroid/ is its one place"
	! grep -qF '{{' "$page" || fail "the page at the repository's address keeps a placeholder"
	cmp -s <(repo_template) "$page" || fail "the page at the repository's address is not packaging/site/fdroid-repo.html, with the add-on's part where the repository has it"
	for t in fdroid.html fdroid-repo.html; do
		[ ! -e "$site/$t" ] || fail "the template $t is a page at the root of $site"
	done
}
# repo_is <signed repository> <site> <what the failure says>: the site's fdroid/repo is the signed repository,
# file for file, and one file more, the page at its address, which is the site's own and no file of the
# repository's: it is taken away (and checked to be the committed template) before the two are compared.
repo_is() {
	local rest=$work/repo-is
	[ ! -e "$1/index.html" ] || fail "the signed repository holds an index.html: the test says nothing"
	rm -rf "$rest"
	cp -R "$2/fdroid/repo" "$rest"
	cmp -s <(repo_template) "$rest/index.html" || fail "$2 has no page at the repository's address, or not the committed one"
	rm "$rest/index.html"
	diff -r "$1" "$rest" >/dev/null || fail "$3"
}
shown() { # <page>: the page without its comments, which a reader does not see
	python3 -I -c 'import re, sys; sys.stdout.write(re.sub(r"<!--.*?-->", "", open(sys.argv[1], encoding="utf-8").read(), flags=re.S))' "$1"
}
page_ok() { # <site>: the page, its link, its QR code and the home's link, the links checked
	local site=$1 page=$1/fdroid/index.html
	[ -s "$page" ] || fail "$site has no page /fdroid/"
	grep -qF "<pre><code>$fp</code></pre>" "$page" || fail "the page does not show the fingerprint $fp"
	grep -qF "href=\"https://fdroid.link/#https://massimo.metaworx.ch/fdroid/repo?fingerprint=$fp\"" "$page" ||
		fail "the page's link is not fdroid.link's with the fingerprint $fp"
	grep -qF '<pre><code>https://massimo.metaworx.ch/fdroid/repo</code></pre>' "$page" || fail "the page does not show the address"
	grep -qF "<pre><code>$(cert_sha "$root/app/android/signing/app-cert.pem")</code></pre>" "$page" ||
		fail "the page does not show the app's fingerprint"
	grep -q 'id="en"' "$page" || fail "the page has no English"
	grep -q 'id="de"' "$page" || fail "the page has no German"
	! grep -qF '{{' "$page" || fail "the page keeps a placeholder"
	# The add-on's parts, in both languages, where the repository holds it and
	# nowhere else: how to install it, and its signer's line.
	if [ "$ADDON" = 1 ]; then
		[ "$(grep -c '<h3>Massimo Server, ' "$page")" = 2 ] || fail "the page does not have the add-on's part in each language"
		[ "$(grep -cF 'massimo-server-android.apk' "$page")" = 4 ] || fail "the page does not say how to get and check the add-on in each language"
		[ "$(grep -cF 'massimo-server-android.apk' "$site/fdroid/repo/index.html")" = 2 ] ||
			fail "the page at the repository's address does not say how to get the add-on in each language"
	else
		for t in "$page" "$site/fdroid/repo/index.html"; do
			! shown "$t" | grep -qE 'Massimo Server|massimo-server' ||
				fail "a site whose repository has no add-on names it on $t"
		done
	fi
	cmp -s "$qr" "$site/fdroid/fdroid-qr.svg" || fail "the page's QR code is not the committed file"
	grep -qF 'href="https://massimo.metaworx.ch/fdroid/"' "$site/index.html" || fail "the home does not link the page"
	repo_page_ok "$site"
	python3 -I "$root/packaging/site/site.py" check --no-docs --out "$site" >/dev/null || fail "a link of the site's pages is dead"
}

# From the signed repository, as a release's run hands it over.
build_site "$work/site-a" --fdroid "$signed/fdroid/repo" >"$work/site-a.out"
repo_is "$signed/fdroid/repo" "$work/site-a" "the site's repository is not the signed one"
page_ok "$work/site-a"
# From the index alone, the APKs fetched by the list and every one checked.
build_site "$work/site-b" --fdroid-index "$asset" >"$work/site-b.out"
repo_is "$signed/fdroid/repo" "$work/site-b" "the repository built from the index alone is not the signed one"
page_ok "$work/site-b"
echo "fdroid test: the site from the repository and from the index alone: ok"

# The newest index is the one made last, not the one of the highest version:
# the index of v0.18.0-alpha.3 is the older here, the alphas' of v0.17.1 the
# newer, and a rolling release and a draft carry newer ones still, which are
# no numbered release's.
STUB_DIR=$work/stub-alphas sign "$work/alphas" "$work/signed-alphas" --index-asset "$work/alphas-index.tar.gz" >/dev/null
cp "$asset" "$site_stub/releases/v0.18.0-alpha.3/massimo-fdroid-index.tar.gz"
cp "$work/alphas-index.tar.gz" "$site_stub/releases/v0.17.1/massimo-fdroid-index.tar.gz"
cp "$site_stub/releases/v0.17.1/massimo-fdroid-index.tar.gz" "$site_stub/releases/release_devel/"
cp "$site_stub/releases/v0.17.1/massimo-fdroid-index.tar.gz" "$site_stub/releases/v0.19.0-alpha.1/"
touch -d '2026-12-01 10:00:00 UTC' "$site_stub/releases/v0.18.0-alpha.3/massimo-fdroid-index.tar.gz"
touch -d '2026-12-02 10:00:00 UTC' "$site_stub/releases/v0.17.1/massimo-fdroid-index.tar.gz"
touch -d '2026-12-03 10:00:00 UTC' "$site_stub/releases/release_devel/massimo-fdroid-index.tar.gz" \
	"$site_stub/releases/v0.19.0-alpha.1/massimo-fdroid-index.tar.gz"
STUB_DIR=$site_stub build_site "$work/site-c1" --fdroid-index newest >"$work/site-c1.out" 2>&1
grep -q 'the F-Droid index of v0.17.1$' "$work/site-c1.out" || fail "the newest index is not the one of v0.17.1"
repo_is "$work/signed-alphas/fdroid/repo" "$work/site-c1" "the newest index's repository is not the alphas'"
page_ok "$work/site-c1"
touch -d '2026-12-04 10:00:00 UTC' "$site_stub/releases/v0.18.0-alpha.3/massimo-fdroid-index.tar.gz"
STUB_DIR=$site_stub build_site "$work/site-c2" --fdroid-index newest >"$work/site-c2.out" 2>&1
grep -q 'the F-Droid index of v0.18.0-alpha.3$' "$work/site-c2.out" || fail "the index made last is not the one of v0.18.0-alpha.3"
repo_is "$signed/fdroid/repo" "$work/site-c2" "the newest index's repository is not the signed one"
[ "$(repo_apks "$work/site-c1/fdroid/repo")" != "$(repo_apks "$work/site-c2/fdroid/repo")" ] || fail "the two indexes hold the same APKs: the test says nothing"
echo "fdroid test: the newest index is the one made last: ok"

# While no release carries an index, the site has no repository and no page,
# and the build is not an error: there is nothing online to take offline.
none=$(new_stub none)
add_release "$none" v0.18.0-alpha.3 "$(app_apk v0.18.0-alpha.3)"
STUB_DIR=$none build_site "$work/site-d" --fdroid-index newest >"$work/site-d.out" 2>&1 || fail "a build where no release carries an index failed"
grep -q 'no release carries massimo-fdroid-index.tar.gz' "$work/site-d.out" || fail "the build does not say that no release carries an index"
[ ! -e "$work/site-d/fdroid" ] || fail "a site without an index has an fdroid directory"
! grep -qF 'massimo.metaworx.ch/fdroid' "$work/site-d/index.html" || fail "a site without the repository links its page"
# The link of the home page is a block the page's absence leaves out, and
# the docs' landing pages (site.py docs) do the same.
python3 -I - "$root/packaging/site/site.py" "$root" <<'PY' || fail "site.py does not keep the home's link to /fdroid/ exactly where the page is (above)"
import importlib.util
import sys

spec = importlib.util.spec_from_file_location("site_py", sys.argv[1])
site = importlib.util.module_from_spec(spec)
spec.loader.exec_module(site)
with_page = site.home_of(sys.argv[2], "alpha", "alpha", True)
without = site.home_of(sys.argv[2], "alpha", "alpha")
assert 'href="https://massimo.metaworx.ch/fdroid/"' in with_page["main"], "the home's link"
assert 'href="https://massimo.metaworx.ch/fdroid/"' not in without["main"] and "BEGIN FDROID" not in without["main"], "the link without the page"
assert "Windows" in without["main"] and "Homebrew" in without["main"], "the rest of the home"
PY
# The sites above are built without the documents, so the home's links to
# them lead nowhere, and check --no-docs leaves those alone and no other: a
# check of a site to deploy, without the flag, finds them.
mkdir -p "$work/site-links"
printf '<a href="docs/install/linux.html">d</a>\n' >"$work/site-links/index.html"
check_links() { python3 -I "$root/packaging/site/site.py" check --out "$work/site-links" "$@"; }
! check_links >/dev/null 2>&1 || fail "site.py check passes a home whose link into docs/ is dead"
check_links --no-docs >/dev/null || fail "site.py check --no-docs counts a link into docs/ as dead"
printf '<a href="gone.html">g</a>\n' >>"$work/site-links/index.html"
! check_links --no-docs >/dev/null 2>&1 || fail "site.py check --no-docs passes another dead link"
mkdir "$work/site-links/docs"
rc=0
check_links --no-docs >/dev/null 2>&1 || rc=$?
[ "$rc" = 2 ] || fail "site.py check --no-docs takes a site that has the documents (exit $rc, not 2)"
echo "fdroid test: no index yet: ok"

# What the build refuses: nothing is written, and the build says why.
site_refused() { # <what> <message> <build.sh options>
	local what=$1 message=$2
	shift 2
	refuses "$what" "$message" build_site "$work/site-refused" "$@"
	nothing "$work/site-refused"
}
broken=$work/stub-broken
cp -R "$site_stub" "$broken"
rm "$broken/releases/v0.18.0-alpha.3/massimo-android.apk"
STUB_DIR=$broken site_refused "an index whose APK is gone" "not fetched from" --fdroid-index "$asset"
cp -R "$site_stub" "$work/stub-swapped"
cp "$(app_apk v0.18.0-alpha.2)" "$work/stub-swapped/releases/v0.18.0-alpha.3/massimo-android.apk"
STUB_DIR=$work/stub-swapped site_refused "an APK that is not the one the index names" "is not the APK the signed index names" \
	--fdroid-index "$asset"
STUB_DIR=$site_stub STUB_FAIL=1 site_refused "a listing of the releases that fails" "not listed" --fdroid-index newest
site_refused "a repository signed by another certificate" "is not signed by" --fdroid "$signed/fdroid/repo" --fdroid-cert "$keys/fdroid2.pem"
site_refused "a repository whose certificate is no certificate" "is no certificate" --fdroid "$signed/fdroid/repo" --fdroid-cert "$qr"
site_refused "a page without its QR code" "needs its QR code" --fdroid "$signed/fdroid/repo" --fdroid-qr "$work/no-qr.svg"
mkdir "$work/incomplete"
cp -R "$signed/fdroid/repo/." "$work/incomplete/"
rm "$work/incomplete/entry.jar"
site_refused "a repository without entry.jar" "has no entry.jar" --fdroid "$work/incomplete"
rm -r "$work/incomplete"
mkdir "$work/incomplete"
cp -R "$signed/fdroid/repo/." "$work/incomplete/"
find "$work/incomplete" -name '*.apk' -delete
site_refused "a repository without an APK" "holds no APK" --fdroid "$work/incomplete"
rm -r "$work/incomplete"
mkdir "$work/incomplete"
cp -R "$signed/fdroid/repo/." "$work/incomplete/"
ln -s /dev/null "$work/incomplete/evil.png"
site_refused "a repository that holds a link" "is no file" --fdroid "$work/incomplete"
edit_asset "$asset" "$work/with-apk.tar.gz" 'echo x >fdroid/repo/ch.metaworx.massimo_1.apk'
site_refused "an index that holds an APK" "holds APKs" --fdroid-index "$work/with-apk.tar.gz"
edit_asset "$asset" "$work/odd-path.tar.gz" "sed -i '1s#^[^\\t]*#../evil.apk#' fdroid/apks.tsv"
site_refused "an index that lists an APK outside the repository" "no APK of the repository" --fdroid-index "$work/odd-path.tar.gz"
edit_asset "$asset" "$work/empty-list.tar.gz" 'echo >fdroid/apks.tsv'
site_refused "an index whose list names no APK" "lists no APK" --fdroid-index "$work/empty-list.tar.gz"
edit_asset "$asset" "$work/odd-sum.tar.gz" "sed -i '1s#\\t[0-9a-f]\\{64\\}\\t#\\tnot-a-sum\\t#' fdroid/apks.tsv"
site_refused "an index whose list has a sum that is none" "has no SHA-256 for" --fdroid-index "$work/odd-sum.tar.gz"
edit_asset "$asset" "$work/with-link.tar.gz" 'ln -s /dev/null fdroid/repo/evil.png'
site_refused "an index that holds a link" "is no file" --fdroid-index "$work/with-link.tar.gz"
edit_asset "$asset" "$work/link-list.tar.gz" 'rm fdroid/apks.tsv; ln -s /dev/null fdroid/apks.tsv'
site_refused "an index whose list is a link" "is no file" --fdroid-index "$work/link-list.tar.gz"
edit_asset "$asset" "$work/no-list.tar.gz" 'rm fdroid/apks.tsv'
site_refused "an index without its list" "has no fdroid/apks.tsv" --fdroid-index "$work/no-list.tar.gz"
edit_asset "$asset" "$work/no-jar.tar.gz" 'rm fdroid/repo/index-v1.jar'
site_refused "an index without index-v1.jar" "has no index-v1.jar" --fdroid-index "$work/no-jar.tar.gz"
# Each of the two jars is held to the certificate: a repository whose
# entry.jar or whose index-v1.jar another key signed is refused, whatever
# the other jar says.
for jar in entry index-v1; do
	repo_copy "$work/foreign-jar"
	sign_jar "$work/foreign-jar" "$jar" fdroid2
	site_refused "a repository whose $jar.jar another key signed" "$jar.jar is not signed by" --fdroid "$work/foreign-jar"
done
# A jar signed by ANOTHER key whose block is renamed to lower case, and the
# genuine jar's block left in beside it with no signature file: jarsigner
# verifies it (the other key's signature), and the one block that a reader of
# capitals finds is the genuine one. The signer is the one keytool reads from
# what Java verified.
for jar in entry index-v1; do
	repo_copy "$work/forged"
	forge_jar "$work/forged" "$jar"
	site_refused "a $jar.jar signed by another key with the genuine block left in beside it, in lower case" "$jar.jar is not signed by" \
		--fdroid "$work/forged"
done
# And the files of a signature, which are one manifest, one signature file and
# its block, in capitals, and no other: a block more, in lower case too, and a
# second signature each refuse, though the signer is the right one in the first two.
printf 'not a block' >"$work/block.bin"
for jar in entry index-v1; do
	repo_copy "$work/forged"
	add_member "$work/forged" "$jar" META-INF/EXTRA.RSA "$work/block.bin"
	site_refused "a $jar.jar with a second block" "$jar.jar does not hold the $jar.json beside it" --fdroid "$work/forged"
	repo_copy "$work/forged"
	add_member "$work/forged" "$jar" META-INF/fdroid.rsa "$work/block.bin"
	site_refused "a $jar.jar with a block of its name in lower case" "$jar.jar does not hold the $jar.json beside it" --fdroid "$work/forged"
	repo_copy "$work/forged"
	add_member "$work/forged" "$jar" meta-inf/notes.txt "$work/block.bin"
	site_refused "a $jar.jar with a member under meta-inf" "$jar.jar does not hold the $jar.json beside it" --fdroid "$work/forged"
	repo_copy "$work/forged"
	alg=()
	[ "$jar" != index-v1 ] || alg=(-digestalg SHA1 -sigalg SHA1withRSA)
	jarsigner -keystore "$keys/fdroid2.p12" -storetype PKCS12 -storepass:env FDROID_KS_PASS "${alg[@]}" -sigfile X \
		"$work/forged/$jar.jar" fdroid >/dev/null
	site_refused "a $jar.jar signed by the right key and by another" "$jar.jar is not signed by" --fdroid "$work/forged"
done
# entry.jar is held to the JDK's own rules, which do not take SHA1 digests: one
# signed so by the right key does not verify. (index-v1.jar is signed so, by
# design, and has the one rule that disables it lifted.)
repo_copy "$work/sha1-entry"
rm -f "${work:?}/sha1-entry/entry.jar"
python3 -I - "$work/sha1-entry/entry.jar" "$work/sha1-entry/entry.json" <<'PY'
import sys
import zipfile

with zipfile.ZipFile(sys.argv[1], "w") as z:
    z.write(sys.argv[2], "entry.json")
PY
jarsigner -keystore "$keys/fdroid.p12" -storetype PKCS12 -storepass:env FDROID_KS_PASS -digestalg SHA1 -sigalg SHA1withRSA \
	"$work/sha1-entry/entry.jar" fdroid >/dev/null
site_refused "an entry.jar signed with SHA1 digests" "entry.jar does not verify" --fdroid "$work/sha1-entry"
# One plain archive. A jar that holds a second archive in the comment of its
# end-of-archive record, which Java does not read and Python's zipfile does:
# Java verifies the genuine jar and keytool names its signer, the second archive
# is the forged file beside the jar, and a check that reads the jar with Python
# alone takes the forgery for what was signed. The forged repository here is whole:
# an index-v2.json changed and an entry.json that names it.
repo_copy "$work/poly"
sed -i '0,/"address"/s//"addresz"/' "$work/poly/index-v2.json"
python3 -I - "$work/poly" <<'PY'
import hashlib
import json
import sys

repo = sys.argv[1]
with open(repo + "/entry.json") as f:
    entry = json.load(f)
with open(repo + "/index-v2.json", "rb") as f:
    entry["index"]["sha256"] = hashlib.sha256(f.read()).hexdigest()
with open(repo + "/entry.json.forged", "w") as f:
    f.write(json.dumps(entry))
PY
polyglot_jar "$signed/fdroid/repo/entry.jar" "$work/poly/entry.json.forged" entry.json "$work/poly/entry.jar"
mv "$work/poly/entry.json.forged" "$work/poly/entry.json"
printf '{"repo": {}, "apps": [], "packages": {"forged": []}}\n' >"$work/poly/index-v1.json"
polyglot_jar "$signed/fdroid/repo/index-v1.jar" "$work/poly/index-v1.json" index-v1.json "$work/poly/index-v1.jar"
for jar in entry index-v1; do
	jar_verified "$work/poly/$jar.jar" || fail "jarsigner does not verify the $jar.jar of two archives: the test says nothing"
	[ "$(jar_signer "$work/poly/$jar.jar")" = "$fdroid_sum" ] || fail "keytool does not name the repository's certificate for the $jar.jar of two archives: the test says nothing"
	cmp -s <(python3 -I -c 'import sys, zipfile; sys.stdout.buffer.write(zipfile.ZipFile(sys.argv[1]).read(sys.argv[2]))' "$work/poly/$jar.jar" "$jar.json") \
		"$work/poly/$jar.json" || fail "Python does not read the forged $jar.json from the $jar.jar of two archives: the test says nothing"
	! cmp -s "$signed/fdroid/repo/$jar.json" "$work/poly/$jar.json" || fail "the forged $jar.json is the genuine one: the test says nothing"
done
site_refused "an entry.jar of two archives, the second in the first's comment" "entry.jar does not hold the entry.json beside it" --fdroid "$work/poly"
repo_copy "$work/poly-v1"
cp "$work/poly/index-v1.json" "$work/poly/index-v1.jar" "$work/poly-v1/"
site_refused "an index-v1.jar of two archives, the second in the first's comment" "index-v1.jar does not hold the index-v1.json beside it" \
	--fdroid "$work/poly-v1"
edit_asset "$asset" "$work/poly.tar.gz" "cp '$work/poly/entry.jar' '$work/poly/entry.json' '$work/poly/index-v2.json' fdroid/repo/"
site_refused "an index tarball whose entry.jar is of two archives" "entry.jar does not hold the entry.json beside it" --fdroid-index "$work/poly.tar.gz"
# A jar with bytes before its first entry, and one with a comment after its
# end-of-archive record, are each refused, though each is the signed jar, and
# Java verifies each.
for jar in entry index-v1; do
	repo_copy "$work/shape"
	python3 -I - "$work/shape/$jar.jar" <<'PY'
import sys

with open(sys.argv[1], "rb") as f:
    jar = f.read()
with open(sys.argv[1], "wb") as f:
    f.write(b"#!/bin/sh\nexit 0\n" + jar)
PY
	jar_verified "$work/shape/$jar.jar" || fail "jarsigner does not verify the $jar.jar with bytes before it: the test says nothing"
	site_refused "a $jar.jar with bytes before its first entry" "$jar.jar does not hold the $jar.json beside it" --fdroid "$work/shape"
	repo_copy "$work/shape"
	python3 -I - "$work/shape/$jar.jar" <<'PY'
import struct
import sys

with open(sys.argv[1], "rb") as f:
    jar = f.read()
with open(sys.argv[1], "wb") as f:
    f.write(jar[:-2] + struct.pack("<H", 4) + b"note")
PY
	jar_verified "$work/shape/$jar.jar" || fail "jarsigner does not verify the $jar.jar with a comment: the test says nothing"
	site_refused "a $jar.jar with a comment after its end-of-archive record" "$jar.jar does not hold the $jar.json beside it" --fdroid "$work/shape"
done
# No certificate to check the jars against: a site that serves the repository
# fails, whichever way it has it, and does not leave the check out.
site_refused "a repository served without the certificate" "does not exist: a site that serves the F-Droid repository needs the certificate" \
	--fdroid "$signed/fdroid/repo" --fdroid-cert "$work/no-cert.pem"
site_refused "an index served without the certificate" "does not exist: a site that serves the F-Droid repository needs the certificate" \
	--fdroid-index "$asset" --fdroid-cert "$work/no-cert.pem"
# What the jars hold. A jar that carries the right certificate and whose
# entry.json was replaced inside, the file beside it replaced the same way, is
# one only jarsigner refuses: its digest does not fit.
repo_copy "$work/tampered"
python3 -I - "$work/tampered" <<'PY'
import json
import sys
import zipfile

repo = sys.argv[1]
raw = json.dumps(dict(json.load(open(repo + "/entry.json")), timestamp=1)).encode()
with zipfile.ZipFile(repo + "/entry.jar") as src, zipfile.ZipFile(repo + "/new.jar", "w") as dst:
    for item in src.infolist():
        dst.writestr(item, raw if item.filename == "entry.json" else src.read(item.filename))
open(repo + "/entry.json", "wb").write(raw)
PY
mv "$work/tampered/new.jar" "$work/tampered/entry.jar"
site_refused "an entry.jar whose entry.json was replaced inside" "entry.jar does not verify" --fdroid "$work/tampered"
# The file beside a jar is the one inside it, byte for byte, and nothing else is in it.
repo_copy "$work/beside"
echo ' ' >>"$work/beside/entry.json"
site_refused "an entry.json that is not the one in entry.jar" "entry.jar does not hold the entry.json beside it" --fdroid "$work/beside"
repo_copy "$work/beside"
echo ' ' >>"$work/beside/index-v1.json"
site_refused "an index-v1.json that is not the one in index-v1.jar" "index-v1.jar does not hold the index-v1.json beside it" --fdroid "$work/beside"
repo_copy "$work/beside"
python3 -I - "$work/beside" <<'PY'
import sys
import zipfile

repo = sys.argv[1]
with zipfile.ZipFile(repo + "/entry.jar") as src, zipfile.ZipFile(repo + "/new.jar", "w") as dst:
    for item in src.infolist():
        dst.writestr(item, src.read(item.filename))
    dst.writestr("extra.txt", b"unsigned")
PY
mv "$work/beside/new.jar" "$work/beside/entry.jar"
site_refused "an entry.jar with a file that is not signed" "entry.jar does not hold the entry.json beside it" --fdroid "$work/beside"
# index-v2.json is what entry.json names, by its sum and by its size. One
# letter changed after the signing leaves the size as it is; entry.json made
# again with another size, and signed again, leaves the sum.
repo_copy "$work/index-v2"
sed -i '0,/"address"/s//"addresz"/' "$work/index-v2/index-v2.json"
site_refused "an index-v2.json changed after the signing, of the size it had" "is not the file the signed entry.json names" --fdroid "$work/index-v2"
repo_copy "$work/index-v2"
python3 -I - "$work/index-v2" <<'PY'
import json
import sys

repo = sys.argv[1]
entry = json.load(open(repo + "/entry.json"))
entry["index"]["size"] += 1
open(repo + "/entry.json", "w").write(json.dumps(entry))
PY
sign_jar "$work/index-v2" entry fdroid
site_refused "an entry.json that names another size for index-v2.json" "is not the file the signed entry.json names" --fdroid "$work/index-v2"
# The APKs of the directory are the ones the signed index lists, with its sums.
repo_copy "$work/dir-apks"
cp "$(app_apk v0.18.0-alpha.2)" "$work/dir-apks/ch.metaworx.massimo_$code.apk"
site_refused "an APK of the directory that is not the one the index names" "is not the APK the signed index names" --fdroid "$work/dir-apks"
repo_copy "$work/dir-apks"
cp "$(app_apk v0.18.0-alpha.2)" "$work/dir-apks/ch.metaworx.massimo_1.apk"
site_refused "an APK in the directory that the index does not list" "which the signed index does not list" --fdroid "$work/dir-apks"
repo_copy "$work/dir-apks"
rm "$work/dir-apks/ch.metaworx.massimo_$code.apk"
site_refused "an APK the index lists that the directory lacks" "which the F-Droid repository does not hold" --fdroid "$work/dir-apks"
# The directory holds what the tarball may hold, the same files by the same
# names, and its APKs at the top: a page, a directory of status files, an APK
# in a subdirectory, each is refused, though nothing in the index names it.
repo_copy "$work/layout"
echo x >"$work/layout/index.html"
site_refused "a repository directory with a page of its own" "holds index.html, which sign.sh does not write into a repository" --fdroid "$work/layout"
repo_copy "$work/layout"
mkdir "$work/layout/status"
echo x >"$work/layout/status/running.json"
site_refused "a repository directory with status files" "does not write into a repository" --fdroid "$work/layout"
repo_copy "$work/layout"
mkdir "$work/layout/sub"
cp "$(app_apk v0.18.0-alpha.2)" "$work/layout/sub/ch.metaworx.massimo_1.apk"
site_refused "a repository directory with an APK in a subdirectory" "does not write into a repository" --fdroid "$work/layout"
repo_copy "$work/layout"
echo x >"$work/layout/icons/notes.html"
site_refused "a repository directory with a web page among the icons" "does not write into a repository" --fdroid "$work/layout"
# The images are the signed index's: an image the index names has the bytes and
# the size it gives, and an image it does not name is refused, whatever its
# name, apart from the two kinds that fdroid update makes beside the named ones.
repo_copy "$work/images"
printf 'other bytes' >"$work/images/icons/icon.png"
site_refused "an image with other bytes under the name the index gives it" "is not the image the signed index names" --fdroid "$work/images"
repo_copy "$work/images"
cp "$root/internal/server/ui/brand/tile-512.png" "$work/images/icons/other.png"
site_refused "an image the index does not name" "is an image that the signed index does not name" --fdroid "$work/images"
repo_copy "$work/images"
mkdir -p "$work/images/ch.metaworx.massimo/en-US"
cp "$root/internal/server/ui/brand/tile-512.png" "$work/images/ch.metaworx.massimo/en-US/featureGraphic.png"
site_refused "an image of the package's directory that is no copy of one the index names" "is an image that the signed index does not name" \
	--fdroid "$work/images"
repo_copy "$work/images"
mkdir -p "$work/images/icons-160"
cp "$root/internal/server/ui/brand/tile-512.png" "$work/images/icons-160/ch.metaworx.massimo.1.png"
site_refused "an icon of a versionCode that no version of the index has" "is an image that the signed index does not name" --fdroid "$work/images"
# The launcher icon of a version the index lists has no sum to hold it to, but it
# is a PNG of at most 2 MiB: another kind of file under that name, or one larger,
# is refused, and a PNG of 2 MiB is not.
repo_copy "$work/images"
mkdir -p "$work/images/icons-160"
cp "$root/internal/server/ui/brand/tile-512.png" "$work/images/icons-160/ch.metaworx.massimo.$code.png"
build_site "$work/site-icon" --fdroid "$work/images" >"$work/site-icon.out" 2>&1 || {
	cat "$work/site-icon.out" >&2
	fail "a PNG as the launcher icon of a version the index lists was refused"
}
{ printf '\x89PNG\r\n\x1a\n'; head -c $((2 * 1024 * 1024 - 8)) /dev/zero; } >"$work/images/icons-160/ch.metaworx.massimo.$code.png"
[ "$(stat -c %s "$work/images/icons-160/ch.metaworx.massimo.$code.png")" = 2097152 ] || fail "the icon of 2 MiB is not 2 MiB: the test says nothing"
build_site "$work/site-icon-big" --fdroid "$work/images" >"$work/site-icon.out" 2>&1 || {
	cat "$work/site-icon.out" >&2
	fail "a PNG of 2 MiB as the launcher icon of a version the index lists was refused"
}
printf 'other bytes' >"$work/images/icons-160/ch.metaworx.massimo.$code.png"
site_refused "a launcher icon of a listed version that is no PNG" "is not a PNG of at most 2 MiB" --fdroid "$work/images"
{ printf '\x89PNG\r\n\x1a\n'; head -c $((2 * 1024 * 1024 - 7)) /dev/zero; } >"$work/images/icons-160/ch.metaworx.massimo.$code.png"
site_refused "a launcher icon of a listed version that is a PNG above 2 MiB" "is not a PNG of at most 2 MiB" --fdroid "$work/images"
edit_asset "$asset" "$work/image-bytes.tar.gz" "printf 'other bytes' >fdroid/repo/icons/icon.png"
site_refused "an index tarball whose icon has other bytes" "is not the image the signed index names" --fdroid-index "$work/image-bytes.tar.gz"
edit_asset "$asset" "$work/image-extra.tar.gz" "cp '$root/internal/server/ui/brand/tile-512.png' fdroid/repo/icons/other.png"
site_refused "an index tarball with an image the index does not name" "is an image that the signed index does not name" --fdroid-index "$work/image-extra.tar.gz"
# What the tarball may hold: what sign.sh writes into one, and no more.
edit_asset "$asset" "$work/extra-file.tar.gz" 'echo x >fdroid/repo/notes.txt'
site_refused "an index with a file of the repository that sign.sh does not write" "does not write into an index" --fdroid-index "$work/extra-file.tar.gz"
edit_asset "$asset" "$work/extra-script.tar.gz" 'echo x >fdroid/evil.sh'
site_refused "an index with a file beside apks.tsv" "does not write into an index" --fdroid-index "$work/extra-script.tar.gz"
edit_asset "$asset" "$work/extra-icon.tar.gz" 'mkdir -p fdroid/repo/icons; echo x >fdroid/repo/icons/evil.html'
site_refused "an index with a web page among the icons" "does not write into an index" --fdroid-index "$work/extra-icon.tar.gz"
# The page at the repository's address is the site's own file, written after the checks: a repository that
# brings one is refused, whether it is a directory or an index, and nothing is written.
edit_asset "$asset" "$work/extra-page.tar.gz" 'echo x >fdroid/repo/index.html'
site_refused "an index with a page of its own at the repository's address" "holds fdroid/repo/index.html, which sign.sh does not write into an index" --fdroid-index "$work/extra-page.tar.gz"
# apks.tsv and the signed index name the same APKs, each once, with the same
# sums: one that lacks an APK, names one the index does not, names one twice,
# or gives one the sum of another file is refused. The last is an APK of
# another package, which a release's SHA256SUMS would not carry, with its own sum.
edit_asset "$asset" "$work/short-list.tar.gz" 'sed -i 1d fdroid/apks.tsv'
site_refused "an apks.tsv that lacks an APK of the index" "which apks.tsv does not" --fdroid-index "$work/short-list.tar.gz"
edit_asset "$asset" "$work/unlisted.tar.gz" "sed -i '1s#^[^\\t]*#ch.metaworx.massimo_1.apk#' fdroid/apks.tsv"
site_refused "an apks.tsv that names an APK the index does not list" "which the signed index does not list" --fdroid-index "$work/unlisted.tar.gz"
edit_asset "$asset" "$work/twice.tar.gz" 'head -n 1 fdroid/apks.tsv >>fdroid/apks.tsv'
site_refused "an apks.tsv that names an APK twice" "names .* twice" --fdroid-index "$work/twice.tar.gz"
foreign_apk=$(mkapk ch.example.other "$code" "$name" app)
foreign_sum=$(sha256sum "$foreign_apk" | cut -d' ' -f1)
cp -R "$site_stub" "$work/stub-foreign"
cp "$foreign_apk" "$work/stub-foreign/releases/v0.18.0-alpha.3/massimo-android.apk"
edit_asset "$asset" "$work/foreign-sum.tar.gz" "sed -i 's#^\\(ch.metaworx.massimo_$code.apk\\t\\)[0-9a-f]\\{64\\}#\\1$foreign_sum#' fdroid/apks.tsv"
STUB_DIR=$work/stub-foreign site_refused "an apks.tsv row for another package's APK, with its own sum" "apks.tsv gives" \
	--fdroid-index "$work/foreign-sum.tar.gz"
# The address of an APK in apks.tsv is the one GitHub gives a release's app, in
# this repository, a numbered tag, and nothing else: another host, a file:// URL,
# another repository's release, a tag that is no version, a query, plain http.
# The curl of this test refuses each of them too, with a message of its own, so
# that a refusal by the build is told from one by the stand-in.
url_refused() { # <what> <the address of the first APK>
	edit_asset "$asset" "$work/odd-url.tar.gz" "sed -i '1s#[^\\t]*\$#$2#' fdroid/apks.tsv"
	site_refused "$1" "not the massimo-android.apk of a numbered release of metaworx/massimo" --fdroid-index "$work/odd-url.tar.gz"
}
url_refused "an apks.tsv that points off GitHub" "https://example.invalid/metaworx/massimo/releases/download/v0.18.0-alpha.3/massimo-android.apk"
url_refused "an apks.tsv that points at a file:// URL" "file:///etc/hostname"
url_refused "an apks.tsv that points at another repository's release" "https://github.com/other/massimo/releases/download/v0.18.0-alpha.3/massimo-android.apk"
url_refused "an apks.tsv that points at a release that is no numbered version" "https://github.com/metaworx/massimo/releases/download/release/devel/massimo-android.apk"
url_refused "an apks.tsv that points at an address with a query" "https://github.com/metaworx/massimo/releases/download/v0.18.0-alpha.3/massimo-android.apk?x=1"
url_refused "an apks.tsv that points at plain http" "http://github.com/metaworx/massimo/releases/download/v0.18.0-alpha.3/massimo-android.apk"
# A last line without its newline is a line: the repository is made.
edit_asset "$asset" "$work/no-newline.tar.gz" 'truncate -s -1 fdroid/apks.tsv'
[ "$(tar -xzOf "$work/no-newline.tar.gz" fdroid/apks.tsv | tail -c 1 | wc -l)" = 0 ] || fail "the test's apks.tsv still ends with a newline"
build_site "$work/site-f" --fdroid-index "$work/no-newline.tar.gz" >"$work/site-f.out" 2>&1 || {
	cat "$work/site-f.out" >&2
	fail "an apks.tsv whose last line has no newline was refused"
}
repo_is "$signed/fdroid/repo" "$work/site-f" "the repository built from an apks.tsv without its last newline is not the signed one"
# A repository made as the project's will be, which a good one is not to be
# refused for: the APK has a launcher icon, which fdroid update takes out in
# every density into icons/ and icons-<density>/, where no sum of the index names
# them; and the app's metadata has images, whose copies fdroid update names by
# their hash (which sign.sh does not pass on: the "=" of the name is not among
# its characters) and by their plain name, which it does. It goes the whole
# way, publish.sh and sign.sh, and the site is built from the directory and
# from the tarball.
iconic=$(new_stub iconic)
add_release "$iconic" v0.18.0-alpha.3 "$(mkapk ch.metaworx.massimo "$code" "$name" app 0 icon)"
meta_images=$work/meta-images
cp -R "$root/app/android/fastlane/metadata/android" "$meta_images"
mkdir -p "$meta_images/en-US/images/phoneScreenshots"
cp "$root/internal/server/ui/brand/tile-192.png" "$meta_images/en-US/images/icon.png"
cp "$root/internal/server/ui/brand/tile-512.png" "$meta_images/en-US/images/featureGraphic.png"
cp "$root/internal/server/ui/brand/tile-512.png" "$meta_images/en-US/images/phoneScreenshots/1.png"
STUB_DIR=$iconic publish "$work/pub-images" --metadata "$meta_images" >/dev/null
STUB_DIR=$iconic sign "$work/pub-images" "$work/signed-images" --index-asset "$work/images-index.tar.gz" >/dev/null
for f in "icons/ch.metaworx.massimo.$code.png" "icons-160/ch.metaworx.massimo.$code.png" ch.metaworx.massimo/en-US/icon.png \
	ch.metaworx.massimo/en-US/featureGraphic.png ch.metaworx.massimo/en-US/phoneScreenshots/1.png icons/icon.png; do
	[ -s "$work/signed-images/fdroid/repo/$f" ] || fail "the repository with images has no $f: the test says nothing"
done
STUB_DIR=$iconic build_site "$work/site-images" --fdroid "$work/signed-images/fdroid/repo" >"$work/site-images.out" 2>&1 || {
	cat "$work/site-images.out" >&2
	fail "a repository with launcher icons and the metadata's images was refused"
}
repo_is "$work/signed-images/fdroid/repo" "$work/site-images" "the site's repository with images is not the signed one"
STUB_DIR=$iconic build_site "$work/site-images-b" --fdroid-index "$work/images-index.tar.gz" >"$work/site-images-b.out" 2>&1 || {
	cat "$work/site-images-b.out" >&2
	fail "an index with launcher icons and the metadata's images was refused"
}
repo_is "$work/signed-images/fdroid/repo" "$work/site-images-b" "the repository built from an index with images is not the signed one"
# ... and the images of it that the index names are held to its sums, as the main one's are.
repo_copy_of() { rm -rf "${2:?}"; mkdir "$2"; cp -R "$1/." "$2/"; }
repo_copy_of "$work/signed-images/fdroid/repo" "$work/images-bad"
printf 'other bytes' >"$work/images-bad/ch.metaworx.massimo/en-US/phoneScreenshots/1.png"
STUB_DIR=$iconic site_refused "a screenshot with other bytes under the name the index gives it" "is not the image the signed index names" \
	--fdroid "$work/images-bad"
# Where jarsigner is not on the PATH the jars cannot be verified, and the build says so.
mkdir "$work/nojdk"
for t in bash env basename cat cp cut dirname find grep gzip mkdir mktemp mv openssl python3 rm sed sha256sum sort tar wc; do
	ln -s "$(command -v "$t")" "$work/nojdk/$t"
done
refuses "a site built where jarsigner is not on the PATH" "jarsigner is not on the PATH" \
	env PATH="$work/nojdk" bash "$site_sh" --out "$work/site-refused" --no-apt --no-docs --fdroid-cert "$keys/fdroid.pem" \
	--fdroid-qr "$qr" --fdroid "$signed/fdroid/repo"
nothing "$work/site-refused"
ln -s "$(command -v jarsigner)" "$work/nojdk/jarsigner"
refuses "a site built where keytool is not on the PATH" "keytool is not on the PATH" \
	env PATH="$work/nojdk" bash "$site_sh" --out "$work/site-refused" --no-apt --no-docs --fdroid-cert "$keys/fdroid.pem" \
	--fdroid-qr "$qr" --fdroid "$signed/fdroid/repo"
nothing "$work/site-refused"
rm "$work/nojdk/jarsigner"
# Exactly one way to have, or not have, each repository.
rc=0
"$site_sh" --out "$work/site-usage" --no-apt --no-docs >/dev/null 2>&1 || rc=$?
[ "$rc" = 2 ] || fail "build.sh without --fdroid, --fdroid-index or --no-fdroid exits $rc, not 2"
rc=0
"$site_sh" --out "$work/site-usage" --no-apt --no-docs --no-fdroid --fdroid "$signed/fdroid/repo" >/dev/null 2>&1 || rc=$?
[ "$rc" = 2 ] || fail "build.sh with --no-fdroid and --fdroid exits $rc, not 2"
"$site_sh" --out "$work/site-none" --no-apt --no-docs --no-fdroid >/dev/null || fail "build.sh --no-fdroid failed"
[ ! -e "$work/site-none/fdroid" ] || fail "build.sh --no-fdroid made an fdroid directory (and so no fdroid/repo/, and no page in it)"
for t in fdroid.html fdroid-repo.html; do
	[ ! -e "$work/site-none/$t" ] || fail "build.sh --no-fdroid put the template $t at the root"
done
# The same for the site's build: the JDK's tools speak German here, and what it
# reads of their output is English by its own asking.
JAVA_TOOL_OPTIONS='-Duser.language=de -Duser.country=DE' build_site "$work/site-de" --fdroid "$signed/fdroid/repo" >"$work/site-de.out" 2>&1 || {
	cat "$work/site-de.out" >&2
	fail "the site's build failed where the JDK's tools speak German"
}
repo_is "$signed/fdroid/repo" "$work/site-de" "the repository built where the JDK's tools speak German is not the signed one"
echo "fdroid test: what the site's build refuses: ok"

# 13. The add-on, Massimo Server (ch.metaworx.massimo.server): a second package,
# from the releases that carry it beside the app. The releases of the sections
# above carry none, so what they held is what a repository without an add-on
# holds. Here v0.18.0 and v0.19.0-alpha.1 carry the add-on and v0.17.0 and
# v0.18.1 do not: D176-E is run on each package's own releases, so that the
# app's suggested version is v0.18.1's and the add-on's is v0.18.0's, the newest
# stable release that carries it.
addon_pkg=ch.metaworx.massimo.server
addon_apk() { # <tag> [<signer> [icon]]: the add-on's APK, with the release's versionCode
	mkapk "$addon_pkg" "$(code_of "$1")" "${1#v}" "${2:-app}" 0 "${3:-}"
}
add_addon() { # <stub> <tag> <apk> [<the sum SHA256SUMS names>]: the add-on beside the release's app
	local d=$1/releases/${2//\//_}
	cp "$3" "$d/massimo-server-android.apk"
	printf '%s  massimo-server-android.apk\n' "${4:-$(sha256sum "$3" | cut -d' ' -f1)}" >>"$d/SHA256SUMS"
	resign "$d"
}
two=$(new_stub two)
for t in v0.17.0 v0.18.0-alpha.1 v0.18.0 v0.18.1 v0.19.0-alpha.1; do
	add_release "$two" "$t" "$(app_apk "$t")"
done
for t in v0.18.0-alpha.1 v0.18.0 v0.19.0-alpha.1; do
	add_addon "$two" "$t" "$(addon_apk "$t" app icon)"
done
# A release with the add-on and no app is passed over: the add-on goes with its app.
add_release "$two" v0.20.0-alpha.1
add_addon "$two" v0.20.0-alpha.1 "$(addon_apk v0.20.0-alpha.1)"

c170=$(code_of v0.17.0)
c180=$(code_of v0.18.0)
c181=$(code_of v0.18.1)
c19=$(code_of v0.19.0-alpha.1)
pub_two=$work/pub-two
: >"$STUB_LOG"
STUB_DIR=$two publish "$pub_two" >"$work/publish-two.out"
cat "$work/publish-two.out"
grep -q "suggested version v0\.18\.1; the add-on's v0\.18\.0\$" "$work/publish-two.out" || fail "publish.sh does not say the two suggested versions"
want_two=$(printf '%s\n' "ch.metaworx.massimo_$c19.apk" "ch.metaworx.massimo_$c181.apk" "ch.metaworx.massimo_$c170.apk" \
	"${addon_pkg}_$c19.apk" "${addon_pkg}_$c180.apk" | sort)
[ "$(cut -f1 "$pub_two/apks.tsv" | sort)" = "$want_two" ] || fail "apks.tsv lists $(cut -f1 "$pub_two/apks.tsv" | tr '\n' ' ')not $want_two"
# The app of v0.18.0, which the app's rule leaves out, is not fetched, and the
# add-on of v0.18.0 is; a release with no app, and a release the rule leaves
# out of both, give nothing.
grep -q '^release download v0\.18\.0 .*--pattern massimo-server-android\.apk' "$STUB_LOG" || fail "publish.sh did not fetch the add-on of v0.18.0"
! grep -q '^release download v0\.18\.0 .*--pattern massimo-android\.apk' "$STUB_LOG" || fail "publish.sh fetched the app of v0.18.0, which the rule leaves out"
! grep -qE '^release download (v0\.20\.0-alpha\.1|v0\.18\.0-alpha\.1) ' "$STUB_LOG" || fail "publish.sh fetched of a release that gives nothing"
while IFS=$'\t' read -r path sum url; do
	[ "$(sha256sum "$pub_two/repo/$path" | cut -d' ' -f1)" = "$sum" ] || fail "apks.tsv: $path is not the file with the sum $sum"
	case "$path" in "$addon_pkg"_*) asset=massimo-server-android.apk ;; *) asset=massimo-android.apk ;; esac
	[ "${url##*/}" = "$asset" ] || fail "apks.tsv: $path comes from $url, not the release's $asset"
done <"$pub_two/apks.tsv"
python3 -I - "$pub_two/repo" "$c170" "$c180" "$c181" "$c19" "$root/app/android/server/fastlane/metadata/android" <<'PY' || fail "the index of two packages is not the one the releases give (above)"
import json
import os
import sys

repo, c170, c180, c181, c19, texts = sys.argv[1], *map(int, sys.argv[2:6]), sys.argv[6]
app, addon = "ch.metaworx.massimo", "ch.metaworx.massimo.server"
entry = json.load(open(repo + "/entry.json"))
assert entry["index"]["numPackages"] == 2, entry
v2 = json.load(open(repo + "/index-v2.json"))
assert sorted(v2["packages"]) == [app, addon], sorted(v2["packages"])


def versions(package):
    return {v["manifest"]["versionCode"]: v for v in v2["packages"][package]["versions"].values()}


assert sorted(versions(app)) == sorted([c170, c181, c19]), sorted(versions(app))
assert sorted(versions(addon)) == sorted([c180, c19]), sorted(versions(addon))
# Beta is what is above each package's own suggested version.
for package, suggested in ((app, c181), (addon, c180)):
    for code, v in versions(package).items():
        assert v.get("releaseChannels") == (["Beta"] if code > suggested else None), (package, code, v.get("releaseChannels"))
        assert v["manifest"]["signer"]["sha256"] == [os.environ["APP_SUM"]], v["manifest"]
meta = v2["packages"][addon]["metadata"]
assert meta["license"] == "AGPL-3.0-or-later", meta


def text(locale, name):
    return open("%s/%s/%s.txt" % (texts, locale, name), encoding="utf-8").read()


for locale in ("en-US", "de-DE"):
    assert meta["name"][locale] == text(locale, "title").strip() == "Massimo Server", (locale, meta["name"])
    assert meta["summary"][locale] == text(locale, "short_description").strip(), (locale, meta["summary"])
    assert meta["description"][locale] == text(locale, "full_description"), (locale, "description")
v1 = json.load(open(repo + "/index-v1.json"))
apps = {a["packageName"]: a for a in v1["apps"]}
assert sorted(apps) == [app, addon], v1["apps"]
assert apps[app]["suggestedVersionCode"] == str(c181) and apps[app]["suggestedVersionName"] == "0.18.1", apps[app]
assert apps[addon]["suggestedVersionCode"] == str(c180) and apps[addon]["suggestedVersionName"] == "0.18.0", apps[addon]
assert sorted(p["versionCode"] for p in v1["packages"][addon]) == sorted([c180, c19])
PY
echo "fdroid test: the repository of the app and the add-on: ok"

# What publish.sh refuses of an add-on, each for its own reason, and nothing
# left behind.
addon_bad() { # <stub name> <add-on apk> [<sum>]: a release v0.18.0 with the app and this as its add-on
	local stub
	stub=$(new_stub "$1")
	add_release "$stub" v0.18.0 "$(app_apk v0.18.0)"
	add_addon "$stub" v0.18.0 "$2" "${3:-}"
	echo "$stub"
}
bad=$(addon_bad asigner "$(addon_apk v0.18.0 other)")
STUB_DIR=$bad refuses "an add-on of another signer" "is signed by the certificate" publish "$work/a1"
nothing "$work/a1"
bad=$(addon_bad apackage "$(app_apk v0.18.0)")
STUB_DIR=$bad refuses "the app's APK as the add-on" "is the package ch.metaworx.massimo, not $addon_pkg" publish "$work/a2"
nothing "$work/a2"
bad=$(addon_bad asum "$(addon_apk v0.18.0)" "$(printf 'another file' | sha256sum | cut -d' ' -f1)")
STUB_DIR=$bad refuses "an add-on that SHA256SUMS does not name by its sum" "SHA256SUMS names" publish "$work/a3"
nothing "$work/a3"
bad=$(addon_bad anever "$(addon_apk v0.18.0)")
sed -i '/massimo-server-android\.apk$/d' "$bad/releases/v0.18.0/SHA256SUMS"
resign "$bad/releases/v0.18.0"
STUB_DIR=$bad refuses "a SHA256SUMS that does not name the add-on" "exactly once" publish "$work/a4"
nothing "$work/a4"
bad=$(addon_bad acode "$(mkapk "$addon_pkg" "$((c180 + 1))" 0.18.0 app)")
STUB_DIR=$bad refuses "an add-on of another versionCode than its app's" "the add-on has the versionCode" publish "$work/a5"
nothing "$work/a5"
bad=$(new_stub abare)
add_release "$bad" v0.18.0
add_addon "$bad" v0.18.0 "$(addon_apk v0.18.0)"
STUB_DIR=$bad refuses "an add-on with no app in any release" "carries massimo-android.apk" publish "$work/a6"
nothing "$work/a6"
# The add-on counts towards the size limit, the two together.
bad=$(new_stub abig)
add_release "$bad" v0.18.0 "$(app_apk v0.18.0 700)"
add_addon "$bad" v0.18.0 "$(mkapk "$addon_pkg" "$c180" 0.18.0 app 700)"
STUB_DIR=$bad publish "$work/a7" --max-size-mb 2 >/dev/null || fail "publish.sh refused an app and an add-on of 1.4 MiB under a limit of 2 MiB"
STUB_DIR=$bad refuses "an app and an add-on above the size limit" "above the limit of 1 MiB" publish "$work/a8" --max-size-mb 1
nothing "$work/a8"
# Its texts are held to F-Droid's limits, and missing texts are said.
long_addon=$work/long-addon-texts
cp -R "$root/app/android/server/fastlane/metadata/android" "$long_addon"
head -c 90 /dev/zero | tr '\0' 'x' >"$long_addon/de-DE/short_description.txt"
STUB_DIR=$two refuses "an add-on text beyond F-Droid's limit" "limit is 80" publish "$work/a9" --addon-metadata "$long_addon"
STUB_DIR=$two refuses "an add-on without texts" "the texts of $addon_pkg" publish "$work/a10" --addon-metadata "$work/no-texts"
# A repository with no add-on release reads none: the add-on's texts are no matter to it.
publish "$work/a11" --addon-metadata "$work/no-texts" >/dev/null || fail "publish.sh asked for add-on texts where no release carries the add-on"
echo "fdroid test: what publish.sh refuses of an add-on: ok"

# Signing: the job with the key lists the releases of both packages itself.
signed_two=$work/signed-two
asset_two=$work/two-index.tar.gz
STUB_DIR=$two sign "$pub_two" "$signed_two" --index-asset "$asset_two" >"$work/sign-two.out"
for f in "ch.metaworx.massimo_$c181.apk" "${addon_pkg}_$c180.apk" "${addon_pkg}_$c19.apk" "icons/${addon_pkg}.$c19.png" \
	"icons-160/${addon_pkg}.$c19.png" entry.jar index-v1.jar; do
	[ -s "$signed_two/fdroid/repo/$f" ] || fail "the signed repository of two packages has no $f"
done
[ "$(tar -tzf "$asset_two" | grep -c '\.apk$' || true)" = 0 ] || fail "the index asset of two packages holds APKs"
two_sign_refused() { # <what> <message> <in> [<sign.sh options>]
	STUB_DIR=$two sign_refused "$@"
}
two_copy() { copy_from "$pub_two"; }
two_copy
sed -i "/^${addon_pkg}_$c180\\.apk/d" "$work/in/apks.tsv"
rm "$work/in/repo/${addon_pkg}_$c180.apk"
two_sign_refused "a list that leaves an add-on release out" "and the rule keeps" "$work/in"
two_copy
sed -i "/^${addon_pkg}/d" "$work/in/apks.tsv"
rm "$work"/in/repo/"$addon_pkg"_*.apk
two_sign_refused "a list that leaves the add-on out" "and the rule keeps" "$work/in"
two_copy
sed -i "/^ch\\.metaworx\\.massimo_$c181/s#massimo-android\\.apk\$#massimo-server-android.apk#" "$work/in/apks.tsv"
two_sign_refused "an app whose URL is the add-on's asset" "is not the asset of the release" "$work/in"
two_copy
sed -i "/^${addon_pkg}_$c180/s#massimo-server-android\\.apk\$#massimo-android.apk#" "$work/in/apks.tsv"
two_sign_refused "an add-on whose URL is the app's asset" "is not the asset of the release" "$work/in"
two_copy
sed -i "1s#^[^\\t]*#ch.metaworx.massimo.other_1.apk#" "$work/in/apks.tsv"
two_sign_refused "a list that names another package" "no APK of the repository" "$work/in"
two_copy
mv "$work/in/repo/${addon_pkg}_$c19.apk" "$work/in/repo/${addon_pkg}_$((c19 + 5)).apk"
sed -i "s/^${addon_pkg}_$c19\\.apk/${addon_pkg}_$((c19 + 5)).apk/" "$work/in/apks.tsv"
two_sign_refused "an add-on under the name of another versionCode" "is not the name of its versionCode" "$work/in"
two_copy
ADDON_PKG=$addon_pkg C19=$c19 PATCH='a = [x for x in v1["apps"] if x["packageName"] == os.environ["ADDON_PKG"]][0]; a["suggestedVersionCode"] = os.environ["C19"]; a["suggestedVersionName"] = "0.19.0-alpha.1"' patch_index "$work/in"
two_sign_refused "an index-v1 that suggests the add-on's alpha" "index-v1.json suggests the versionCode .* of $addon_pkg" "$work/in"
two_copy
ADDON_PKG=$addon_pkg PATCH='for v in v2["packages"][os.environ["ADDON_PKG"]]["versions"].values(): v["manifest"]["signer"]["sha256"] = ["0" * 64]' patch_index "$work/in"
two_sign_refused "an index-v2 that names another signer for the add-on" "not signed by the one certificate" "$work/in"
two_copy
ADDON_PKG=$addon_pkg PATCH='del v2["packages"][os.environ["ADDON_PKG"]]' patch_index "$work/in"
two_sign_refused "an index-v2 without the add-on" "not ch.metaworx.massimo and $addon_pkg" "$work/in"
two_copy
ADDON_PKG=$addon_pkg PATCH='v1["apps"] = [a for a in v1["apps"] if a["packageName"] != os.environ["ADDON_PKG"]]' patch_index "$work/in"
two_sign_refused "an index-v1 without the add-on's app" "has apps other than" "$work/in"
two_copy
ADDON_PKG=$addon_pkg PATCH='del v1["packages"][os.environ["ADDON_PKG"]]' patch_index "$work/in"
two_sign_refused "an index-v1 without the add-on's packages" "holds packages other than" "$work/in"
# An add-on that the release's SHA256SUMS name, of another signer, or with
# another versionCode than its app's: sign.sh looks at the APK itself.
odd=$work/stub-odd
rm -rf "$odd"
cp -R "$two" "$odd"
foreign=$(addon_apk v0.18.0 other)
sed -i '/massimo-server-android\.apk$/d' "$odd/releases/v0.18.0/SHA256SUMS"
add_addon "$odd" v0.18.0 "$foreign"
two_copy
cp "$foreign" "$work/in/repo/${addon_pkg}_$c180.apk"
sed -i "/^${addon_pkg}_$c180/s#\\t[0-9a-f]\\{64\\}\\t#\\t$(sha256sum "$foreign" | cut -d' ' -f1)\\t#" "$work/in/apks.tsv"
STUB_DIR=$odd sign_refused "an add-on of another signer that SHA256SUMS name" "is signed by the certificate" "$work/in"
rm -rf "$odd"
cp -R "$two" "$odd"
# v0.19.0-alpha.1, whose app the repository holds too: the two of one release are compared.
later=$(mkapk "$addon_pkg" "$((c19 + 1))" 0.19.0-alpha.1 app)
sed -i '/massimo-server-android\.apk$/d' "$odd/releases/v0.19.0-alpha.1/SHA256SUMS"
add_addon "$odd" v0.19.0-alpha.1 "$later"
two_copy
rm "$work/in/repo/${addon_pkg}_$c19.apk"
cp "$later" "$work/in/repo/${addon_pkg}_$((c19 + 1)).apk"
sed -i "/^${addon_pkg}_$c19\\./{s#_$c19\\.apk#_$((c19 + 1)).apk#;s#\\t[0-9a-f]\\{64\\}\\t#\\t$(sha256sum "$later" | cut -d' ' -f1)\\t#}" "$work/in/apks.tsv"
STUB_DIR=$odd sign_refused "an add-on of another versionCode than its app's, which SHA256SUMS name" "a release's two have one" "$work/in"
echo "fdroid test: what sign.sh refuses of an add-on: ok"

# check-index.py alone: what it takes for the add-on.
versions_two=$work/versions-two.tsv
versions_of "$pub_two" >"$versions_two"
check_two() { # <in dir> [<check-index.py options>]
	local in=$1
	shift
	python3 -I "$here/check-index.py" --repo "$in/repo" --apks "$in/apks.tsv" --versions "$versions_two" \
		--suggested "$c181" --suggested-addon "$c180" --signer "$app_sum" --address https://massimo.metaworx.ch/fdroid/repo "$@"
}
check_two "$pub_two" || fail "check-index.py refuses the index of two packages publish.sh made"
refuses "a suggested version of the add-on where the list has none" "a suggested versionCode of $addon_pkg is given" \
	check_index "$pub" --suggested-addon "$code_stable"
refuses "no suggested version of the add-on where it has one" "has the release channels" check_two "$pub_two" --suggested-addon none
two_copy
sed -i "/^ch\\.metaworx\\.massimo_/d" "$work/in/apks.tsv"
refuses "a list of the add-on alone" "apks.tsv lists no APK of ch.metaworx.massimo\$" check_two "$work/in"
two_copy
sed -i "1s#^[^\\t]*#ch.example.other_1.apk#" "$work/in/apks.tsv"
refuses "a list with an APK of neither package" "is no APK of the repository's packages" check_two "$work/in"
two_copy
PATCH='v2["packages"]["ch.metaworx.massimo"]["versions"].update(v2["packages"][os.environ["ADDON_PKG"]]["versions"])' ADDON_PKG=$addon_pkg patch_index "$work/in"
refuses "an index-v2 that lists the add-on's APKs under the app too" "is not an APK of the list" check_two "$work/in"
refuses "a suggested version of the add-on that is no number" "--suggested-addon is no versionCode" check_two "$pub_two" --suggested-addon x
echo "fdroid test: what check-index.py takes of the add-on: ok"

# The site: the two packages, from the directory and from the index alone, and
# the add-on's part of the pages; and what it refuses of an index of two.
ADDON=1
site_two=$work/stub-site-two
rm -rf "$site_two"
cp -R "$two" "$site_two"
STUB_DIR=$site_two build_site "$work/site-two" --fdroid "$signed_two/fdroid/repo" >"$work/site-two.out" 2>&1 || {
	cat "$work/site-two.out" >&2
	fail "the site of a repository of two packages was refused"
}
repo_is "$signed_two/fdroid/repo" "$work/site-two" "the site's repository of two packages is not the signed one"
page_ok "$work/site-two"
STUB_DIR=$site_two build_site "$work/site-two-b" --fdroid-index "$asset_two" >"$work/site-two-b.out" 2>&1 || {
	cat "$work/site-two-b.out" >&2
	fail "the site from the index alone of two packages was refused"
}
repo_is "$signed_two/fdroid/repo" "$work/site-two-b" "the repository of two packages built from the index alone is not the signed one"
page_ok "$work/site-two-b"
two_repo() { rm -rf "${1:?}"; mkdir -p "$1"; cp -R "$signed_two/fdroid/repo/." "$1/"; }
two_patched() { # <python>: the signed repository of two, patched and signed again
	two_repo "$work/patched/repo"
	PATCH=$1 ADDON_PKG=$addon_pkg patch_index "$work/patched"
	sign_jar "$work/patched/repo" entry fdroid
	sign_jar "$work/patched/repo" index-v1 fdroid
}
two_site_refused() { # <what> <message> <build.sh options>
	STUB_DIR=$site_two site_refused "$@"
}
two_patched 'v1["apps"] = [a for a in v1["apps"] if a["packageName"] != os.environ["ADDON_PKG"]]'
two_site_refused "an index-v1 without the add-on's app, beside an index-v2 with it" "does not list the packages ch.metaworx.massimo and $addon_pkg" --fdroid "$work/patched/repo"
two_patched 'del v1["packages"][os.environ["ADDON_PKG"]]'
two_site_refused "an index-v1 without the add-on's packages, beside an index-v2 with them" "does not list the packages ch.metaworx.massimo and $addon_pkg" --fdroid "$work/patched/repo"
two_patched 'v1["packages"]["ch.example.evil"] = v1["packages"][os.environ["ADDON_PKG"]]'
two_site_refused "an index-v1 with a third package's versions, beside an index-v2 of two" "does not list the packages ch.metaworx.massimo and $addon_pkg" --fdroid "$work/patched/repo"
two_patched 'v1["apps"].append(dict(v1["apps"][0], packageName="ch.example.evil"))'
two_site_refused "an index-v1 with a third app, beside an index-v2 of two" "does not list the packages ch.metaworx.massimo and $addon_pkg" --fdroid "$work/patched/repo"
two_patched 'v2["packages"]["ch.example.evil"] = v2["packages"][os.environ["ADDON_PKG"]]'
two_site_refused "an index with a third package" "not ch.metaworx.massimo alone or with $addon_pkg" --fdroid "$work/patched/repo"
two_patched 'del v2["packages"]["ch.metaworx.massimo"]'
two_site_refused "an index of the add-on alone" "not ch.metaworx.massimo alone or with $addon_pkg" --fdroid "$work/patched/repo"
two_repo "$work/two-images"
cp "$root/internal/server/ui/brand/tile-512.png" "$work/two-images/icons-160/${addon_pkg}.$c181.png"
two_site_refused "an icon of the add-on with a versionCode only the app has" "is an image that the signed index does not name" --fdroid "$work/two-images"
two_repo "$work/two-images"
mkdir -p "$work/two-images/$addon_pkg/en-US"
cp "$root/internal/server/ui/brand/tile-512.png" "$work/two-images/$addon_pkg/en-US/featureGraphic.png"
two_site_refused "an image of the add-on's directory that is no copy of one the index names" "is an image that the signed index does not name" --fdroid "$work/two-images"
two_repo "$work/two-images"
rm "$work/two-images/${addon_pkg}_$c180.apk"
two_site_refused "an add-on the index lists that the directory lacks" "which the F-Droid repository does not hold" --fdroid "$work/two-images"
edit_asset "$asset_two" "$work/two-url.tar.gz" "sed -i '/^${addon_pkg}_$c180/s#massimo-server-android\\.apk\$#massimo-android.apk#' fdroid/apks.tsv"
two_site_refused "an apks.tsv that gives the add-on the app's asset" "not the massimo-server-android.apk of a numbered release of metaworx/massimo" --fdroid-index "$work/two-url.tar.gz"
ADDON=0
# The add-on's images are passed through sign.sh into its own directory and served, as the app's are.
addon_meta=$work/addon-meta-images
cp -R "$root/app/android/server/fastlane/metadata/android" "$addon_meta"
mkdir -p "$addon_meta/en-US/images"
cp "$root/internal/server/ui/brand/tile-512.png" "$addon_meta/en-US/images/featureGraphic.png"
STUB_DIR=$two publish "$work/pub-two-images" --addon-metadata "$addon_meta" >/dev/null
STUB_DIR=$two sign "$work/pub-two-images" "$work/signed-two-images" >/dev/null
[ -s "$work/signed-two-images/fdroid/repo/$addon_pkg/en-US/featureGraphic.png" ] || fail "sign.sh did not pass on the add-on's image"
STUB_DIR=$site_two build_site "$work/site-two-images" --fdroid "$work/signed-two-images/fdroid/repo" >"$work/site-two-images.out" 2>&1 || {
	cat "$work/site-two-images.out" >&2
	fail "the site of a repository with an image of the add-on was refused"
}
[ -s "$work/site-two-images/fdroid/repo/$addon_pkg/en-US/featureGraphic.png" ] || fail "the site does not serve the add-on's image"
echo "fdroid test: the site with the add-on: ok"
