#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
#
# The site's build (packaging/site/build.sh) with the ROLLING F-Droid
# repository beside the numbered one, from throwaway keys (`make
# fdroid-rolling-site-test`; AP MobileApp v2.0, Block 24, the site): both
# repositories made and signed here with publish.sh and sign.sh, the numbered
# one from a release of a gh of the test's own, the rolling one from two rolling
# releases, and then the site built from them, with the repository's
# directory, with its index tarball, and with the newest index of the two
# rolling releases, as a run of main builds it. What it holds the build to:
#   - the rolling repository is served at fdroid/rolling/repo/, file for file
#     the signed one, with the page at its address in English and German, and
#     the page /fdroid/ has its part (address, fingerprint, the nightly app's
#     signer, link, QR code) in both languages, the numbered part unchanged;
#   - the newest index is the one made last of release/nightly and release/devel;
#   - the repository left out, with a ::warning:: line and an exit status of 0,
#     the numbered site as it is without the rolling flags (file for file),
#     where the rolling one has any fault: a tarball signed by the numbered
#     repository's key (cross-key), an APK that is not the one the signed index
#     names, an APK or a line of apks.tsv that the other does not have, a missing
#     APK, a planted index.html, the numbered app's package, a jar of two
#     archives, an address in apks.tsv, a link, a listing that fails, no
#     release, a draft's index, no certificate yet, no numbered repository on
#     the site; and that a fault of the numbered repository still fails the build;
#   - the one exit of 1 for the rolling repository, a certificate committed
#     without the QR code, found even where there is nothing to serve;
#   - --no-fdroid has no rolling repository, and no rolling option beside it;
#   - the certificate and the QR code are committed together (section 0).
# The checks are the numbered repository's, test.sh holds those; here they are
# held under the rolling profile only. Sections 1 to 9 hold the app alone,
# section 10 adds the add-on, Massimo Server, to either repository or both. No
# key of the project's is used.
#
# FDROID_SITE_SH names another build.sh than the committed one, a copy in
# packaging/site/ with a check taken out, to see that a case here fails
# without that check; FDROID_TEST_KEEP=1 keeps the temporary directory.
#
# Needs what test.sh needs (see its head): a JDK 17 or later, the Android SDK's
# build-tools 36.0.0 and a platform's android.jar, openssl, jq, python3, and
# fdroidserver from requirements.txt in a virtual environment of the test's own
# (the network), or FDROID_VENV, one that has it already.
set -euo pipefail

root=$(cd "$(dirname "$0")/../.." && pwd)
here=$root/packaging/fdroid
work=$(mktemp -d)
trap '[ -n "${FDROID_TEST_KEEP:-}" ] && echo "fdroid rolling site test: $work kept" || rm -rf "${work:?}"' EXIT

fail() {
	echo "FAIL: $*" >&2
	exit 1
}

# 0. The certificate of the rolling repository and the QR code of its part of
# the page are committed together, as the numbered repository's are (test.sh):
# the QR code is drawn from the link with the certificate's fingerprint, and
# the site's build fails without it once the certificate is there. Here a
# commit that adds the certificate and not the QR code fails the Debian package
# job of its own run, which runs this test for any change to the packaging.
committed_pair() { # <root>
	local r=$1
	if [ -f "$r/app/android/signing/fdroid-rolling-cert.pem" ] && [ ! -s "$r/packaging/site/fdroid-rolling-qr.svg" ]; then
		echo "app/android/signing/fdroid-rolling-cert.pem is committed without packaging/site/fdroid-rolling-qr.svg: the QR code is drawn from the fingerprint of that certificate and committed in the same commit as the certificate (packaging/README.md, \"The F-Droid repository\")" >&2
		return 1
	fi
}
committed_pair "$root" || fail "the certificate of the rolling F-Droid repository is committed without the QR code of its page"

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
	command -v "$tool" >/dev/null || fail "$tool is not installed (packaging/fdroid/test-rolling-site.sh, the head of the file)"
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
site_sh=${FDROID_SITE_SH:-$root/packaging/site/build.sh}
[ -f "$site_sh" ] || fail "$site_sh is no file"

# 2. Throwaway keys: the rolling app key (the nightly APK's signer), the numbered
# app key, the rolling repository's key, the numbered repository's key and another
# rolling repository key, and the two release keys.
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
genkey app-rolling rolling APP_KS_PASS
genkey app-numbered massimo APP_KS_PASS
genkey fdroid-rolling fdroid-rolling FDROID_KS_PASS
genkey fdroid-numbered fdroid FDROID_KS_PASS
genkey fdroid-other fdroid-rolling FDROID_KS_PASS
for k in rolling-release numbered-release; do
	openssl genpkey -algorithm ed25519 -out "$keys/$k.key" 2>/dev/null
	openssl pkey -in "$keys/$k.key" -pubout -out "$keys/$k.pem" 2>/dev/null
done
cert_sha() { openssl x509 -in "$1" -outform DER | sha256sum | cut -d' ' -f1; }
rfp=$(cert_sha "$keys/fdroid-rolling.pem")
rfp=${rfp^^}
nfp=$(cert_sha "$keys/fdroid-numbered.pem")
nfp=${nfp^^}
[ "$rfp" != "$nfp" ] || fail "the numbered repository key is the rolling one"
nightly_pkg=ch.metaworx.massimo.nightly
# What the page shows of the committed app certificates, which no key here is.
app_fp=$(cert_sha "$root/app/android/signing/app-cert.pem")
rapp_fp=$(cert_sha "$root/app/android/signing/rolling-cert.pem")
[ "$app_fp" != "$rapp_fp" ] || fail "the nightly app's committed certificate is the release app's"

# The two QR codes' stand-ins, which are drawn once from main's internal/qrcode.
qr=$work/fdroid-qr.svg
rqr=$work/fdroid-rolling-qr.svg
printf '<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1"><title>stand-in</title></svg>\n' >"$qr"
printf '<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1"><title>stand-in of the rolling repository</title></svg>\n' >"$rqr"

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
echo '<svg xmlns="http://www.w3.org/2000/svg"/>' >"$pair_root/packaging/site/fdroid-rolling-qr.svg"
committed_pair "$pair_root" || fail "a tree with the QR code and no certificate was refused"
cp "$keys/fdroid-rolling.pem" "$pair_root/app/android/signing/fdroid-rolling-cert.pem"
committed_pair "$pair_root" || fail "a tree with the certificate and the QR code was refused"
rm "$pair_root/packaging/site/fdroid-rolling-qr.svg"
refuses "a certificate committed without the QR code" "in the same commit as the certificate" committed_pair "$pair_root"
: >"$pair_root/packaging/site/fdroid-rolling-qr.svg"
refuses "a certificate committed with an empty QR code" "in the same commit as the certificate" committed_pair "$pair_root"
echo "fdroid rolling site test: the certificate and the QR code are committed together: ok"

# 3. APKs made and signed here, as test-rolling.sh makes them.
apkdir=$work/apks
mkdir "$apkdir"
mkapk() { # <package> <versionCode> <versionName> <signer: rolling|numbered>
	local pkg=$1 code=$2 name=$3 signer=$4 out
	out=$apkdir/$signer-$pkg-$code-$name.apk
	[ ! -f "$out" ] || { echo "$out"; return; }
	cat >"$apkdir/AndroidManifest.xml" <<EOF
<?xml version="1.0" encoding="utf-8"?>
<manifest xmlns:android="http://schemas.android.com/apk/res/android" package="$pkg"
    android:versionCode="$code" android:versionName="$name">
    <uses-sdk android:minSdkVersion="26" android:targetSdkVersion="36" />
    <application android:label="Massimo" />
</manifest>
EOF
	"$bt/aapt2" link --manifest "$apkdir/AndroidManifest.xml" -I "$android_jar" -o "$apkdir/unsigned.apk"
	"$root/packaging/app-sign.sh" apk "$apkdir/unsigned.apk" "$out" "$keys/app-$signer.p12" "$([ "$signer" = rolling ] && echo rolling || echo massimo)" \
		"$keys/app-$signer.pem" >/dev/null
	rm -f "$apkdir/unsigned.apk"
	echo "$out"
}
code_n=18000100
code_d=18000200
nightly_apk() { mkapk "$nightly_pkg" "$code_n" 0.19.0-0.dev-100-gaaaaaaaaa rolling; }
devel_apk() { mkapk "$nightly_pkg" "$code_d" 0.19.0-0.dev-200-gbbbbbbbbb rolling; }

# 4. A gh of the test's own, as test-rolling.sh has it: the releases of
# $STUB_DIR, one directory a release holding the files it has as assets (a file
# .draft makes it a draft; the tags are in the file tags, since a tag holds a
# slash). It answers the list of releases through the jq filter the scripts pass,
# with each asset's time as its file's (the time an index was made), and the
# download of assets.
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
# resign <release directory> <release key>: the signature of the directory's
# SHA256SUMS, base64 as release.yml writes it.
resign() {
	openssl pkeyutl -sign -inkey "$keys/$2.key" -rawin -in "$1/SHA256SUMS" | base64 -w0 >"$1/SHA256SUMS.sig"
	echo >>"$1/SHA256SUMS.sig"
}
# add_build <stub> <flavour> <apk>: the rolling release of a flavour, release/<flavour>.
add_build() {
	local d=$1/releases/release_$2
	mkdir -p "$d"
	echo "release/$2" >>"$1/tags"
	printf '%s  massimo_0.19.0_linux_amd64.tar.gz\n' "$(printf '%s' "$2" | sha256sum | cut -d' ' -f1)" >"$d/SHA256SUMS"
	cp "$3" "$d/massimo-android-$2.apk"
	printf '%s  massimo-android-%s.apk\n' "$(sha256sum "$3" | cut -d' ' -f1)" "$2" >>"$d/SHA256SUMS"
	resign "$d" rolling-release
}
# add_numbered <stub>: the numbered release, v0.18.0.
add_numbered() {
	local d=$1/releases/v0.18.0
	mkdir -p "$d"
	echo v0.18.0 >>"$1/tags"
	cp "$(mkapk ch.metaworx.massimo 18000000 0.18.0 numbered)" "$d/massimo-android.apk"
	printf '%s  massimo-android.apk\n' "$(sha256sum "$d/massimo-android.apk" | cut -d' ' -f1)" >"$d/SHA256SUMS"
	resign "$d" numbered-release
}
rpublish() { # <out> [<publish.sh options>]
	local out=$1
	shift
	"$here/publish.sh" --kind rolling --out "$out" --cert "$keys/fdroid-rolling.pem" --app-cert "$keys/app-rolling.pem" \
		--release-key "$keys/rolling-release.pem" "$@"
}
rsign() { # <in> <out> [<sign.sh options>]
	local in=$1 out=$2
	shift 2
	"$here/sign.sh" --kind rolling --in "$in" --out "$out" --keystore "$keys/fdroid-rolling.p12" --cert "$keys/fdroid-rolling.pem" \
		--app-cert "$keys/app-rolling.pem" --release-key "$keys/rolling-release.pem" "$@"
}

# 5. The two repositories, signed: the numbered one from v0.18.0, the rolling
# one from release/nightly and a devel build above it, and a rolling one of
# the nightly alone (the index of another run). The rolling index tarballs
# hold their APKs, and the numbered one fetches its APKs, so that the site is
# given the numbered repository as the directory sign.sh made (--fdroid): the
# fetching is test.sh's.
good=$(new_stub good)
add_build "$good" nightly "$(nightly_apk)"
add_build "$good" devel "$(devel_apk)"
add_numbered "$good"
export STUB_DIR=$good
"$here/publish.sh" --out "$work/num-pub" --cert "$keys/fdroid-numbered.pem" --app-cert "$keys/app-numbered.pem" \
	--release-key "$keys/numbered-release.pem" >"$work/num-pub.out"
"$here/sign.sh" --in "$work/num-pub" --out "$work/num" --keystore "$keys/fdroid-numbered.p12" --cert "$keys/fdroid-numbered.pem" \
	--app-cert "$keys/app-numbered.pem" --release-key "$keys/numbered-release.pem" >"$work/num-sign.out"
num_repo=$work/num/fdroid/repo
rpublish "$work/pub" >"$work/pub.out"
rsign "$work/pub" "$work/signed" --index-asset "$work/rolling-index.tar.gz" >"$work/sign.out"
rolling_repo=$work/signed/fdroid/repo
nightly_only=$(new_stub nightly-only)
add_build "$nightly_only" nightly "$(nightly_apk)"
STUB_DIR=$nightly_only rpublish "$work/pub-nightly" >"$work/pub-nightly.out"
STUB_DIR=$nightly_only rsign "$work/pub-nightly" "$work/signed-nightly" --index-asset "$work/rolling-index-nightly.tar.gz" >"$work/sign-nightly.out"
# The same rolling repository signed by the NUMBERED repository's key: a secret
# in the wrong place. sign.sh refuses it where the numbered certificate is the committed one;
# here the throwaway key stands in for it.
rsign "$work/pub" "$work/signed-cross" --keystore "$keys/fdroid-numbered.p12" --alias fdroid --cert "$keys/fdroid-numbered.pem" \
	--index-asset "$work/rolling-index-cross.tar.gz" >"$work/sign-cross.out"
for f in "$work/rolling-index.tar.gz" "$work/rolling-index-nightly.tar.gz" "$work/rolling-index-cross.tar.gz"; do
	[ -s "$f" ] || fail "no index asset $f"
done
[ -n "$(find "$rolling_repo" -maxdepth 1 -name '*.apk' -print -quit)" ] || fail "the signed rolling repository holds no APK: the test says nothing"
[ -n "$(find "$num_repo" -maxdepth 1 -name '*.apk' -print -quit)" ] || fail "the signed numbered repository holds no APK: the test says nothing"
echo "fdroid rolling site test: both repositories made and signed: ok"

# 6. The site's build. build_site <out> <build.sh options>: the numbered
# repository as the directory, the rolling certificate and the QR codes the
# test's, and no apt repository and no docs.
build_site() {
	local out=$1
	shift
	"$site_sh" --out "$out" --no-apt --no-docs --fdroid "$num_repo" --fdroid-cert "$keys/fdroid-numbered.pem" --fdroid-qr "$qr" \
		--fdroid-rolling-cert "$keys/fdroid-rolling.pem" --fdroid-rolling-qr "$rqr" "$@"
}
# build_numbered <out> <build.sh options>: the numbered site alone, as before there was a rolling repository.
build_numbered() {
	local out=$1
	shift
	"$site_sh" --out "$out" --no-apt --no-docs --fdroid "$num_repo" --fdroid-cert "$keys/fdroid-numbered.pem" --fdroid-qr "$qr" "$@"
}
repo_apks() { find "$1" -maxdepth 1 -name '*.apk' -printf '%f ' | tr ' ' '\n' | LC_ALL=C sort | tr '\n' ' '; }

# The numbered site, with no rolling flag: the one every rolling fault must leave as it is.
build_numbered "$work/site-numbered" >"$work/site-numbered.out" 2>&1 || { cat "$work/site-numbered.out" >&2; fail "the numbered site alone was not built"; }
[ ! -e "$work/site-numbered/fdroid/rolling" ] || fail "the numbered site has a rolling directory"
! grep -q 'rolling' "$work/site-numbered.out" || fail "a build without the rolling flags says something of the rolling repository"
# ... its page is the template with the rolling part left out, markers and all.
np=$work/site-numbered/fdroid/index.html
! grep -qi 'rolling' "$np" || fail "the page /fdroid/ of a site without the rolling repository says something of it"
! grep -qF 'BEGIN ROLLING' "$np" || fail "the page /fdroid/ of a site without the rolling repository keeps the markers"
sed -e '/<!-- BEGIN ROLLING/,/<!-- END ROLLING/d' -e '/<!-- BEGIN ADDON /,/<!-- END ADDON /d' -e "s/{{FINGERPRINT}}/$nfp/g" -e "s/{{APP_FINGERPRINT}}/$app_fp/g" "$root/packaging/site/fdroid.html" |
	cmp -s - "$np" || fail "the page /fdroid/ of a site without the rolling repository is not the template without the rolling part"
[ "$(grep -c 'id="rolling' "$root/packaging/site/fdroid.html")" = 2 ] || fail "the template has not one rolling part in each language"
[ "$(grep -c '<!-- BEGIN ROLLING' "$root/packaging/site/fdroid.html")" = 2 ] || fail "the template has not two BEGIN ROLLING markers"
[ "$(grep -c '<!-- END ROLLING' "$root/packaging/site/fdroid.html")" = 2 ] || fail "the template has not two END ROLLING markers"
echo "fdroid rolling site test: the numbered site alone: ok"

# page_checks <site>: what the numbered pages still have where the site has the
# rolling repository too, and the links of every page resolve.
numbered_page_ok() {
	local page=$1/fdroid/index.html
	[ "$(grep -cF "<pre><code>$nfp</code></pre>" "$page")" = 2 ] || fail "the page /fdroid/ does not show the numbered fingerprint in both languages"
	[ "$(grep -cF "<pre><code>$app_fp</code></pre>" "$page")" = 2 ] || fail "the page /fdroid/ does not show the release app's fingerprint in both languages"
	[ "$(grep -cF '<pre><code>https://massimo.metaworx.ch/fdroid/repo</code></pre>' "$page")" = 2 ] || fail "the page /fdroid/ does not show the numbered address in both languages"
	cmp -s "$qr" "$1/fdroid/fdroid-qr.svg" || fail "the numbered QR code is not the committed file"
	sed '/<!-- BEGIN ADDON /,/<!-- END ADDON /d' "$root/packaging/site/fdroid-repo.html" | cmp -s - "$1/fdroid/repo/index.html" ||
		fail "the page at the numbered repository's address is not the committed one without the add-on's part"
}
# rolling_page_ok <site>: the part of the page /fdroid/ for the rolling repository, in
# both languages, and the page at the repository's address.
rolling_page_ok() {
	local site=$1 page=$1/fdroid/index.html land=$1/fdroid/rolling/repo/index.html
	[ -s "$page" ] || fail "$site has no page /fdroid/"
	grep -qF 'id="rolling"' "$page" || fail "the page /fdroid/ has no rolling part in English"
	grep -qF 'id="rolling-de"' "$page" || fail "the page /fdroid/ has no rolling part in German"
	[ "$(grep -cF '<pre><code>https://massimo.metaworx.ch/fdroid/rolling/repo</code></pre>' "$page")" = 2 ] ||
		fail "the page /fdroid/ does not show the rolling address in both languages"
	[ "$(grep -cF "<pre><code>$rfp</code></pre>" "$page")" = 2 ] || fail "the page /fdroid/ does not show the rolling fingerprint $rfp in both languages"
	[ "$(grep -cF "<pre><code>$rapp_fp</code></pre>" "$page")" = 2 ] || fail "the page /fdroid/ does not show the nightly app's fingerprint $rapp_fp in both languages"
	[ "$(grep -cF "href=\"https://fdroid.link/#https://massimo.metaworx.ch/fdroid/rolling/repo?fingerprint=$rfp\"" "$page")" = 2 ] ||
		fail "the rolling link is not fdroid.link's with the rolling fingerprint, in both languages"
	[ "$(grep -cF 'src="/fdroid/fdroid-rolling-qr.svg"' "$page")" = 2 ] || fail "the page /fdroid/ does not show the rolling QR code in both languages"
	grep -qF 'needs its full address' "$page" || fail "the page /fdroid/ does not say that the rolling repository needs its full address"
	grep -qF 'braucht seine vollständige Adresse' "$page" || fail "the page /fdroid/ does not say in German that the rolling repository needs its full address"
	grep -qF 'ch.metaworx.massimo.nightly' "$page" || fail "the page /fdroid/ does not name the nightly app"
	! grep -qF '{{' "$page" || fail "the page /fdroid/ keeps a placeholder"
	cmp -s "$rqr" "$site/fdroid/fdroid-rolling-qr.svg" || fail "the rolling QR code is not the committed file"
	# The page at the address: the committed template as it is, both languages, the address, no fingerprint.
	[ -s "$land" ] || fail "$site has no page at the rolling repository's address"
	sed '/<!-- BEGIN NIGHTLY-ADDON /,/<!-- END NIGHTLY-ADDON /d' "$root/packaging/site/fdroid-rolling-repo.html" | cmp -s - "$land" ||
		fail "the page at the rolling repository's address is not packaging/site/fdroid-rolling-repo.html without the add-on's part"
	grep -q 'id="en"' "$land" || fail "the page at the rolling repository's address has no English"
	grep -q 'id="de"' "$land" || fail "the page at the rolling repository's address has no German"
	[ "$(grep -cF '<pre><code>https://massimo.metaworx.ch/fdroid/rolling/repo</code></pre>' "$land")" = 2 ] ||
		fail "the page at the rolling repository's address does not show the address in both languages"
	[ "$(grep -cF 'href="/fdroid/"' "$land")" = 2 ] || fail "the page at the rolling repository's address does not link /fdroid/ in both languages"
	[ "$(grep -cF 'href="/fdroid/#rolling"' "$land")" = 1 ] || fail "the page at the rolling repository's address does not link the rolling part of /fdroid/ in English"
	[ "$(grep -cF 'href="/fdroid/#rolling-de"' "$land")" = 1 ] || fail "the page at the rolling repository's address does not link the rolling part of /fdroid/ in German"
	grep -qF 'full address' "$land" || fail "the page at the rolling repository's address does not say that it needs its full address"
	grep -qF 'vollständige Adresse' "$land" || fail "the page at the rolling repository's address does not say in German that it needs its full address"
	! grep -qE '[0-9A-Fa-f]{64}|([0-9A-Fa-f]{2}:){7}[0-9A-Fa-f]{2}' "$land" || fail "the page at the rolling repository's address shows a fingerprint: /fdroid/ is their one place"
	! grep -qF '{{' "$land" || fail "the page at the rolling repository's address keeps a placeholder"
	[ ! -e "$site/fdroid-rolling-repo.html" ] || fail "the template fdroid-rolling-repo.html is a page at the root of $site"
	[ ! -e "$site/fdroid.html" ] || fail "the template fdroid.html is a page at the root of $site"
	numbered_page_ok "$site"
	python3 -I "$root/packaging/site/site.py" check --no-docs --out "$site" >/dev/null || fail "a link of the site's pages is dead (the rolling part and its page included)"
}
# has_rolling <site> <build log>: the build kept the rolling repository: no warning, and the directory is there.
has_rolling() {
	[ ! -s "$2" ] || ! grep -q '::warning::' "$2" || { cat "$2" >&2; fail "$1 was built with a warning: the rolling repository was left out"; }
	[ -d "$1/fdroid/rolling/repo" ] || { cat "$2" >&2; fail "$1 has no rolling repository"; }
}
# rolling_is <signed repository> <site>: the site's fdroid/rolling/repo is the signed repository, file for file,
# and one file more, the page at its address, which is the site's own and no file of the repository's.
rolling_is() {
	local rest=$work/rolling-is
	[ ! -e "$1/index.html" ] || fail "the signed repository holds an index.html: the test says nothing"
	rm -rf "$rest"
	cp -R "$2/fdroid/rolling/repo" "$rest"
	rm "$rest/index.html"
	diff -r "$1" "$rest" >/dev/null || fail "the rolling repository of $2 is not the signed one"
}

# 7. Both repositories on the site: from the directory, from the index tarball,
# and from the newest index. The numbered repository, its page and the home
# are what they are without the rolling one.
build_site "$work/site-a" --fdroid-rolling "$rolling_repo" >"$work/site-a.out" 2>&1 || { cat "$work/site-a.out" >&2; fail "the site with both repositories was not built from the directory"; }
has_rolling "$work/site-a" "$work/site-a.out"
grep -q '^build.sh: the rolling F-Droid repository$' "$work/site-a.out" || fail "the build does not say that it has the rolling repository"
grep -q 'rolling F-Droid: 2 APKs' "$work/site-a.out" || fail "the build does not name the rolling repository's APKs"
rolling_is "$rolling_repo" "$work/site-a"
rolling_page_ok "$work/site-a"
[ "$(repo_apks "$work/site-a/fdroid/rolling/repo")" = "${nightly_pkg}_$code_n.apk ${nightly_pkg}_$code_d.apk " ] || fail "the rolling repository holds $(repo_apks "$work/site-a/fdroid/rolling/repo")"
diff -r "$work/site-numbered/fdroid/repo" "$work/site-a/fdroid/repo" >/dev/null || fail "the rolling repository changed the numbered one"
diff <(cd "$work/site-numbered" && find . -type f ! -path './fdroid/*' | sort | xargs sha256sum) \
	<(cd "$work/site-a" && find . -type f ! -path './fdroid/*' | sort | xargs sha256sum) >/dev/null || fail "the rolling repository changed a page outside /fdroid/"
build_site "$work/site-b" --fdroid-rolling-index "$work/rolling-index.tar.gz" >"$work/site-b.out" 2>&1 || { cat "$work/site-b.out" >&2; fail "the site was not built from the rolling index tarball"; }
has_rolling "$work/site-b" "$work/site-b.out"
rolling_is "$rolling_repo" "$work/site-b"
rolling_page_ok "$work/site-b"
diff -r "$work/site-a" "$work/site-b" >/dev/null || fail "the site from the tarball is not the site from the directory"
echo "fdroid rolling site test: both repositories on the site: ok"

# The newest index is the one made last of the two rolling releases, whichever
# flavour: the nightly's carries the nightly alone here, the devel's both builds.
rel=$(new_stub rel)
add_build "$rel" nightly "$(nightly_apk)"
add_build "$rel" devel "$(devel_apk)"
cp "$work/rolling-index-nightly.tar.gz" "$rel/releases/release_nightly/massimo-fdroid-rolling-index.tar.gz"
cp "$work/rolling-index.tar.gz" "$rel/releases/release_devel/massimo-fdroid-rolling-index.tar.gz"
touch -d '2026-12-01 10:00:00 UTC' "$rel/releases/release_nightly/massimo-fdroid-rolling-index.tar.gz"
touch -d '2026-12-02 10:00:00 UTC' "$rel/releases/release_devel/massimo-fdroid-rolling-index.tar.gz"
STUB_DIR=$rel build_site "$work/site-c1" --fdroid-rolling-index newest >"$work/site-c1.out" 2>&1 || { cat "$work/site-c1.out" >&2; fail "the newest rolling index was not taken"; }
grep -q 'the rolling F-Droid index of release/devel$' "$work/site-c1.out" || fail "the newest index is not the one of release/devel"
has_rolling "$work/site-c1" "$work/site-c1.out"
rolling_is "$rolling_repo" "$work/site-c1"
rolling_page_ok "$work/site-c1"
touch -d '2026-12-03 10:00:00 UTC' "$rel/releases/release_nightly/massimo-fdroid-rolling-index.tar.gz"
STUB_DIR=$rel build_site "$work/site-c2" --fdroid-rolling-index newest >"$work/site-c2.out" 2>&1 || { cat "$work/site-c2.out" >&2; fail "the newest rolling index was not taken"; }
grep -q 'the rolling F-Droid index of release/nightly$' "$work/site-c2.out" || fail "the index made last is not the one of release/nightly"
has_rolling "$work/site-c2" "$work/site-c2.out"
rolling_is "$work/signed-nightly/fdroid/repo" "$work/site-c2"
rolling_page_ok "$work/site-c2"
[ "$(repo_apks "$work/site-c1/fdroid/rolling/repo")" != "$(repo_apks "$work/site-c2/fdroid/rolling/repo")" ] || fail "the two indexes hold the same APKs: the test says nothing"
# A draft's index and a numbered release's, which carry newer ones, are not taken: the rolling releases' alone.
mkdir -p "$rel/releases/release_stale" "$rel/releases/v0.18.0"
cp "$work/rolling-index-nightly.tar.gz" "$rel/releases/release_stale/massimo-fdroid-rolling-index.tar.gz"
echo release/stale >>"$rel/tags"
cp "$work/rolling-index-nightly.tar.gz" "$rel/releases/v0.18.0/massimo-fdroid-rolling-index.tar.gz"
echo v0.18.0 >>"$rel/tags"
touch -d '2026-12-04 10:00:00 UTC' "$rel/releases/release_stale/massimo-fdroid-rolling-index.tar.gz" "$rel/releases/v0.18.0/massimo-fdroid-rolling-index.tar.gz"
touch "$rel/releases/release_devel/.draft"
touch -d '2026-12-05 10:00:00 UTC' "$rel/releases/release_devel/massimo-fdroid-rolling-index.tar.gz"
STUB_DIR=$rel build_site "$work/site-c3" --fdroid-rolling-index newest >"$work/site-c3.out" 2>&1 || { cat "$work/site-c3.out" >&2; fail "the newest rolling index was not taken"; }
has_rolling "$work/site-c3" "$work/site-c3.out"
grep -q 'the rolling F-Droid index of release/nightly$' "$work/site-c3.out" || fail "a draft's index, a release of another name or a numbered release's was taken"
rm "$rel/releases/release_devel/.draft"
echo "fdroid rolling site test: the newest rolling index is the one made last: ok"

# 8. What leaves the rolling repository out, each for its own reason: the build
# goes on with an exit status of 0, says why in a ::warning:: line, and the
# site is the numbered one as it is without the rolling flags, file for file.
left_out() { # <what> <message the warning gives> <build.sh options>
	local what=$1 message=$2
	shift 2
	rm -rf "$work/site-lo"
	build_site "$work/site-lo" "$@" >"$work/site-lo.out" 2>&1 || {
		cat "$work/site-lo.out" >&2
		fail "$what failed the build, which a fault of the rolling repository must not"
	}
	if [ -e "$work/site-lo/fdroid/rolling" ] || ! grep -q '^::warning::build.sh: the site has no rolling F-Droid repository: ' "$work/site-lo.out"; then
		cat "$work/site-lo.out" >&2
		fail "$what was not left out: the site has the rolling repository"
	fi
	grep -q "^::warning::build.sh: the site has no rolling F-Droid repository: .*$message" "$work/site-lo.out" || {
		cat "$work/site-lo.out" >&2
		fail "$what was left out, but the warning does not say '$message'"
	}
	[ ! -e "$work/site-lo/fdroid/rolling" ] || fail "$what: the site has fdroid/rolling"
	diff -r "$work/site-numbered" "$work/site-lo" >/dev/null || fail "$what: the site is not the numbered site as it is without the rolling flags"
}
# edit_asset <index tarball> <out> <command run in the unpacked asset>: the asset again, packed as sign.sh packs it.
edit_asset() {
	local t=$work/edit-asset
	rm -rf "$t"
	mkdir "$t"
	tar -C "$t" -xzf "$1"
	(cd "$t" && eval "$3")
	tar -C "$t" --sort=name --mtime=@0 --owner=0 --group=0 --numeric-owner -cf - fdroid | gzip -9 -n >"$2"
}
repo_copy() { # <dir> [<signed repository>]: a fresh copy of the signed rolling repository, which the tests then spoil
	rm -rf "${1:?}"
	mkdir "$1"
	cp -R "${2:-$rolling_repo}/." "$1/"
}
nightly_apk_name=${nightly_pkg}_$code_n.apk
devel_apk_name=${nightly_pkg}_$code_d.apk

# The key: a repository whose jars the NUMBERED repository's key signed.
left_out "a tarball signed by the numbered repository's key (cross-key)" "is not signed by" --fdroid-rolling-index "$work/rolling-index-cross.tar.gz"
left_out "a directory signed by the numbered repository's key (cross-key)" "is not signed by" --fdroid-rolling "$work/signed-cross/fdroid/repo"
# The certificate the site is given is the one that counts: the rolling repository checked against another rolling key's.
left_out "a rolling repository against another rolling key's certificate" "is not signed by" --fdroid-rolling "$rolling_repo" \
	--fdroid-rolling-cert "$keys/fdroid-other.pem"
# The APKs. One that differs from the signed index's sum, in the tarball and in the directory.
edit_asset "$work/rolling-index.tar.gz" "$work/swapped.tar.gz" "cp '$(devel_apk)' 'fdroid/repo/$nightly_apk_name'"
left_out "an APK that is not the one the signed index names" "is not the APK the signed index names" --fdroid-rolling-index "$work/swapped.tar.gz"
repo_copy "$work/dir-swapped"
cp "$(devel_apk)" "$work/dir-swapped/$nightly_apk_name"
left_out "an APK of the directory that is not the one the signed index names" "is not the APK the signed index names" --fdroid-rolling "$work/dir-swapped"
# ... one that apks.tsv does not list, and one that it lists and the index does not.
edit_asset "$work/rolling-index.tar.gz" "$work/short-list.tar.gz" "sed -i '/$devel_apk_name/d' fdroid/apks.tsv"
left_out "an APK of the index that apks.tsv does not list" "which apks.tsv does not" --fdroid-rolling-index "$work/short-list.tar.gz"
edit_asset "$work/rolling-index.tar.gz" "$work/long-list.tar.gz" "printf '${nightly_pkg}_1.apk\t%s\n' \"\$(sha256sum fdroid/repo/$nightly_apk_name | cut -d' ' -f1)\" >>fdroid/apks.tsv"
left_out "a line of apks.tsv that the index does not list" "which the signed index does not list" --fdroid-rolling-index "$work/long-list.tar.gz"
edit_asset "$work/rolling-index.tar.gz" "$work/sum-list.tar.gz" "sed -i '1s#\\t[0-9a-f]\\{64\\}\$#\\t$(printf '%064d' 0)#' fdroid/apks.tsv"
left_out "a line of apks.tsv with another sum than the signed index's" "the signed index" --fdroid-rolling-index "$work/sum-list.tar.gz"
edit_asset "$work/rolling-index.tar.gz" "$work/url-list.tar.gz" "sed -i '1s#\$#\\thttps://github.com/metaworx/massimo/releases/download/release/devel/massimo-android-devel.apk#' fdroid/apks.tsv"
left_out "a line of apks.tsv with an address, which the rolling index has no use for" "holds its APKs, and none is fetched" --fdroid-rolling-index "$work/url-list.tar.gz"
# ... an APK in the repository that the signed index does not list, in the tarball and in the directory, and one missing.
edit_asset "$work/rolling-index.tar.gz" "$work/extra-apk.tar.gz" "cp '$(devel_apk)' fdroid/repo/${nightly_pkg}_1.apk"
left_out "an APK in the index tarball that the signed index does not list" "which the signed index does not list" --fdroid-rolling-index "$work/extra-apk.tar.gz"
repo_copy "$work/dir-extra"
cp "$(devel_apk)" "$work/dir-extra/${nightly_pkg}_1.apk"
left_out "an APK in the directory that the signed index does not list" "which the signed index does not list" --fdroid-rolling "$work/dir-extra"
edit_asset "$work/rolling-index.tar.gz" "$work/missing-apk.tar.gz" "rm fdroid/repo/$devel_apk_name"
left_out "an APK the signed index lists that the tarball lacks" "which the F-Droid repository does not hold" --fdroid-rolling-index "$work/missing-apk.tar.gz"
repo_copy "$work/dir-missing"
rm "$work/dir-missing/$devel_apk_name"
left_out "an APK the signed index lists that the directory lacks" "which the F-Droid repository does not hold" --fdroid-rolling "$work/dir-missing"
edit_asset "$work/rolling-index.tar.gz" "$work/no-apk.tar.gz" 'rm fdroid/repo/*.apk'
left_out "a tarball without any APK" "holds no APK" --fdroid-rolling-index "$work/no-apk.tar.gz"
# A page of its own in the repository, which the site's page at its address is not to stand in for.
repo_copy "$work/dir-page"
echo '<!DOCTYPE html><title>planted</title>' >"$work/dir-page/index.html"
left_out "a repository directory with an index.html of its own" "holds index.html, which sign.sh does not write into a repository" --fdroid-rolling "$work/dir-page"
edit_asset "$work/rolling-index.tar.gz" "$work/page.tar.gz" "echo '<!DOCTYPE html><title>planted</title>' >fdroid/repo/index.html"
left_out "an index tarball with an index.html of its own" "which sign.sh does not write into an index" --fdroid-rolling-index "$work/page.tar.gz"
# The layout: files that sign.sh does not write, a link.
repo_copy "$work/dir-layout"
mkdir "$work/dir-layout/status"
echo x >"$work/dir-layout/status/running.json"
left_out "a repository directory with status files" "does not write into a repository" --fdroid-rolling "$work/dir-layout"
repo_copy "$work/dir-link"
ln -s /dev/null "$work/dir-link/evil.png"
left_out "a repository directory with a link" "is no file" --fdroid-rolling "$work/dir-link"
edit_asset "$work/rolling-index.tar.gz" "$work/link.tar.gz" 'ln -s /dev/null fdroid/repo/evil.png'
left_out "an index tarball with a link" "is no file" --fdroid-rolling-index "$work/link.tar.gz"
edit_asset "$work/rolling-index.tar.gz" "$work/no-list.tar.gz" 'rm fdroid/apks.tsv'
left_out "an index tarball without its list" "has no fdroid/apks.tsv" --fdroid-rolling-index "$work/no-list.tar.gz"
repo_copy "$work/dir-images"
printf 'other bytes' >"$work/dir-images/icons/icon.png"
left_out "an image with other bytes than the signed index names" "is not the image the signed index names" --fdroid-rolling "$work/dir-images"
repo_copy "$work/dir-images"
cp "$root/internal/server/ui/brand/tile-512.png" "$work/dir-images/icons/other.png"
left_out "an image the signed index does not name" "is an image that the signed index does not name" --fdroid-rolling "$work/dir-images"
# The package: the numbered app's repository, signed by the ROLLING repository's key, which is every check but this one.
repo_copy "$work/dir-package" "$num_repo"
rm -rf "${work:?}/dir-package/icons" "${work:?}/dir-package/ch.metaworx.massimo"
sign_jar() { # <repository directory> <entry|index-v1> <key> <alias>: the jar of the JSON file beside it, made again and signed
	local dir=$1 name=$2 key=$3 alias=$4
	rm -f "${dir:?}/$name.jar"
	python3 -I - "$dir/$name.jar" "$dir/$name.json" "$name.json" <<'PY'
import sys
import zipfile

with zipfile.ZipFile(sys.argv[1], "w") as z:
    z.write(sys.argv[2], sys.argv[3])
PY
	if [ "$name" = entry ]; then
		"$bt/apksigner" sign --ks "$keys/$key.p12" --ks-key-alias "$alias" --ks-pass env:FDROID_KS_PASS --min-sdk-version 23 \
			--max-sdk-version 24 --v1-signing-enabled true --v2-signing-enabled false --v3-signing-enabled false \
			--v4-signing-enabled false "$dir/$name.jar" >/dev/null
	else
		jarsigner -keystore "$keys/$key.p12" -storetype PKCS12 -storepass:env FDROID_KS_PASS -digestalg SHA1 \
			-sigalg SHA1withRSA "$dir/$name.jar" "$alias" >/dev/null
	fi
}
# The numbered repository's directory of its own package's images is none the rolling layout has: the
# images are left behind, and nothing but the package is what the repository gets wrong.
python3 -I - "$work/dir-package" <<'PY' || fail "the numbered repository does not list the numbered app alone: the test says nothing"
import json
import sys

repo = sys.argv[1]
v2 = json.load(open(repo + "/index-v2.json"))
assert list(v2["packages"]) == ["ch.metaworx.massimo"], list(v2["packages"])
PY
sign_jar "$work/dir-package" entry fdroid-rolling fdroid-rolling
sign_jar "$work/dir-package" index-v1 fdroid-rolling fdroid-rolling
left_out "the numbered app's package, in a repository the rolling key signed" "the packages ch.metaworx.massimo, not $nightly_pkg alone" --fdroid-rolling "$work/dir-package"
# ... and index-v1.json alone: the package of its apps, which index-v2.json does not vouch for.
repo_copy "$work/dir-v1-package"
sed -i "s/\"packageName\": *\"$nightly_pkg\"/\"packageName\": \"ch.metaworx.massimo\"/" "$work/dir-v1-package/index-v1.json"
! cmp -s "$work/dir-v1-package/index-v1.json" "$rolling_repo/index-v1.json" || fail "index-v1.json has no packageName to change: the test says nothing"
sign_jar "$work/dir-v1-package" index-v1 fdroid-rolling fdroid-rolling
left_out "index-v1.json of another package than the rolling one's" "index-v1.json does not list the package $nightly_pkg alone" --fdroid-rolling "$work/dir-v1-package"
# The jars. A jar that holds a second archive in the comment of its end-of-archive
# record, which Java does not read and Python's zipfile does: Java verifies the genuine
# jar and keytool names its signer, the second archive is the forged file beside the
# jar. The one plain archive rule refuses it.
jar_verified() { # <jar>: not a pipe into grep -q, which ends the writer, and fails pipefail
	local report
	printf 'jdk.jar.disabledAlgorithms=MD2, MD5, RSA keySize < 1024, DSA keySize < 1024\n' >"$work/jar.security"
	report=$(jarsigner -J-Duser.language=en -J-Duser.country=US -verify -J-Djava.security.properties="$work/jar.security" "$1" 2>&1) || true
	grep -qx 'jar verified\.' <<<"$report"
}
jar_signer() { # <jar>: the SHA-256 of the signing certificate, of one signer
	local report
	report=$(keytool -J-Duser.language=en -J-Duser.country=US -printcert -jarfile "$1" 2>&1)
	[ "$(grep -c '^Signer #[0-9]*:' <<<"$report")" = 1 ] || { echo none; return; }
	sed -n 's/^[[:space:]]*SHA256: //p' <<<"$report" | tr -d ': ' | tr 'a-f' 'A-F'
}
polyglot_jar() { # <genuine jar> <forged file> <name> <out jar>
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
polyglot_jar "$rolling_repo/entry.jar" "$work/poly/entry.json.forged" entry.json "$work/poly/entry.jar"
mv "$work/poly/entry.json.forged" "$work/poly/entry.json"
printf '{"repo": {}, "apps": [], "packages": {"forged": []}}\n' >"$work/poly/index-v1.json"
polyglot_jar "$rolling_repo/index-v1.jar" "$work/poly/index-v1.json" index-v1.json "$work/poly/index-v1.jar"
for jar in entry index-v1; do
	jar_verified "$work/poly/$jar.jar" || fail "jarsigner does not verify the $jar.jar of two archives: the test says nothing"
	[ "$(jar_signer "$work/poly/$jar.jar")" = "$rfp" ] || fail "keytool does not name the rolling repository's certificate for the $jar.jar of two archives: the test says nothing"
	cmp -s <(python3 -I -c 'import sys, zipfile; sys.stdout.buffer.write(zipfile.ZipFile(sys.argv[1]).read(sys.argv[2]))' "$work/poly/$jar.jar" "$jar.json") \
		"$work/poly/$jar.json" || fail "Python does not read the forged $jar.json from the $jar.jar of two archives: the test says nothing"
	! cmp -s "$rolling_repo/$jar.json" "$work/poly/$jar.json" || fail "the forged $jar.json is the genuine one: the test says nothing"
done
left_out "an entry.jar of two archives, the second in the first's comment" "entry.jar does not hold the entry.json beside it" --fdroid-rolling "$work/poly"
repo_copy "$work/poly-v1"
cp "$work/poly/index-v1.json" "$work/poly/index-v1.jar" "$work/poly-v1/"
left_out "an index-v1.jar of two archives, the second in the first's comment" "index-v1.jar does not hold the index-v1.json beside it" --fdroid-rolling "$work/poly-v1"
edit_asset "$work/rolling-index.tar.gz" "$work/poly.tar.gz" "cp '$work/poly/entry.jar' '$work/poly/entry.json' '$work/poly/index-v2.json' fdroid/repo/"
left_out "an index tarball whose entry.jar is of two archives" "entry.jar does not hold the entry.json beside it" --fdroid-rolling-index "$work/poly.tar.gz"
# index-v2.json is what entry.json names.
repo_copy "$work/index-v2"
sed -i '0,/"address"/s//"addresz"/' "$work/index-v2/index-v2.json"
left_out "an index-v2.json changed after the signing" "is not the file the signed entry.json names" --fdroid-rolling "$work/index-v2"
echo "fdroid rolling site test: what leaves the rolling repository out (the repository's own faults): ok"

# What is missing, not wrong: no certificate yet, no release, no asset, a listing that fails, a path that is
# no file, no numbered repository to carry the page. The same warning and exit status.
left_out "a certificate that is not committed yet" "is not committed yet" --fdroid-rolling "$rolling_repo" --fdroid-rolling-cert "$work/none.pem"
# ... and no QR code either, which is the state of the repository until the owner has made the key: nothing is asked for.
left_out "no certificate and no QR code yet" "is not committed yet" --fdroid-rolling "$rolling_repo" --fdroid-rolling-cert "$work/none.pem" \
	--fdroid-rolling-qr "$work/no-qr.svg"
left_out "a certificate that is no certificate" "is no certificate" --fdroid-rolling "$rolling_repo" --fdroid-rolling-cert "$rqr"
left_out "a directory that is none" "is no directory" --fdroid-rolling "$work/none"
left_out "an index tarball that is none" "is no file" --fdroid-rolling-index "$work/none.tar.gz"
printf 'not a tarball' >"$work/not-a.tar.gz"
left_out "an index file that is no tarball" "is no tarball" --fdroid-rolling-index "$work/not-a.tar.gz"
none=$(new_stub none)
add_numbered "$none"
add_build "$none" nightly "$(nightly_apk)"
STUB_DIR=$none left_out "no rolling release that carries an index" "no rolling release carries massimo-fdroid-rolling-index.tar.gz yet" --fdroid-rolling-index newest
STUB_DIR=$rel STUB_FAIL=1 left_out "a listing of the releases that fails" "the index of the rolling releases is not had" --fdroid-rolling-index newest
# The default certificate is the committed one, which is none today: a build without --fdroid-rolling-cert
# leaves the repository out too, whether the certificate is committed yet or not (then no throwaway
# key signed it).
rm -rf "$work/site-default"
"$site_sh" --out "$work/site-default" --no-apt --no-docs --fdroid "$num_repo" --fdroid-cert "$keys/fdroid-numbered.pem" --fdroid-qr "$qr" \
	--fdroid-rolling "$rolling_repo" --fdroid-rolling-qr "$rqr" >"$work/site-default.out" 2>&1 || { cat "$work/site-default.out" >&2; fail "the build with the default rolling certificate failed"; }
grep -q '^::warning::build.sh: the site has no rolling F-Droid repository: ' "$work/site-default.out" || fail "the build with the default rolling certificate does not warn"
[ ! -e "$work/site-default/fdroid/rolling" ] || fail "the build with the default rolling certificate has a rolling repository"
# No numbered repository on the site (no release carries an index yet): the page /fdroid/ that carries the
# rolling one's address does not exist, and the rolling repository is left out, which is no reason to fail.
rm -rf "$work/site-nonum"
STUB_DIR=$good "$site_sh" --out "$work/site-nonum" --no-apt --no-docs --fdroid-index newest --fdroid-cert "$keys/fdroid-numbered.pem" --fdroid-qr "$qr" \
	--fdroid-rolling-cert "$keys/fdroid-rolling.pem" --fdroid-rolling-qr "$rqr" --fdroid-rolling "$rolling_repo" >"$work/site-nonum.out" 2>&1 ||
	{ cat "$work/site-nonum.out" >&2; fail "a build without a numbered repository failed because of the rolling one"; }
grep -q '^::warning::build.sh: the site has no rolling F-Droid repository: the site has no numbered F-Droid repository' "$work/site-nonum.out" ||
	fail "a site without the numbered repository does not say why it has no rolling one"
[ ! -e "$work/site-nonum/fdroid" ] || fail "a site without the numbered repository has an fdroid directory"
echo "fdroid rolling site test: what is missing leaves the rolling repository out: ok"

# 9. The numbered repository's faults still fail the build, whether the rolling
# one is good or not; the rolling one never changes an exit status.
refuses "a numbered repository signed by another key beside a good rolling one" "is not signed by" \
	build_site "$work/site-refused" --fdroid-rolling "$rolling_repo" --fdroid-cert "$keys/fdroid-other.pem"
[ ! -e "$work/site-refused" ] || fail "a refused build left a site"
refuses "a numbered repository served without its certificate beside a rolling one" "does not exist: a site that serves the F-Droid repository needs the certificate" \
	build_site "$work/site-refused" --fdroid-rolling "$rolling_repo" --fdroid-cert "$work/no-cert.pem"
# The one exit of 1 of the rolling repository: the certificate is committed (the file is there) and the QR code is not.
exit_is() { # <status> <what> <message> <command...>
	local want=$1 what=$2 message=$3 got=0
	shift 3
	"$@" >"$work/exit.out" 2>&1 || got=$?
	[ "$got" = "$want" ] || {
		cat "$work/exit.out" >&2
		fail "$what exits $got, not $want"
	}
	grep -q -- "$message" "$work/exit.out" || {
		cat "$work/exit.out" >&2
		fail "$what does not say '$message'"
	}
}
exit_is 1 "a rolling certificate committed without its QR code" "is committed and the QR code of the rolling repository's page" \
	build_site "$work/site-refused" --fdroid-rolling "$rolling_repo" --fdroid-rolling-qr "$work/no-qr.svg"
: >"$work/empty-qr.svg"
exit_is 1 "a rolling certificate committed with an empty QR code" "is committed and the QR code of the rolling repository's page" \
	build_site "$work/site-refused" --fdroid-rolling "$rolling_repo" --fdroid-rolling-qr "$work/empty-qr.svg"
# ... found where there is nothing to serve too, as the build is the place to find out: a tarball that is bad,
# or no index at all.
exit_is 1 "a rolling certificate committed without its QR code, with no rolling index to serve" "is committed and the QR code of the rolling repository's page" \
	build_site "$work/site-refused" --fdroid-rolling-index "$work/swapped.tar.gz" --fdroid-rolling-qr "$work/no-qr.svg"
STUB_DIR=$none exit_is 1 "a rolling certificate committed without its QR code, where no release has an index" "is committed and the QR code of the rolling repository's page" \
	build_site "$work/site-refused" --fdroid-rolling-index newest --fdroid-rolling-qr "$work/no-qr.svg"
[ ! -e "$work/site-refused" ] || fail "a refused build left a site"
# With no certificate there is no QR code to ask for: the repository is left out (above).
# --no-fdroid has no rolling repository, and none is asked for beside it.
rm -rf "$work/site-nofdroid"
"$site_sh" --out "$work/site-nofdroid" --no-apt --no-docs --no-fdroid >"$work/site-nofdroid.out" 2>&1 || { cat "$work/site-nofdroid.out" >&2; fail "a build with --no-fdroid failed"; }
[ ! -e "$work/site-nofdroid/fdroid" ] || fail "--no-fdroid built an fdroid directory"
! grep -qi 'rolling' "$work/site-nofdroid.out" || fail "--no-fdroid says something of the rolling repository"
! grep -qF 'href="https://massimo.metaworx.ch/fdroid/"' "$work/site-nofdroid/index.html" || fail "--no-fdroid links the F-Droid page"
for opt in "--fdroid-rolling $rolling_repo" "--fdroid-rolling-index $work/rolling-index.tar.gz"; do
	rm -rf "$work/site-nofdroid2"
	# shellcheck disable=SC2086
	exit_is 2 "--no-fdroid with $opt" "usage" "$site_sh" --out "$work/site-nofdroid2" --no-apt --no-docs --no-fdroid $opt
	[ ! -e "$work/site-nofdroid2" ] || fail "--no-fdroid with a rolling option left a site"
done
exit_is 2 "both rolling options" "usage" build_site "$work/site-two" --fdroid-rolling "$rolling_repo" --fdroid-rolling-index "$work/rolling-index.tar.gz"
echo "fdroid rolling site test: the exit statuses: ok"

# 10. The add-on, Massimo Server, in each repository: the numbered one holds it
# where a release carries it and the rolling one where a build does, each with
# its part on the pages, and only its own: a site never names an add-on that
# its repository lacks. The repositories of the sections above hold no add-on.
addon_pkg=ch.metaworx.massimo.server
naddon_pkg=$nightly_pkg.server
# add_addon <stub> <release dir name> <asset> <apk> <release key>
add_addon() {
	local d=$1/releases/$2
	cp "$4" "$d/$3"
	printf '%s  %s\n' "$(sha256sum "$4" | cut -d' ' -f1)" "$3" >>"$d/SHA256SUMS"
	resign "$d" "$5"
}
both=$(new_stub both)
add_build "$both" nightly "$(nightly_apk)"
add_build "$both" devel "$(devel_apk)"
add_addon "$both" release_nightly massimo-server-android-nightly.apk "$(mkapk "$naddon_pkg" "$code_n" 0.19.0-0.dev-100-gaaaaaaaaa rolling)" rolling-release
add_addon "$both" release_devel massimo-server-android-devel.apk "$(mkapk "$naddon_pkg" "$code_d" 0.19.0-0.dev-200-gbbbbbbbbb rolling)" rolling-release
add_numbered "$both"
add_addon "$both" v0.18.0 massimo-server-android.apk "$(mkapk "$addon_pkg" 18000000 0.18.0 numbered)" numbered-release
STUB_DIR=$both "$here/publish.sh" --out "$work/two-num-pub" --cert "$keys/fdroid-numbered.pem" --app-cert "$keys/app-numbered.pem" \
	--release-key "$keys/numbered-release.pem" >"$work/two-num-pub.out"
STUB_DIR=$both "$here/sign.sh" --in "$work/two-num-pub" --out "$work/two-num" --keystore "$keys/fdroid-numbered.p12" --cert "$keys/fdroid-numbered.pem" \
	--app-cert "$keys/app-numbered.pem" --release-key "$keys/numbered-release.pem" >"$work/two-num-sign.out"
STUB_DIR=$both rpublish "$work/two-pub" >"$work/two-pub.out"
STUB_DIR=$both rsign "$work/two-pub" "$work/two-signed" --index-asset "$work/two-rolling-index.tar.gz" >"$work/two-sign.out"
two_num=$work/two-num/fdroid/repo
two_rolling=$work/two-signed/fdroid/repo
[ "$(repo_apks "$two_num")" = "${addon_pkg}_18000000.apk ch.metaworx.massimo_18000000.apk " ] || fail "the numbered repository holds $(repo_apks "$two_num")"
[ "$(repo_apks "$two_rolling")" = "${naddon_pkg}_$code_n.apk ${naddon_pkg}_$code_d.apk ${nightly_pkg}_$code_n.apk ${nightly_pkg}_$code_d.apk " ] ||
	fail "the rolling repository holds $(repo_apks "$two_rolling")"

# build_two <out> <numbered directory> <rolling option> <rolling directory or tarball>
build_two() {
	"$site_sh" --out "$1" --no-apt --no-docs --fdroid "$2" --fdroid-cert "$keys/fdroid-numbered.pem" --fdroid-qr "$qr" \
		--fdroid-rolling-cert "$keys/fdroid-rolling.pem" --fdroid-rolling-qr "$rqr" "$3" "$4"
}
# addon_parts <site> <numbered has the add-on: 0|1> <rolling has it: 0|1>: the
# parts of the pages, in both languages, where the repository has the add-on.
addon_parts() {
	local site=$1 page=$1/fdroid/index.html n=$2 r=$3 land=$1/fdroid/repo/index.html rland=$1/fdroid/rolling/repo/index.html
	[ "$(grep -c '<h3>Massimo Server, ' "$page")" = $((2 * n)) ] || fail "$site: the numbered add-on's part of /fdroid/ is not in $((2 * n)) places"
	[ "$(grep -c '<h3>Massimo Server nightly, ' "$page")" = $((2 * r)) ] || fail "$site: the nightly add-on's part of /fdroid/ is not in $((2 * r)) places"
	[ "$(grep -cF 'massimo-server-android.apk' "$page")" = $((4 * n)) ] || fail "$site: /fdroid/ does not say how to get and check the add-on in each language"
	[ "$(grep -cF 'massimo-server-android-nightly.apk' "$page")" = $((4 * r)) ] ||
		fail "$site: /fdroid/ does not say how to get and check the nightly add-on in each language"
	[ "$(grep -cF 'massimo-server-android.apk' "$land")" = $((2 * n)) ] || fail "$site: the page at the numbered address does not tell of the add-on as its repository does"
	[ "$(grep -cF 'massimo-server-android-nightly.apk' "$rland")" = $((2 * r)) ] ||
		fail "$site: the page at the rolling address does not tell of the add-on as its repository does"
	[ "$(grep -cF '<!-- BEGIN ADDON ' "$page")" = $((n ? 4 : 0)) ] || fail "$site: /fdroid/ keeps the markers of a part it does not have"
	[ "$(grep -cF '<!-- BEGIN NIGHTLY-ADDON ' "$page")" = $((r ? 4 : 0)) ] || fail "$site: /fdroid/ keeps the markers of a nightly part it does not have"
	! grep -qF '{{' "$page" "$land" "$rland" || fail "$site keeps a placeholder"
	python3 -I "$root/packaging/site/site.py" check --no-docs --out "$site" >/dev/null || fail "$site has a dead link"
}
[ "$(grep -c '<!-- BEGIN ADDON ' "$root/packaging/site/fdroid.html")" = 4 ] || fail "the template has not two ADDON blocks in each language"
[ "$(grep -c '<!-- END ADDON ' "$root/packaging/site/fdroid.html")" = 4 ] || fail "the template has not two END ADDON markers in each language"
[ "$(grep -c '<!-- BEGIN NIGHTLY-ADDON ' "$root/packaging/site/fdroid.html")" = 4 ] || fail "the template has not two NIGHTLY-ADDON blocks in each language"
[ "$(grep -c '<!-- END NIGHTLY-ADDON ' "$root/packaging/site/fdroid.html")" = 4 ] || fail "the template has not two END NIGHTLY-ADDON markers in each language"

build_two "$work/site-two-a" "$two_num" --fdroid-rolling "$two_rolling" >"$work/site-two-a.out" 2>&1 || { cat "$work/site-two-a.out" >&2; fail "the site with both add-ons was not built"; }
has_rolling "$work/site-two-a" "$work/site-two-a.out"
rolling_is "$two_rolling" "$work/site-two-a"
addon_parts "$work/site-two-a" 1 1
build_two "$work/site-two-b" "$two_num" --fdroid-rolling-index "$work/two-rolling-index.tar.gz" >"$work/site-two-b.out" 2>&1 || {
	cat "$work/site-two-b.out" >&2
	fail "the site was not built from the rolling index of two packages"
}
has_rolling "$work/site-two-b" "$work/site-two-b.out"
diff -r "$work/site-two-a" "$work/site-two-b" >/dev/null || fail "the site from the tarball of two packages is not the site from the directory"
# Each repository's add-on is its own: one with it and one without.
build_two "$work/site-num-only" "$two_num" --fdroid-rolling "$rolling_repo" >"$work/site-num-only.out" 2>&1 || { cat "$work/site-num-only.out" >&2; fail "the site with the add-on in the numbered repository alone was not built"; }
has_rolling "$work/site-num-only" "$work/site-num-only.out"
addon_parts "$work/site-num-only" 1 0
build_two "$work/site-rol-only" "$num_repo" --fdroid-rolling "$two_rolling" >"$work/site-rol-only.out" 2>&1 || { cat "$work/site-rol-only.out" >&2; fail "the site with the add-on in the rolling repository alone was not built"; }
has_rolling "$work/site-rol-only" "$work/site-rol-only.out"
addon_parts "$work/site-rol-only" 0 1
# The numbered site alone with the add-on, and no rolling repository.
"$site_sh" --out "$work/site-num-alone" --no-apt --no-docs --fdroid "$two_num" --fdroid-cert "$keys/fdroid-numbered.pem" --fdroid-qr "$qr" \
	>"$work/site-num-alone.out" 2>&1 || { cat "$work/site-num-alone.out" >&2; fail "the numbered site with the add-on was not built"; }
[ "$(grep -c '<h3>Massimo Server, ' "$work/site-num-alone/fdroid/index.html")" = 2 ] || fail "the numbered site with the add-on has not its part in both languages"
! grep -qi 'rolling' "$work/site-num-alone/fdroid/index.html" || fail "the numbered site with the add-on says something of the rolling repository"
echo "fdroid rolling site test: the add-on's parts follow each repository: ok"

# A fault of the rolling add-on leaves the rolling repository out, as one of its app does.
two_left_out() { # <what> <message the warning gives> <build.sh options after the numbered repository>
	local what=$1 message=$2
	shift 2
	rm -rf "$work/site-lo"
	build_two "$work/site-lo" "$num_repo" "$@" >"$work/site-lo.out" 2>&1 || {
		cat "$work/site-lo.out" >&2
		fail "$what failed the build, which a fault of the rolling repository must not"
	}
	grep -q "^::warning::build.sh: the site has no rolling F-Droid repository: .*$message" "$work/site-lo.out" || {
		cat "$work/site-lo.out" >&2
		fail "$what was not left out with '$message'"
	}
	diff -r "$work/site-numbered" "$work/site-lo" >/dev/null || fail "$what: the site is not the numbered site as it is without the rolling flags"
}
naddon_name=${naddon_pkg}_$code_d.apk
edit_asset "$work/two-rolling-index.tar.gz" "$work/two-short.tar.gz" "sed -i '/^$naddon_name/d' fdroid/apks.tsv"
two_left_out "a rolling index whose list lacks the add-on" "which apks.tsv does not" --fdroid-rolling-index "$work/two-short.tar.gz"
edit_asset "$work/two-rolling-index.tar.gz" "$work/two-swapped.tar.gz" "cp fdroid/repo/${naddon_pkg}_$code_n.apk fdroid/repo/$naddon_name"
two_left_out "a rolling add-on that is not the one the signed index names" "is not the APK the signed index names" --fdroid-rolling-index "$work/two-swapped.tar.gz"
repo_copy "$work/two-dir" "$two_rolling"
python3 -I - "$work/two-dir" <<'PY'
import json
import sys

repo = sys.argv[1]
v1 = json.load(open(repo + "/index-v1.json"))
v1["apps"] = [a for a in v1["apps"] if not a["packageName"].endswith(".server")]
open(repo + "/index-v1.json", "w").write(json.dumps(v1))
PY
sign_jar "$work/two-dir" index-v1 fdroid-rolling fdroid-rolling
two_left_out "an index-v1 without the rolling add-on" "does not list the packages $nightly_pkg and $naddon_pkg" --fdroid-rolling "$work/two-dir"
repo_copy "$work/two-dir" "$two_rolling"
rm "$work/two-dir/$naddon_name"
two_left_out "a rolling add-on the signed index lists that the directory lacks" "which the F-Droid repository does not hold" --fdroid-rolling "$work/two-dir"
echo "fdroid rolling site test: what leaves a repository with an add-on out: ok"

echo "fdroid rolling site test: ok"
