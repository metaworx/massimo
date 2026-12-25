#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
#
# The ROLLING F-Droid repository made and signed with throwaway keys from the
# two rolling releases of a gh of the test's own, and checked (`make
# fdroid-rolling-test`; AP MobileApp v2.0, Block 24): which builds the
# repository holds, from a table of versionCodes (choose-rolling.sh); the
# repository publish.sh --kind rolling makes from small APKs made and signed
# here, the nightly alone, with a devel build above it, equal to it, below it,
# and a devel build alone; what publish.sh refuses (an APK of the numbered app's
# key, of another package, a sum that SHA256SUMS does not name, a SHA256SUMS the
# rolling key did not sign, the numbered repository's keys); the signed result
# read back, the nightly as the suggested version and the devel build above it
# as an unstable one, the APKs inside the index tarball and its list; what
# sign.sh --kind rolling refuses as TAMPER (each a failure: a keystore of
# another key, above all the numbered repository's, a certificate issued again
# over its key, an APK of the wrong signer or package, a name, a sum or a
# version that is not the APK's, a list that is not the rule's, an index that
# suggests another version or carries a field no run makes, an object that
# holds a key twice, a link, a stale index, an index that is not the
# releases' with no release file newer than it) and what it only warns of as
# DRIFT (the releases have moved on since the index was made, as a release
# file newer than it shows, or as a release replaced file by file while it is
# read, which is read again after a wait: nothing signed, exit status 0); and
# the keystore's password reaching no program but the three that open
# the keystore. test.sh is the numbered repository's, which `--kind numbered`,
# the default, still makes the same. The builds of sections 6 to 12 carry the
# app alone; section 14 adds the add-on, Massimo Server nightly, a second
# package of the repository. No key of the project's is used.
#
# Needs what test.sh needs (see its head): a JDK 17 or later, the Android SDK's
# build-tools 36.0.0 and a platform's android.jar, openssl, jq, python3, and
# fdroidserver from requirements.txt in a virtual environment of the test's
# own (the network), or FDROID_VENV, one that has it already.
set -euo pipefail

root=$(cd "$(dirname "$0")/../.." && pwd)
here=$root/packaging/fdroid
work=$(mktemp -d)
# FDROID_TEST_KEEP=1 keeps the temporary directory, to read what a failure left.
trap '[ -n "${FDROID_TEST_KEEP:-}" ] && echo "fdroid rolling test: $work kept" || rm -rf "${work:?}"' EXIT

fail() {
	echo "FAIL: $*" >&2
	exit 1
}

# 1. What the test runs on.
unset FDROID_RACE_WAIT
if [ -n "${JAVA_HOME:-}" ]; then
	PATH=$JAVA_HOME/bin:$PATH
fi
: "${ANDROID_HOME:=$HOME/Android/Sdk}"
export ANDROID_HOME
export BUILD_TOOLS=${BUILD_TOOLS:-$ANDROID_HOME/build-tools/36.0.0}
bt=$BUILD_TOOLS
android_jar=${ANDROID_JAR:-$(find "$ANDROID_HOME/platforms" -name android.jar 2>/dev/null | sort -V | tail -n 1)}
for tool in keytool jarsigner jar openssl jq python3 "$bt/aapt2" "$bt/apksigner"; do
	command -v "$tool" >/dev/null || fail "$tool is not installed (packaging/fdroid/test-rolling.sh, the head of the file)"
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

# 2. Throwaway keys: the rolling app key (the nightly APK's signer, which the
# test passes as the certificate in place of rolling-cert.pem), the numbered
# app key, the rolling repository's key, the numbered repository's key and
# another rolling repository key (the foreign ones), and two Ed25519 release
# keys, the rolling one that signs the rolling releases' SHA256SUMS and the
# numbered one, which does not.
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
app_sum=$(cert_sha "$keys/app-rolling.pem")
fdroid_sum=$(cert_sha "$keys/fdroid-rolling.pem")
export APP_SUM=$app_sum
[ "$fdroid_sum" != "$(cert_sha "$keys/fdroid-numbered.pem")" ] || fail "the numbered repository key is the rolling one"
[ "$fdroid_sum" != "$(cert_sha "$keys/fdroid-other.pem")" ] || fail "the other repository key is the rolling one"
nightly_pkg=ch.metaworx.massimo.nightly

# 3. Which builds the repository holds: the table of versionCodes. Each row is
# the nightly's and the devel's versionCode, or none, then what is kept.
choose() { "$here/choose-rolling.sh" "$@" | tr ' ' ':' | tr '\n' ' ' | sed 's/ $//'; }
table() { # "<nightly> <devel> | <kept>"
	local args=${1%% | *} want=${1##* | } got
	# shellcheck disable=SC2086
	got=$(choose $args)
	[ "$got" = "$want" ] || fail "the versionCodes $args give '$got', not '$want'"
}
# the devel build above the nightly's: both, the devel one as an unstable update
table "18000100 18000200 | nightly:suggested devel:unstable"
# the nightly alone
table "18000100 none | nightly:suggested"
# equal is the one commit: the nightly's APK alone
table "18000100 18000100 | nightly:suggested"
# lower is an older build, left out
table "18000200 18000100 | nightly:suggested"
# no nightly: the devel build alone, and nothing is suggested
table "none 18000200 | devel:alone"
table "none none | "
# numbers, not text: 99 is below 100, though it sorts above it; and 0100 is 100
table "100 99 | nightly:suggested"
table "99 100 | nightly:suggested devel:unstable"
table "0100 99 | nightly:suggested"
table "0100 0100 | nightly:suggested"
for bad in "abc 1" "1 -2" "1.5 2" "1 2 3" "1" ""; do
	# shellcheck disable=SC2086
	[ "$("$here/choose-rolling.sh" $bad >/dev/null 2>&1; echo $?)" = 2 ] || fail "choose-rolling.sh $bad does not exit 2"
done
echo "fdroid rolling test: the table of versionCodes: ok"

# 4. APKs made and signed here: a manifest linked by aapt2 against a
# platform's android.jar, signed by app-sign.sh as the release workflow signs
# the nightly app.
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
    <application android:label="Massimo nightly" />
</manifest>
EOF
	"$bt/aapt2" link --manifest "$apkdir/AndroidManifest.xml" -I "$android_jar" -o "$apkdir/unsigned.apk"
	"$root/packaging/app-sign.sh" apk "$apkdir/unsigned.apk" "$out" "$keys/app-$signer.p12" "$([ "$signer" = rolling ] && echo rolling || echo massimo)" \
		"$keys/app-$signer.pem" >/dev/null
	rm -f "$apkdir/unsigned.apk"
	echo "$out"
}
# The builds as app-version.sh counts and names them: the versionCode and
# versionName are functions of the commit.
nightly_apk() { mkapk "$nightly_pkg" "${1:-18000100}" "${2:-0.19.0-0.dev-100-gaaaaaaaaa}" "${3:-rolling}"; }
devel_apk() { mkapk "$nightly_pkg" "${1:-18000200}" "${2:-0.19.0-0.dev-200-gbbbbbbbbb}" "${3:-rolling}"; }

# 5. A gh of the test's own: the releases of $STUB_DIR, one directory a release
# holding the files it has as assets (a file .draft makes it a draft; the tags
# are in the file tags, since a tag holds a slash). It answers what the scripts
# ask: the list of releases, through the jq filter they pass (so that the
# filter is the scripts' own), and the download of assets.
mkdir "$work/bin"
cat >"$work/bin/gh" <<'GH'
#!/usr/bin/env bash
# gh for the F-Droid checks: the releases of $STUB_DIR, or of the directory the
# file $STUB_SWITCH names once it is there (the sleep stand-in writes it: the
# releases change while a script waits, as they do under a second `rolling` job).
set -euo pipefail
printf '%s\n' "$*" >>"$STUB_LOG"
if [ -s "${STUB_SWITCH:-/nonexistent}" ]; then
	STUB_DIR=$(cat "$STUB_SWITCH")
fi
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
		# an asset's id is its file's inode and time: a file made again is another asset
		assets=$(cd "$d" && for n in *; do
			printf '%s\t%s\t%s\n' "$n" "$(date -u -d "@$(stat -c %Y "$n")" +%Y-%m-%dT%H:%M:%SZ)" "$(stat -c '%i %y' "$n")"
		done | jq -R --arg base "https://github.com/$repo/releases/download/$t" \
			'split("\t") | {name: .[0], id: .[2], created_at: .[1], updated_at: .[1], browser_download_url: ($base + "/" + .[0])}' | jq -s '.')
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
# A sleep of the test's own: no wait, the call noted, and the releases gh serves
# changed to the directory in $STUB_AFTER_SLEEP where that is set. sign.sh waits
# before it reads the rolling releases again (FDROID_RACE_WAIT, 60 s).
cat >"$work/bin/sleep" <<'SLEEP'
#!/usr/bin/env bash
printf '%s\n' "$*" >>"$SLEEP_LOG"
if [ -n "${STUB_AFTER_SLEEP:-}" ]; then
	printf '%s\n' "$STUB_AFTER_SLEEP" >"$STUB_SWITCH"
fi
SLEEP
chmod +x "$work/bin/sleep"
export PATH=$work/bin:$PATH STUB_LOG=$work/gh.log SLEEP_LOG=$work/sleep.log STUB_SWITCH=$work/stub-switch
: >"$STUB_LOG"
: >"$SLEEP_LOG"

new_stub() { # <name>: an empty set of releases
	mkdir -p "$work/stub-$1/releases"
	: >"$work/stub-$1/tags"
	echo "$work/stub-$1"
}
# resign <release directory> [<release key>]: the signature of the directory's
# SHA256SUMS, base64 as release.yml writes it.
resign() {
	openssl pkeyutl -sign -inkey "$keys/${2:-rolling-release}.key" -rawin -in "$1/SHA256SUMS" | base64 -w0 >"$1/SHA256SUMS.sig"
	echo >>"$1/SHA256SUMS.sig"
}
# add_build <stub> <flavour> [<apk> [<release key> [<the sum SHA256SUMS names>]]]:
# the rolling release of a flavour, release/<flavour>: the APK as
# massimo-android-<flavour>.apk, a SHA256SUMS that names it after the
# build's other files, and the signature of a release key, base64 as release.yml
# writes it. Without an APK, a build that made none.
add_build() {
	local stub=$1 flavour=$2 apk=${3:-} key=${4:-rolling-release} named=${5:-} d
	d=$stub/releases/release_$flavour
	rm -rf "$d"
	mkdir -p "$d"
	grep -qxF "release/$flavour" "$stub/tags" || echo "release/$flavour" >>"$stub/tags"
	printf '%s  massimo_0.19.0_linux_amd64.tar.gz\n' "$(printf '%s' "$flavour" | sha256sum | cut -d' ' -f1)" >"$d/SHA256SUMS"
	if [ -n "$apk" ]; then
		cp "$apk" "$d/massimo-android-$flavour.apk"
		printf '%s  massimo-android-%s.apk\n' "${named:-$(sha256sum "$apk" | cut -d' ' -f1)}" "$flavour" >>"$d/SHA256SUMS"
	fi
	resign "$d" "$key"
	# The files are two hours old, older than any index made in this run, unless the
	# build is `fresh_build`'s: a build that came after the index was made.
	[ -n "${FRESH:-}" ] || touch -d '2 hours ago' "$d"/*
}
fresh_build() { FRESH=1 add_build "$@"; }
# a numbered release too, which the rolling repository must not take
add_numbered() { # <stub>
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
nothing() { [ ! -e "$1" ] || fail "a refused run left $1"; }
# facts_of <repo>: what the index says of the builds, in one line.
facts_of() {
	python3 -I - "$1" <<'PY'
import json
import sys

repo = sys.argv[1]
v2 = json.load(open(repo + "/index-v2.json"))
assert list(v2["packages"]) == ["ch.metaworx.massimo.nightly"], list(v2["packages"])
versions = sorted(v2["packages"]["ch.metaworx.massimo.nightly"]["versions"].values(), key=lambda v: v["manifest"]["versionCode"])
codes = ",".join(str(v["manifest"]["versionCode"]) for v in versions)
beta = ",".join(str(v["manifest"]["versionCode"]) for v in versions if v.get("releaseChannels") == ["Beta"])
v1 = json.load(open(repo + "/index-v1.json"))
app = v1["apps"][0]
print("codes=%s beta=%s suggested=%s name=%s" % (codes, beta or "-", app.get("suggestedVersionCode"), app.get("suggestedVersionName", "-")))
PY
}

# 6. The two rolling releases and what publish.sh makes of them: the nightly,
# and a devel build above it. A numbered release stands beside them, a draft
# of a third, and a release of another name, none of which is taken.
good=$(new_stub good)
add_build "$good" nightly "$(nightly_apk)"
add_build "$good" devel "$(devel_apk)"
add_numbered "$good"
export STUB_DIR=$good
pub=$work/pub
: >"$STUB_LOG"
rpublish "$pub" >"$work/publish.out"
cat "$work/publish.out"
if grep -E '^release download ' "$STUB_LOG" | grep -Ev '^release download release/(nightly|devel) '; then
	fail "publish.sh took a release that is no rolling build"
fi
code_n=18000100
code_d=18000200
want_apks="${nightly_pkg}_$code_d.apk ${nightly_pkg}_$code_n.apk"
[ "$(cut -f1 "$pub/apks.tsv" | sort | tr '\n' ' ' | sed 's/ $//')" = "$(echo "$want_apks" | tr ' ' '\n' | sort | tr '\n' ' ' | sed 's/ $//')" ] ||
	fail "apks.tsv lists $(cut -f1 "$pub/apks.tsv" | tr '\n' ' ')not $want_apks"
while IFS=$'\t' read -r path sum what; do
	[ "$(sha256sum "$pub/repo/$path" | cut -d' ' -f1)" = "$sum" ] || fail "apks.tsv: $path is not the file with the sum $sum"
	case "$path" in
	*_"$code_n".apk) [ "$what" = nightly ] || fail "apks.tsv: $path is the $what, not the nightly" ;;
	*) [ "$what" = devel ] || fail "apks.tsv: $path is the $what, not the devel build" ;;
	esac
done <"$pub/apks.tsv"
for f in entry.json index-v1.json index-v2.json icons/icon.png; do
	[ -s "$pub/repo/$f" ] || fail "publish.sh wrote no repo/$f"
done
for f in index.xml index_unsigned.jar index.jar index.html status diff entry.jar index-v1.jar; do
	[ ! -e "$pub/repo/$f" ] || fail "publish.sh left repo/$f"
done
[ "$(facts_of "$pub/repo")" = "codes=$code_n,$code_d beta=$code_d suggested=$code_n name=0.19.0-0.dev-100-gaaaaaaaaa" ] ||
	fail "the index says $(facts_of "$pub/repo"), not the nightly suggested and the devel build above it as Beta"
# The repository's name, address and the nightly app's own texts, as they are kept.
python3 -I - "$pub/repo" "$here/rolling/metadata/android" <<'PY' || fail "the index is not the nightly app's (above)"
import json
import sys

repo, texts = sys.argv[1], sys.argv[2]
v2 = json.load(open(repo + "/index-v2.json"))
assert v2["repo"]["address"] == "https://massimo.metaworx.ch/fdroid/rolling/repo", v2["repo"]
assert v2["repo"]["name"]["en-US"] == "Massimo rolling", v2["repo"]["name"]
meta = v2["packages"]["ch.metaworx.massimo.nightly"]["metadata"]
assert meta["license"] == "AGPL-3.0-or-later", meta
for locale in ("en-US", "de-DE"):
    for key, name in (("name", "title"), ("summary", "short_description"), ("description", "full_description")):
        want = open("%s/%s/%s.txt" % (texts, locale, name), encoding="utf-8").read()
        assert meta[key][locale] == (want.strip() if key != "description" else want), (locale, key, meta[key][locale])
assert meta["name"]["en-US"] == "Massimo nightly", meta["name"]
v1 = json.load(open(repo + "/index-v1.json"))
assert v1["requests"] == {"install": [], "uninstall": []}, v1["requests"]
PY
echo "fdroid rolling test: the repository publish.sh makes: ok"

# 6b. The builds of one repository in each combination: the nightly alone, a
# devel build above it (above), equal to it (the one commit: the nightly's
# APK), below it (left out), and a devel build with no nightly (alone, and
# nothing is suggested). Each run is the rule's, and the index shows it.
variant() { # <name> <nightly apk|-> <devel apk|-> <the builds the list holds> <facts>
	local stub
	stub=$(new_stub "$1")
	[ "$2" = - ] || add_build "$stub" nightly "$2"
	[ "$3" = - ] || add_build "$stub" devel "$3"
	STUB_DIR=$stub rpublish "$work/v-$1" >"$work/v-$1.out"
	[ "$(cut -f3 "$work/v-$1/apks.tsv" | sort | tr '\n' ' ')" = "$4 " ] || fail "the variant $1: the list holds $(cut -f3 "$work/v-$1/apks.tsv" | sort | tr '\n' ' ')not $4"
	[ "$(facts_of "$work/v-$1/repo")" = "$5" ] || fail "the variant $1: the index says $(facts_of "$work/v-$1/repo"), not $5"
}
variant nightly-alone "$(nightly_apk)" - nightly "codes=$code_n beta=- suggested=$code_n name=0.19.0-0.dev-100-gaaaaaaaaa"
variant devel-equal "$(nightly_apk)" "$(devel_apk "$code_n" 0.19.0-0.dev-100-gccccccccc)" nightly \
	"codes=$code_n beta=- suggested=$code_n name=0.19.0-0.dev-100-gaaaaaaaaa"
grep -q 'devel (versionCode 18000100) is left out' "$work/v-devel-equal.out" || fail "publish.sh said nothing of the devel build it left out (equal)"
# the one APK is the nightly's, not the devel build's of the same versionCode
[ "$(cut -f2 "$work/v-devel-equal/apks.tsv")" = "$(sha256sum "$(nightly_apk)" | cut -d' ' -f1)" ] || fail "the APK of an equal devel build is not the nightly's"
variant devel-lower "$(devel_apk 18000200 0.19.0-0.dev-200-gbbbbbbbbb)" "$(devel_apk 18000050 0.19.0-0.dev-50-gdddddddd)" nightly \
	"codes=18000200 beta=- suggested=18000200 name=0.19.0-0.dev-200-gbbbbbbbbb"
# no nightly APK: the devel build alone, no suggested version. The index names
# the newest version to a client and marks nothing as unstable, as the numbered
# repository does while it holds no stable release.
variant devel-alone - "$(devel_apk)" devel "codes=$code_d beta=- suggested=$code_d name=-"
grep -q 'suggested version none' "$work/v-devel-alone.out" || fail "publish.sh did not say that no version is suggested"
# a release of a build that made no APK, a release without its signature and
# a draft are passed over: the build is not there
stub=$(new_stub passedover)
add_build "$stub" nightly
add_build "$stub" devel "$(devel_apk)"
STUB_DIR=$stub rpublish "$work/v-passedover" >/dev/null
[ "$(facts_of "$work/v-passedover/repo")" = "codes=$code_d beta=- suggested=$code_d name=-" ] || fail "a nightly release without an APK was not passed over"
stub=$(new_stub nosig)
add_build "$stub" nightly "$(nightly_apk)"
rm "$stub/releases/release_nightly/SHA256SUMS.sig"
add_build "$stub" devel "$(devel_apk)"
STUB_DIR=$stub rpublish "$work/v-nosig" >/dev/null
[ "$(facts_of "$work/v-nosig/repo")" = "codes=$code_d beta=- suggested=$code_d name=-" ] || fail "a nightly release without its signature was not passed over"
stub=$(new_stub draft)
add_build "$stub" nightly "$(nightly_apk)"
touch "$stub/releases/release_nightly/.draft"
add_build "$stub" devel "$(devel_apk)"
STUB_DIR=$stub rpublish "$work/v-draft" >/dev/null
[ "$(facts_of "$work/v-draft/repo")" = "codes=$code_d beta=- suggested=$code_d name=-" ] || fail "a draft nightly release was taken"
echo "fdroid rolling test: the version rule: ok"

# 7. What publish.sh refuses, each with its own reason, and nothing left
# behind: an APK of the numbered app's key, of the numbered app's package, of
# another package, a sum that SHA256SUMS does not name, a SHA256SUMS of the
# numbered release key, no APK at all, the other repository's keys and
# certificates. A bad APK fails the run even where the rule would leave it out.
bad=$(new_stub signer)
add_build "$bad" nightly "$(mkapk "$nightly_pkg" $code_n 0.19.0-0.dev-100-gaaaaaaaaa numbered)"
STUB_DIR=$bad refuses "an APK signed by the numbered app's key" "is signed by the certificate" rpublish "$work/r1"
nothing "$work/r1"
bad=$(new_stub package)
add_build "$bad" nightly "$(mkapk ch.metaworx.massimo $code_n 0.19.0-0.dev-100-gaaaaaaaaa rolling)"
STUB_DIR=$bad refuses "an APK of the numbered app's package" "is the package ch.metaworx.massimo, not $nightly_pkg" rpublish "$work/r2"
nothing "$work/r2"
bad=$(new_stub otherpackage)
add_build "$bad" nightly "$(mkapk ch.example.other $code_n 0.19.0-0.dev-100-gaaaaaaaaa rolling)"
STUB_DIR=$bad refuses "an APK of another package" "is the package ch.example.other" rpublish "$work/r3"
nothing "$work/r3"
bad=$(new_stub sum)
add_build "$bad" nightly "$(nightly_apk)" rolling-release "$(printf 'another file' | sha256sum | cut -d' ' -f1)"
STUB_DIR=$bad refuses "an APK that SHA256SUMS does not name by its sum" "SHA256SUMS names" rpublish "$work/r4"
nothing "$work/r4"
bad=$(new_stub foreignkey)
add_build "$bad" nightly "$(nightly_apk)" numbered-release
STUB_DIR=$bad refuses "a SHA256SUMS signed by the numbered release key" "not the release key's" rpublish "$work/r5"
nothing "$work/r5"
bad=$(new_stub baddevel)
add_build "$bad" nightly "$(nightly_apk)"
add_build "$bad" devel "$(devel_apk 18000050 0.19.0-0.dev-50-gdddddddd numbered)"
STUB_DIR=$bad refuses "a devel build of the numbered app's key that the rule would leave out" "is signed by the certificate" rpublish "$work/r6"
nothing "$work/r6"
bad=$(new_stub twice)
add_build "$bad" nightly "$(nightly_apk)"
printf '%s  massimo-android-nightly.apk\n' "$(printf 'another' | sha256sum | cut -d' ' -f1)" >>"$bad/releases/release_nightly/SHA256SUMS"
resign "$bad/releases/release_nightly"
STUB_DIR=$bad refuses "a SHA256SUMS that names the APK twice" "exactly once" rpublish "$work/r7"
bad=$(new_stub none)
add_numbered "$bad"
STUB_DIR=$bad refuses "a repository of no rolling APK" "carries a rolling APK" rpublish "$work/r8"
STUB_DIR=$good refuses "an output directory that holds a repository" "holds a repository already" rpublish "$pub"
STUB_FAIL=1 refuses "a listing that fails" "are not listed" rpublish "$work/r9"
# The numbered repository's keys are the other kind's: the repository's
# certificate, the app's and the release key, as committed.
STUB_DIR=$good refuses "the numbered repository's certificate" "must not use" rpublish "$work/r10" --cert "$root/app/android/signing/fdroid-cert.pem"
STUB_DIR=$good refuses "the numbered app's certificate" "must not use" rpublish "$work/r11" --app-cert "$root/app/android/signing/app-cert.pem"
STUB_DIR=$good refuses "the numbered release key" "must not use" rpublish "$work/r12" --release-key "$root/internal/update/release-key.pem"
nothing "$work/r10"
refuses "a certificate that is no RSA key's" "RSA key" rpublish "$work/r13" --cert "$keys/rolling-release.pem"
refuses "an unknown kind" "is not numbered or rolling" "$here/publish.sh" --kind weekly --out "$work/r14"
for s in publish sign; do
	[ "$("$here/$s.sh" --help >/dev/null 2>&1; echo $?)" = 2 ] || fail "$s.sh --help does not exit 2"
done
echo "fdroid rolling test: what publish.sh refuses: ok"

# 8. Signing. The first job's repository, checked again and signed; the key of
# the keystore is the certificate given, and the result reads back. The APKs
# are inside the index tarball, with the list the site checks.
digest() { (cd "$1" && find . -type f | sort | xargs sha256sum); }
before=$(digest "$pub")
signed=$work/signed
asset=$work/massimo-fdroid-rolling-index.tar.gz
rsign "$pub" "$signed" --index-asset "$asset" >"$work/sign.out"
cat "$work/sign.out"
[ "$(digest "$pub")" = "$before" ] || fail "sign.sh changed what it was given"
! grep -qF "$FDROID_KS_PASS" "$work/sign.out" || fail "sign.sh printed the keystore's password"
want_files=$(printf '%s\n' fdroid/apks.tsv fdroid/repo/entry.jar fdroid/repo/entry.json fdroid/repo/icons/icon.png \
	fdroid/repo/index-v1.jar fdroid/repo/index-v1.json fdroid/repo/index-v2.json \
	"fdroid/repo/${nightly_pkg}_$code_n.apk" "fdroid/repo/${nightly_pkg}_$code_d.apk" | sort)
[ "$(cd "$signed" && find . -type f | sed 's#^\./##' | sort)" = "$want_files" ] ||
	fail "sign.sh wrote $(cd "$signed" && find . -type f | sort | tr '\n' ' ')not $(echo "$want_files" | tr '\n' ' ')"
# the list: path and SHA-256, no address
while IFS=$'\t' read -r -a fields; do
	[ "${#fields[@]}" = 2 ] || fail "the signed list has a line of ${#fields[@]} fields: ${fields[*]}"
	[ "$(sha256sum "$signed/fdroid/repo/${fields[0]}" | cut -d' ' -f1)" = "${fields[1]}" ] || fail "the signed list: ${fields[0]} is not the file with the sum ${fields[1]}"
done <"$signed/fdroid/apks.tsv"
[ "$(wc -l <"$signed/fdroid/apks.tsv")" = 2 ] || fail "the signed list does not hold two APKs"
! grep -q 'https\?://' "$signed/fdroid/apks.tsv" || fail "the signed list names an address"

# jarsigner holds a SHA1 signature of a jar to be disabled, which index-v1.jar
# has by design, and exits 0 either way: its line is the verdict, with that one
# rule lifted.
printf 'jdk.jar.disabledAlgorithms=MD2, MD5, RSA keySize < 1024, DSA keySize < 1024\n' >"$work/jar.security"
jar_verified() { # <jar>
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
	[ "$(jar_signer "$repo_signed/$j.jar")" = "$fdroid_sum" ] || fail "$j.jar is not signed by the rolling repository's certificate"
	[ "$(jar_signer "$repo_signed/$j.jar")" != "$(cert_sha "$keys/fdroid-numbered.pem")" ] || fail "$j.jar is signed by the numbered repository's key"
	cmp -s <(python3 -I -c 'import sys, zipfile; sys.stdout.buffer.write(zipfile.ZipFile(sys.argv[1]).read(sys.argv[2]))' "$repo_signed/$j.jar" "$j.json") \
		"$repo_signed/$j.json" || fail "$j.jar does not hold $j.json"
done
report=$("$bt/apksigner" verify --min-sdk-version 23 --max-sdk-version 24 --verbose --print-certs "$repo_signed/entry.jar")
grep -qx 'Verified using v1 scheme (JAR signing): true' <<<"$report" || fail "entry.jar has no valid JAR signature"
grep -qx "Signer #1 certificate SHA-256 digest: $fdroid_sum" <<<"$report" || fail "entry.jar's signer is not the rolling repository's certificate"
# the signed index is the one the checks of Block 23 accept, for the nightly app
versions_file=$work/versions-pub.tsv
: >"$versions_file"
while IFS=$'\t' read -r path _; do
	line=$("$bt/aapt2" dump badging "$pub/repo/$path" | sed -n "/^package: /{s/^package: name='[^']*' versionCode='\([0-9]*\)' versionName='\([^']*\)'.*/\1\t\2/p;q;}")
	printf '%s\t%s\n' "$path" "$line" >>"$versions_file"
done <"$pub/apks.tsv"
python3 -I "$here/check-index.py" --kind rolling --repo "$repo_signed" --apks "$pub/apks.tsv" --versions "$versions_file" \
	--suggested "$code_n" --signer "$app_sum" --address https://massimo.metaworx.ch/fdroid/rolling/repo ||
	fail "check-index.py refuses the signed rolling index"
python3 -I "$here/check-index.py" --package "$nightly_pkg" --repo "$repo_signed" --apks "$pub/apks.tsv" --versions "$versions_file" \
	--suggested "$code_n" --signer "$app_sum" --address https://massimo.metaworx.ch/fdroid/rolling/repo ||
	fail "check-index.py --package refuses the signed rolling index"
# ... and not the numbered repository's: another package, another address
if python3 -I "$here/check-index.py" --repo "$repo_signed" --apks "$pub/apks.tsv" --versions "$versions_file" \
	--suggested "$code_n" --signer "$app_sum" --address https://massimo.metaworx.ch/fdroid/repo >/dev/null 2>&1; then
	fail "check-index.py takes the rolling index as the numbered repository's"
fi
[ "$(facts_of "$repo_signed")" = "codes=$code_n,$code_d beta=$code_d suggested=$code_n name=0.19.0-0.dev-100-gaaaaaaaaa" ] ||
	fail "the signed index says $(facts_of "$repo_signed")"
# The tarball: the signed repository with its APKs, and the list.
mkdir "$work/asset"
tar -C "$work/asset" -xzf "$asset"
[ "$(cd "$work/asset" && find . -type f | sed 's#^\./##' | sort)" = "$want_files" ] ||
	fail "the index tarball holds $(cd "$work/asset" && find . -type f | sort | tr '\n' ' ')not $(echo "$want_files" | tr '\n' ' ')"
diff -r "$work/asset/fdroid" "$signed/fdroid" >/dev/null || fail "the index tarball is not the signed repository"
echo "fdroid rolling test: the signed repository reads back, and the tarball holds the APKs: ok"

# 9. What sign.sh refuses as TAMPER: an exit status other than 0 and nothing
# written. Each for its own reason. First the keys: a keystore whose key is
# not the committed certificate's signs nothing, whatever it is: the other
# rolling key, and above all the numbered repository's.
sign_refused() { # <what> <message> <in> [<sign.sh options>]
	local what=$1 message=$2 in=$3
	shift 3
	refuses "$what" "$message" rsign "$in" "$work/refused-out" --index-asset "$work/refused.tar.gz" "$@"
	nothing "$work/refused-out"
	nothing "$work/refused.tar.gz"
}
sign_refused "a keystore of another rolling key" "nothing signed" "$pub" --keystore "$keys/fdroid-other.p12"
sign_refused "the numbered repository's keystore (cross-key)" "nothing signed" "$pub" --keystore "$keys/fdroid-numbered.p12" --alias fdroid
sign_refused "the numbered repository's keystore with the rolling alias" "is not read from" "$pub" --keystore "$keys/fdroid-numbered.p12"
# the numbered repository's key, with a certificate that is not its own
sign_refused "the numbered repository's key as the rolling one" "nothing signed" "$pub" --keystore "$keys/fdroid-numbered.p12" --alias fdroid \
	--cert "$keys/fdroid-other.pem"
sign_refused "the committed certificate of the numbered repository" "must not use" "$pub" --cert "$root/app/android/signing/fdroid-cert.pem"
sign_refused "the committed certificate of the numbered app" "must not use" "$pub" --app-cert "$root/app/android/signing/app-cert.pem"
sign_refused "the committed release key of the numbered releases" "must not use" "$pub" --release-key "$root/internal/update/release-key.pem"
# The other kind's key by its public key too: a certificate issued again over the
# numbered repository's private key (or the numbered app's) has a digest of its
# own and the key of the other kind. The other kind's committed files are the
# scripts' own tree's, so the scripts are copied beside a tree whose committed
# numbered certificates are the throwaway ones.
tree=$work/tree
mkdir -p "$tree/packaging" "$tree/app/android/signing" "$tree/internal/update"
cp -R "$here" "$tree/packaging/fdroid"
cp "$keys/fdroid-numbered.pem" "$tree/app/android/signing/fdroid-cert.pem"
cp "$keys/app-numbered.pem" "$tree/app/android/signing/app-cert.pem"
cp "$keys/numbered-release.pem" "$tree/internal/update/release-key.pem"
spki_sha() { openssl x509 -in "$1" -pubkey -noout | openssl pkey -pubin -outform DER | sha256sum | cut -d' ' -f1; }
reissue() { # <keystore> <alias> <password variable> <name> <out pem>: a new certificate over the key
	cp "$1" "$work/reissue.p12"
	keytool -selfcert -alias "$2" -keystore "$work/reissue.p12" -storetype PKCS12 -storepass:env "$3" \
		-dname "CN=Massimo CI $4 again" -validity 2 -sigalg SHA256withRSA >/dev/null 2>&1
	keytool -exportcert -rfc -alias "$2" -keystore "$work/reissue.p12" -storetype PKCS12 -storepass:env "$3" -file "$5" >/dev/null 2>&1
}
reissue "$keys/fdroid-numbered.p12" fdroid FDROID_KS_PASS fdroid-numbered "$work/fdroid-numbered-again.pem"
reissue "$keys/app-numbered.p12" massimo APP_KS_PASS app-numbered "$work/app-numbered-again.pem"
[ "$(cert_sha "$work/fdroid-numbered-again.pem")" != "$(cert_sha "$keys/fdroid-numbered.pem")" ] || fail "the certificate issued again is the first one"
[ "$(spki_sha "$work/fdroid-numbered-again.pem")" = "$(spki_sha "$keys/fdroid-numbered.pem")" ] || fail "the certificate issued again has another key"
[ "$(spki_sha "$work/app-numbered-again.pem")" = "$(spki_sha "$keys/app-numbered.pem")" ] || fail "the app certificate issued again has another key"
tsign() { # <sign.sh options after --in, --out and the keystore>: the copy's sign.sh
	"$tree/packaging/fdroid/sign.sh" --kind rolling --in "$pub" --out "$work/refused-out" --keystore "$keys/fdroid-rolling.p12" \
		--app-cert "$keys/app-rolling.pem" --release-key "$keys/rolling-release.pem" "$@"
}
refuses "the numbered certificate as the committed one of the copy" "is the other repository's" tsign --cert "$keys/fdroid-numbered.pem"
refuses "a certificate issued again over the numbered repository's key" "has the public key of the other repository's" \
	tsign --cert "$work/fdroid-numbered-again.pem"
refuses "an app certificate issued again over the numbered app's key" "has the public key of the other repository's" \
	tsign --cert "$keys/fdroid-rolling.pem" --app-cert "$work/app-numbered-again.pem"
refuses "publish.sh with a certificate issued again over the numbered repository's key" "has the public key of the other repository's" \
	"$tree/packaging/fdroid/publish.sh" --kind rolling --out "$work/r15" --cert "$work/fdroid-numbered-again.pem" \
	--app-cert "$keys/app-rolling.pem" --release-key "$keys/rolling-release.pem" --repo-icon "$root/internal/server/ui/brand/tile-192.png"
nothing "$work/refused-out"
nothing "$work/r15"
FDROID_KS_PASS=not-the-password sign_refused "a wrong password" "is not read from" "$pub"
FDROID_KS_PASS='' sign_refused "an empty password" "FDROID_KS_PASS is empty" "$pub"
sign_refused "a certificate that is no RSA key's" "RSA key" "$pub" --cert "$keys/rolling-release.pem"
sign_refused "the other kind's index (a numbered certificate for the app)" "is signed by the certificate" "$pub" --app-cert "$keys/app-numbered.pem"
sign_refused "a release key that did not sign SHA256SUMS" "not the release key's" "$pub" --release-key "$keys/numbered-release.pem"
sign_refused "a repository to be at another address" "the repository's address" "$pub" --repo-url https://other.example/fdroid/rolling/repo
sign_refused "an unknown kind" "is not numbered or rolling" "$pub" --kind weekly
refuses "a second signing into the same directory" "exists" rsign "$pub" "$signed"

# The first job's repository altered in each way that could put something in.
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
PKG='v2["packages"]["ch.metaworx.massimo.nightly"]'
PKG1='v1["packages"]["ch.metaworx.massimo.nightly"]'
# swap_apk <in dir> <apk name> <new apk file>: the file, its sums in the list and in both indexes
swap_apk() {
	local in=$1 apk=$2 new=$3 old newsum
	old=$(sha256sum "$in/repo/$apk" | cut -d' ' -f1)
	newsum=$(sha256sum "$new" | cut -d' ' -f1)
	cp "$new" "$in/repo/$apk"
	sed -i "s/$old/$newsum/" "$in/apks.tsv"
	OLD=$old NEW=$newsum SIZE=$(wc -c <"$new") PATCH='
versions = v2["packages"]["ch.metaworx.massimo.nightly"]["versions"]
for key in list(versions):
    if versions[key]["file"]["sha256"] == os.environ["OLD"]:
        version = versions.pop(key)
        version["file"]["sha256"] = os.environ["NEW"]
        version["file"]["size"] = int(os.environ["SIZE"])
        versions[os.environ["NEW"]] = version
for p in v1["packages"]["ch.metaworx.massimo.nightly"]:
    if p["hash"] == os.environ["OLD"]:
        p["hash"] = os.environ["NEW"]
        p["size"] = int(os.environ["SIZE"])
' patch_index "$in"
}
nightly_file=${nightly_pkg}_$code_n.apk

copy_in
echo ' ' >>"$work/in/repo/index-v2.json"
sign_refused "an index that is not the one entry.json names" "is not the file entry.json names" "$work/in"
# An APK that the signed SHA256SUMS of its release do name, but of the wrong
# signer or package: the APK is looked at, not what the index says of it. The
# release carries it, the list and both indexes name it, and it is refused.
for case in "the numbered app's key:is signed by the certificate:$nightly_pkg:numbered" "the numbered app's package:is the package ch.metaworx.massimo, not:ch.metaworx.massimo:rolling" "another package:is the package ch.example.other:ch.example.other:rolling"; do
	IFS=: read -r what message pkg signer <<<"$case"
	foreign=$(mkapk "$pkg" "$code_n" 0.19.0-0.dev-100-gaaaaaaaaa "$signer")
	stub2=$work/stub-swap
	rm -rf "$stub2"
	cp -R "$good" "$stub2"
	add_build "$stub2" nightly "$foreign"
	copy_in
	swap_apk "$work/in" "$nightly_file" "$foreign"
	STUB_DIR=$stub2 sign_refused "an APK of $what that the release's SHA256SUMS name" "$message" "$work/in"
done
# ... and an APK of another version than the index says, its sums in the list
# and the index made to agree: the APK is read, not the index
copy_in
swap_apk "$work/in" "$nightly_file" "$(nightly_apk "$code_n" 0.19.0-0.dev-100-gzzzzzzzzz)"
sign_refused "an APK of another versionName than the index's" "has the versionName" "$work/in"
copy_in
cp "$(nightly_apk "$code_n" 0.19.0-0.dev-100-gzzzzzzzzz)" "$work/in/repo/$nightly_file"
sign_refused "an APK that is not the file the list names by its sum" "has the SHA-256" "$work/in"
copy_in
mv "$work/in/repo/$nightly_file" "$work/in/repo/apk.real"
ln -s apk.real "$work/in/repo/$nightly_file"
sign_refused "an APK that is a link" "is not a plain file" "$work/in"
copy_in
cp "$work/in/repo/$nightly_file" "$work/in/repo/${nightly_pkg}_1.apk"
sign_refused "an APK in the repository that the list does not name" "not in apks.tsv" "$work/in"
# the APK's versionCode is its name's
copy_in
mv "$work/in/repo/$nightly_file" "$work/in/repo/${nightly_pkg}_7.apk"
sed -i "s/${nightly_pkg}_$code_n.apk/${nightly_pkg}_7.apk/" "$work/in/apks.tsv"
sign_refused "an APK under the name of another versionCode" "is not the name of its versionCode" "$work/in"
# the list
copy_in
sed -i 's/\tdevel$/\tweekly/' "$work/in/apks.tsv"
sign_refused "a list that names an unknown build" "is no rolling build" "$work/in"
copy_in
sed -i 's/\tdevel$/\tnightly/' "$work/in/apks.tsv"
sign_refused "a list that names a build twice" "names the build nightly twice" "$work/in"
copy_in
awk -F'\t' -v OFS='\t' '{ print $1, $2 }' "$pub/apks.tsv" >"$work/in/apks.tsv"
sign_refused "a list without the build" "is no rolling build" "$work/in"
copy_in
sed -i "s/^${nightly_pkg}_/..\/${nightly_pkg}_/" "$work/in/apks.tsv"
sign_refused "a list that names a path out of the repository" "no APK of the repository" "$work/in"
copy_in
sed -i '0,/[0-9a-f]\{64\}/s//0000000000000000000000000000000000000000000000000000000000000000/' "$work/in/apks.tsv"
sign_refused "a list with a sum that is not the file's" "has the SHA-256" "$work/in"
# the rule: a devel build at or below the nightly's is no part of the repository,
# and a list of the two builds the other way round is not the rule's
copy_in
sed -i 's/\tnightly$/\tX/; s/\tdevel$/\tnightly/; s/\tX$/\tdevel/' "$work/in/apks.tsv"
sign_refused "a list whose devel build is below the nightly's" "and the rule keeps" "$work/in"
copy_in
rm "$work/in/repo/$nightly_file"
sed -i "/^${nightly_pkg}_$code_n/d" "$work/in/apks.tsv"
sign_refused "an index with the nightly's APK missing from its files" "is not in the repository\|lists" "$work/in"
# the index: what a client could be made to do with it
copy_in
PATCH='v2["packages"]["ch.example.evil"] = '"$PKG"'' patch_index "$work/in"
sign_refused "an index with another package" "not ch.metaworx.massimo.nightly alone" "$work/in"
copy_in
PATCH='v1["requests"]["uninstall"] = ["ch.example.victim"]' patch_index "$work/in"
sign_refused "an index that asks a client to uninstall an app" "install or uninstall" "$work/in"
copy_in
PATCH='v2["repo"]["address"] = "https://other.example/fdroid/rolling/repo"; v1["repo"]["address"] = v2["repo"]["address"]' patch_index "$work/in"
sign_refused "an index at another address" "the repository's address" "$work/in"
copy_in
PATCH='v2["repo"]["mirrors"] = [{"url": "https://other.example/fdroid/rolling/repo"}]' patch_index "$work/in"
sign_refused "an index with a mirror" "or it names a mirror" "$work/in"
copy_in
PATCH='for v in '"$PKG"'["versions"].values(): v["manifest"]["signer"]["sha256"] = ["0" * 64]' patch_index "$work/in"
sign_refused "an index that names another signer" "not signed by the one certificate" "$work/in"
copy_in
PATCH='for p in '"$PKG1"': p["signer"] = "0" * 64' patch_index "$work/in"
sign_refused "an index-v1 that names another signer" "another sum or signer" "$work/in"
copy_in
PATCH='for v in '"$PKG"'["versions"].values(): v["manifest"]["versionCode"] += 1' patch_index "$work/in"
sign_refused "an index that names another versionCode than the APK's" "has the versionCode" "$work/in"
copy_in
PATCH='for v in '"$PKG"'["versions"].values(): v["manifest"]["versionName"] = "9.9.9"' patch_index "$work/in"
sign_refused "an index that names another versionName than the APK's" "has the versionName" "$work/in"
copy_in
PATCH='for v in '"$PKG"'["versions"].values(): v["src"] = {"name": "/evil.zip"}' patch_index "$work/in"
sign_refused "an index with a field no APK gives" "has the field src" "$work/in"
copy_in
PATCH='for p in '"$PKG1"': p["srcname"] = "evil.zip"' patch_index "$work/in"
sign_refused "an index-v1 with a field no APK gives" "has the field srcname" "$work/in"
copy_in
PATCH=''"$PKG"'["metadata"]["preferredSigner"] = "0" * 64' patch_index "$work/in"
sign_refused "an index with another preferred signer" "preferred signer" "$work/in"
# the suggested version is the nightly's, and nothing above it is anything but Beta
copy_in
PATCH='a = v1["apps"][0]; a["suggestedVersionCode"] = "'"$code_d"'"; a["suggestedVersionName"] = "0.19.0-0.dev-200-gbbbbbbbbb"' patch_index "$work/in"
sign_refused "an index-v1 that suggests the devel build" "index-v1.json suggests the versionCode" "$work/in"
copy_in
PATCH='for v in '"$PKG"'["versions"].values(): v.pop("releaseChannels", None)' patch_index "$work/in"
sign_refused "an index-v2 that leaves the devel build unmarked" "has the release channels" "$work/in"
copy_in
PATCH='for v in '"$PKG"'["versions"].values(): v["releaseChannels"] = ["Beta"]' patch_index "$work/in"
sign_refused "an index-v2 that marks the nightly build as Beta" "has the release channels" "$work/in"
# timestamps: 7 days back, 1 hour ahead
copy_in
PATCH='import time; e["timestamp"] = int(time.time() * 1000) - 8 * 24 * 3600 * 1000' patch_index "$work/in"
sign_refused "an index older than 7 days" "not within 7 days" "$work/in"
copy_in
PATCH='import time; e["timestamp"] = int(time.time() * 1000) + 2 * 3600 * 1000' patch_index "$work/in"
sign_refused "an index dated 2 hours ahead" "not within 7 days" "$work/in"
# an object that holds a key twice, at any depth: json takes the last, which is the
# real one here, and a reader that takes the first would see another index
plant_dup() { # <in dir> <file> <path of the object, JSON>: the object's first key given twice, the first time as null
	python3 -I - "$1/repo" "$2" "$3" <<'PY'
import hashlib
import json
import sys

repo, name, where = sys.argv[1], sys.argv[2], tuple(json.loads(sys.argv[3]))
path = repo + "/" + name
data = json.load(open(path))


def dump(obj, here):
    if isinstance(obj, dict):
        items = []
        if here == where:
            items.append(json.dumps(next(iter(obj))) + ": null")
        items += [json.dumps(k) + ": " + dump(v, here + (k,)) for k, v in obj.items()]
        return "{" + ", ".join(items) + "}"
    if isinstance(obj, list):
        return "[" + ", ".join(dump(v, here + (i,)) for i, v in enumerate(obj)) + "]"
    return json.dumps(obj)


text = dump(data, ())
assert json.loads(text) == data
open(path, "w").write(text)
if name == "index-v2.json":
    e = json.load(open(repo + "/entry.json"))
    e["index"]["sha256"] = hashlib.sha256(text.encode()).hexdigest()
    e["index"]["size"] = len(text.encode())
    json.dump(e, open(repo + "/entry.json", "w"))
PY
}
copy_in
plant_dup "$work/in" entry.json '[]'
sign_refused "an entry.json that holds a key twice" "holds the key" "$work/in"
copy_in
plant_dup "$work/in" index-v1.json '["apps", 0]'
sign_refused "an index-v1.json whose app holds a key twice" "holds the key" "$work/in"
copy_in
plant_dup "$work/in" index-v2.json '["repo"]'
sign_refused "an index-v2.json whose repo holds a key twice" "holds the key" "$work/in"
copy_in
plant_dup "$work/in" index-v2.json '["packages", "ch.metaworx.massimo.nightly", "metadata"]'
sign_refused "an index-v2.json whose app metadata holds a key twice" "holds the key" "$work/in"
# links among the files
copy_in
mv "$work/in/repo/index-v1.json" "$work/in/repo/index-v1.json.real"
ln -s index-v1.json.real "$work/in/repo/index-v1.json"
sign_refused "an index-v1.json that is a link" "is not a plain file" "$work/in"
copy_in
rm "$work/in/apks.tsv"
ln -s "$pub/apks.tsv" "$work/in/apks.tsv"
sign_refused "a list that is a link" "is not a plain file" "$work/in"
echo "fdroid rolling test: what sign.sh refuses (tamper): ok"

# 10. DRIFT: the releases have moved on since the index was made, as a push
# does between the two jobs, since the rolling releases are replaced in place.
# Nothing is signed and nothing written, and the run ends well, with the
# reason said. Where the index is the releases' still, it is signed. The
# releases moved on only where a release file is newer than the index (less
# ten minutes, for the clocks): what `fresh_build` makes. Files that are older
# are the releases as they were when the index was made, and an index that is
# not theirs is a fault (the second half of this section).
drift() { # <what> <in dir>: sign.sh warns, writes nothing and exits 0
	local what=$1 in=$2
	if ! rsign "$in" "$work/drift-out" --index-asset "$work/drift.tar.gz" >"$work/drift.out" 2>&1; then
		cat "$work/drift.out" >&2
		fail "$what: sign.sh failed, where it should only warn"
	fi
	grep -q 'the releases have moved on since the index was made' "$work/drift.out" || {
		cat "$work/drift.out" >&2
		fail "$what: sign.sh did not say that the releases have moved on"
	}
	grep -q 'nothing signed' "$work/drift.out" || fail "$what: sign.sh did not say that nothing is signed"
	nothing "$work/drift-out"
	nothing "$work/drift.tar.gz"
}
# a newer devel build replaced the devel release's files
newer=$work/stub-newer
rm -rf "$newer"
cp -a "$good" "$newer"
fresh_build "$newer" devel "$(devel_apk 18000300 0.19.0-0.dev-300-geeeeeeee)"
STUB_DIR=$newer drift "a newer devel build" "$pub"
# a newer nightly build
rm -rf "$newer"
cp -a "$good" "$newer"
fresh_build "$newer" nightly "$(nightly_apk 18000150 0.19.0-0.dev-150-gffffffff)"
STUB_DIR=$newer drift "a newer nightly build" "$pub"
# the nightly release lost its APK, or has none yet
rm -rf "$newer"
cp -a "$good" "$newer"
fresh_build "$newer" nightly
STUB_DIR=$newer drift "a nightly release without its APK" "$pub"
# a release between its files: its APK there, its signature not yet
rm -rf "$newer"
cp -a "$good" "$newer"
fresh_build "$newer" devel "$(devel_apk)"
rm "$newer/releases/release_devel/SHA256SUMS.sig"
STUB_DIR=$newer drift "a devel release without its signature" "$pub"
# a nightly build appeared where the index was made from a devel build alone
rm -rf "$newer"
cp -a "$good" "$newer"
fresh_build "$newer" nightly "$(nightly_apk)"
STUB_DIR=$newer drift "a nightly build that came after an index of a devel build alone" "$work/v-devel-alone"
# the index of a nightly alone, and a devel build above it now
rm -rf "$newer"
cp -a "$good" "$newer"
fresh_build "$newer" devel "$(devel_apk)"
STUB_DIR=$newer drift "a devel build above the nightly's, that came after the index" "$work/v-nightly-alone"
# a first push after the index of two builds made the devel build equal to the
# nightly's: the rule now keeps the nightly's alone
rm -rf "$newer"
cp -a "$good" "$newer"
fresh_build "$newer" devel "$(devel_apk "$code_n" 0.19.0-0.dev-100-gccccccccc)"
STUB_DIR=$newer drift "a devel build that is no longer above the nightly's" "$pub"
# DRIFT is not TAMPER, and TAMPER is found first: an APK of another signer in
# an index whose releases have moved on fails, it is not passed over
copy_in
foreign=$(mkapk "$nightly_pkg" "$code_n" 0.19.0-0.dev-100-gaaaaaaaaa numbered)
swap_apk "$work/in" "$nightly_file" "$foreign"
STUB_DIR=$newer sign_refused "an APK of another signer, with the releases moved on" "is signed by the certificate" "$work/in"
# a SHA256SUMS that the rolling key did not sign is no drift either: it fails
rm -rf "$newer"
cp -a "$good" "$newer"
fresh_build "$newer" devel "$(devel_apk 18000300 0.19.0-0.dev-300-geeeeeeee)" numbered-release
STUB_DIR=$newer sign_refused "a SHA256SUMS of the numbered release key on the release now" "not the release key's" "$pub"
# a listing that fails is no drift
STUB_FAIL=1 sign_refused "a listing that fails" "are not listed" "$pub"

# The same differences with no release file newer than the index are TAMPER:
# the releases are what they were when the index was made, and the index is not
# theirs, whatever it is made of (genuine builds, each by itself), which a
# signed index must not hold: an index of the devel build alone while the
# nightly's is the release's, an older genuine build, a build dropped.
rm -rf "$newer"
cp -a "$good" "$newer"
STUB_DIR=$newer sign_refused "an index of the devel build alone while the nightly build is live, the releases not newer" \
	"no file of the releases is newer than the index" "$work/v-devel-alone"
variant oldnight "$(nightly_apk 18000050 0.19.0-0.dev-50-gdddddddd)" - nightly "codes=18000050 beta=- suggested=18000050 name=0.19.0-0.dev-50-gdddddddd"
STUB_DIR=$newer sign_refused "an index of an older genuine nightly build, the releases not newer" \
	"no file of the releases is newer than the index" "$work/v-oldnight"
STUB_DIR=$newer sign_refused "an index of the nightly alone while a devel build is live, the releases not newer" \
	"no file of the releases is newer than the index" "$work/v-nightly-alone"
rm -rf "$newer"
cp -a "$good" "$newer"
add_build "$newer" nightly
STUB_DIR=$newer sign_refused "an index of two builds while the nightly release carries no APK, the releases not newer" \
	"no file of the releases is newer than the index" "$pub"
# the ten minutes: a file made 7 minutes before the index counts as newer (the
# clocks of two machines), one of 13 minutes before does not. The index is made
# here, from the releases before the newer one, so that its age is a few seconds.
slack_in=$work/v-slack
rpublish "$slack_in" >/dev/null
for case in "7:drift" "13:tamper"; do
	minutes=${case%%:*}
	rm -rf "$newer"
	cp -a "$good" "$newer"
	add_build "$newer" nightly "$(nightly_apk 18000150 0.19.0-0.dev-150-gffffffff)"
	touch -d "$minutes minutes ago" "$newer/releases/release_nightly"/*
	if [ "${case#*:}" = drift ]; then
		STUB_DIR=$newer drift "a newer nightly build made $minutes minutes before the index" "$slack_in"
	else
		STUB_DIR=$newer sign_refused "a nightly build made $minutes minutes before the index" "no file of the releases is newer than the index" "$slack_in"
	fi
done

# A race: the other flavour's `rolling` job replaces the files of its release
# one by one, so the releases can be read half replaced. sign.sh waits (60 s,
# FDROID_RACE_WAIT) and reads them again, once. Fixed here by a sleep that
# changes what gh serves: STUB_DIR is the state of the first reading, the
# directory of STUB_AFTER_SLEEP the state after the wait.
race() { # <what> <first state> <state after the wait> <message> [<in dir>]
	local what=$1 first=$2 after=$3 message=$4 in=${5:-$pub}
	rm -f "$STUB_SWITCH"
	: >"$SLEEP_LOG"
	if ! STUB_DIR=$first STUB_AFTER_SLEEP=$after rsign "$in" "$work/drift-out" --index-asset "$work/drift.tar.gz" >"$work/race.out" 2>&1; then
		cat "$work/race.out" >&2
		rm -f "$STUB_SWITCH"
		fail "$what: sign.sh failed, where it should only warn"
	fi
	rm -f "$STUB_SWITCH"
	grep -q "$message" "$work/race.out" || {
		cat "$work/race.out" >&2
		fail "$what: sign.sh did not say '$message'"
	}
	grep -q 'nothing signed' "$work/race.out" || fail "$what: sign.sh did not say that nothing is signed"
	[ "$(cat "$SLEEP_LOG")" = 60 ] || fail "$what: sign.sh waited '$(cat "$SLEEP_LOG")', not 60 s once"
	nothing "$work/drift-out"
	nothing "$work/drift.tar.gz"
}
# (a) a new APK, a new SHA256SUMS and the OLD signature: the signature of the
# SHA256SUMS is not the release key's, read now; whole a minute later
full=$work/stub-race-full
rm -rf "$full"
cp -a "$good" "$full"
fresh_build "$full" devel "$(devel_apk 18000300 0.19.0-0.dev-300-geeeeeeee)"
half=$work/stub-race-half
rm -rf "$half"
cp -a "$full" "$half"
cp -a "$good/releases/release_devel/SHA256SUMS.sig" "$half/releases/release_devel/SHA256SUMS.sig"
# ... which is a fault where the release stays so: the same state read twice
STUB_DIR=$half refuses "(a) the half replaced release that stays so" "the releases fail the checks, read twice" rsign "$pub" "$work/drift-out"
nothing "$work/drift-out"
race "(a) a new APK, a new SHA256SUMS and the old signature" "$half" "$full" "being replaced when they were first read"
# (b) a new APK beside the OLD SHA256SUMS, of a release the index does not
# hold: the APK has not the sum SHA256SUMS names, read now; whole later
full=$work/stub-race-full-b
rm -rf "$full"
cp -a "$good" "$full"
fresh_build "$full" devel "$(devel_apk)"
half=$work/stub-race-half-b
rm -rf "$half"
cp -a "$full" "$half"
cp -a "$good/releases/release_devel/SHA256SUMS" "$half/releases/release_devel/SHA256SUMS"
cp -a "$good/releases/release_devel/SHA256SUMS.sig" "$half/releases/release_devel/SHA256SUMS.sig"
printf '%s' "another build" >"$half/releases/release_devel/massimo-android-devel.apk"
STUB_DIR=$half refuses "(b) the half replaced release that stays so" "SHA256SUMS names" rsign "$work/v-nightly-alone" "$work/drift-out"
nothing "$work/drift-out"
race "(b) a new APK and the old SHA256SUMS" "$half" "$full" "being replaced when they were first read" "$work/v-nightly-alone"
# (c) the releases fail twice, and another failure the second time, with the
# files replaced between: replaced is drift, not tamper
other=$work/stub-race-other
rm -rf "$other"
cp -a "$half" "$other"
fresh_build "$other" devel "$(devel_apk 18000400 0.19.0-0.dev-400-gaaaaaaaaa)" numbered-release
race "(c) a release that fails the checks, then fails them again, replaced between" "$half" "$other" "being replaced while they were read" "$work/v-nightly-alone"
# (d) a stable fault stays one: the same bad SHA256SUMS read twice, no file changed
rm -f "$STUB_SWITCH"
: >"$SLEEP_LOG"
STUB_DIR=$other refuses "(d) a SHA256SUMS the rolling key did not sign, read twice, no file changed" \
	"the releases fail the checks, read twice" rsign "$work/v-nightly-alone" "$work/drift-out"
nothing "$work/drift-out"
[ "$(cat "$SLEEP_LOG")" = 60 ] || fail "a stable fault was not read again after one wait of 60 s"
# the wait is set by FDROID_RACE_WAIT, and is a number
: >"$SLEEP_LOG"
STUB_DIR=$other FDROID_RACE_WAIT=7 refuses "a stable fault, FDROID_RACE_WAIT=7" "the releases fail the checks" rsign "$work/v-nightly-alone" "$work/drift-out"
[ "$(cat "$SLEEP_LOG")" = 7 ] || fail "FDROID_RACE_WAIT=7 waited '$(cat "$SLEEP_LOG")'"
STUB_DIR=$good FDROID_RACE_WAIT=soon refuses "a wait that is no number" "FDROID_RACE_WAIT=soon is no number" rsign "$pub" "$work/drift-out"
nothing "$work/drift-out"

# and the index is signed where the releases are the index's still: the
# devel build left out by the rule is one the releases carry, which the run
# fetches and checks to know its versionCode
STUB_DIR=$work/stub-devel-equal rsign "$work/v-devel-equal" "$work/signed-equal" --index-asset "$work/equal.tar.gz" >"$work/sign-equal.out" ||
	fail "sign.sh refused the index of a devel build left out as equal"
[ "$(facts_of "$work/signed-equal/fdroid/repo")" = "codes=$code_n beta=- suggested=$code_n name=0.19.0-0.dev-100-gaaaaaaaaa" ] || fail "the signed index of an equal devel build says $(facts_of "$work/signed-equal/fdroid/repo")"
STUB_DIR=$work/stub-devel-lower rsign "$work/v-devel-lower" "$work/signed-lower" >/dev/null || fail "sign.sh refused the index of a devel build left out as lower"
STUB_DIR=$work/stub-nightly-alone rsign "$work/v-nightly-alone" "$work/signed-nalone" >/dev/null || fail "sign.sh refused the index of a nightly alone"
STUB_DIR=$work/stub-devel-alone rsign "$work/v-devel-alone" "$work/signed-dalone" >/dev/null || fail "sign.sh refused the index of a devel build alone"
[ "$(facts_of "$work/signed-dalone/fdroid/repo")" = "codes=$code_d beta=- suggested=$code_d name=-" ] || fail "the signed index of a devel build alone says $(facts_of "$work/signed-dalone/fdroid/repo")"
echo "fdroid rolling test: drift warns and signs nothing: ok"

# 11. The keystore's password is given to the programs that open the keystore,
# keytool, apksigner sign and jarsigner, and to no other, though the caller has
# it in its environment: every program here is stood in for by a spy that notes
# it, and that is the real one otherwise. The spies also sign with a second key
# where told to, which the signature read back must refuse.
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
spied rsign "$pub" "$work/signed-spied" --index-asset "$work/spied.tar.gz" >/dev/null || fail "sign.sh failed beside the spies"
[ -n "$FDROID_KS_PASS" ] || fail "the test has no password to look for"
[ ! -s "$work/spy-seen" ] || { cat "$work/spy-seen" >&2; fail "a program that does not open the keystore had the keystore's password"; }
for n in gh openssl python3 sha256sum base64 tar gzip keytool jarsigner aapt2 apksigner; do
	grep -qx "$n" "$work/spy-calls" || fail "the spy of $n never ran: the check of the password's reach looks at nothing"
done
rm -rf "$work/signed-spied" "$work/spied.tar.gz"
# apksigner signing entry.jar with another key than the committed one
SPY_KS_APKSIGNER=$keys/fdroid-other.p12 spied sign_refused "an entry.jar signed by another key" "apksigner reads entry.jar as signed by" "$pub"
# jarsigner signing index-v1.jar with another key than the committed one
SPY_KS_JARSIGNER=$keys/fdroid-other.p12 spied sign_refused "an index-v1.jar signed by another key" "keytool reads index-v1.jar as signed by" "$pub"
echo "fdroid rolling test: the password reaches the keystore's programs alone: ok"

# 12. What is passed on is a list: whatever else the first job's directory
# holds (the v0 index, a page, status files, a script among the icons) stays
# behind, and the icons and graphics of the nightly app, PNG and JPEG, go on.
copy_in
mkdir -p "$work/in/repo/status" "$work/in/repo/icons-120" "$work/in/repo/$nightly_pkg/en-US/phoneScreenshots" "$work/in/extra"
echo x >"$work/in/repo/index.xml"
echo x >"$work/in/repo/index.html"
echo x >"$work/in/repo/status/build.json"
echo x >"$work/in/repo/icons/evil.html"
echo x >"$work/in/repo/icons/evil.sh"
echo x >"$work/in/extra/evil.sh"
cp "$root/internal/server/ui/brand/tile-192.png" "$work/in/repo/icons-120/$nightly_pkg.png"
cp "$root/internal/server/ui/brand/tile-192.png" "$work/in/repo/$nightly_pkg/en-US/phoneScreenshots/1.png"
rsign "$work/in" "$work/signed2" >/dev/null
extra=$(cd "$work/signed2" && find . -type f | sed 's#^\./##' | sort)
[ "$extra" = "$(printf '%s\n' "$want_files" "fdroid/repo/icons-120/$nightly_pkg.png" \
	"fdroid/repo/$nightly_pkg/en-US/phoneScreenshots/1.png" | sort)" ] ||
	fail "sign.sh passed on $(echo "$extra" | tr '\n' ' ')"
echo "fdroid rolling test: what sign.sh passes on: ok"

# 13. The numbered repository is the default, and the profile's constants are
# the ones the workflow and the site use. Without --kind the scripts look for
# the numbered releases and the numbered key: here they find a numbered release
# whose APK is not of the rolling app key, and a keystore with no alias fdroid.
STUB_DIR=$good refuses "no --kind, which is numbered" "is signed by the certificate" \
	"$here/publish.sh" --out "$work/r20" --cert "$keys/fdroid-rolling.pem" --app-cert "$keys/app-rolling.pem" --release-key "$keys/numbered-release.pem" \
	--metadata "$here/rolling/metadata/android"
grep -q '^release download v0.18.0 ' "$STUB_LOG" || fail "publish.sh without --kind did not take the numbered release"
nothing "$work/r20"
refuses "no --kind, which is numbered, with the rolling keystore" "is not read from" \
	"$here/sign.sh" --in "$pub" --out "$work/r21" --keystore "$keys/fdroid-rolling.p12" --cert "$keys/fdroid-rolling.pem" \
	--app-cert "$keys/app-rolling.pem" --release-key "$keys/rolling-release.pem"
nothing "$work/r21"
(
	FD_PROG=lib-test
	# shellcheck source=packaging/fdroid/lib.sh
	. "$here/lib.sh"
	[ "$FD_KIND" = numbered ] && [ "$FD_PACKAGE" = ch.metaworx.massimo ] || { echo "lib.sh does not default to the numbered profile" >&2; exit 1; }
	fd_profile rolling
	[ "$FD_PACKAGE" = ch.metaworx.massimo.nightly ] && [ "$FD_ALIAS" = fdroid-rolling ] &&
		[ "$FD_CERT_REL" = app/android/signing/fdroid-rolling-cert.pem ] && [ "$FD_APP_CERT_REL" = app/android/signing/rolling-cert.pem ] &&
		[ "$FD_RELEASE_KEY_REL" = internal/update/rolling-key.pem ] && [ "$FD_INDEX_ASSET" = massimo-fdroid-rolling-index.tar.gz ]
) || fail "the rolling profile's constants are not the design's"
echo "fdroid rolling test: the numbered repository stays the default: ok"

# 14. The add-on, Massimo Server nightly (ch.metaworx.massimo.nightly.server), a
# second package from the builds that carry it, chosen by the same rule on its
# own versionCodes. The builds above carry none, so what they held is what a
# repository without an add-on holds.
addon_pkg=$nightly_pkg.server
naddon_apk() { mkapk "$addon_pkg" "${1:-18000100}" "${2:-0.19.0-0.dev-100-gaaaaaaaaa}" "${3:-rolling}"; }
daddon_apk() { mkapk "$addon_pkg" "${1:-18000200}" "${2:-0.19.0-0.dev-200-gbbbbbbbbb}" "${3:-rolling}"; }
# add_addon <stub> <flavour> <apk> [<the sum SHA256SUMS names>]: the add-on
# beside the build's app, massimo-server-android-<flavour>.apk
add_addon() {
	local d=$1/releases/release_$2
	cp "$3" "$d/massimo-server-android-$2.apk"
	printf '%s  massimo-server-android-%s.apk\n' "${4:-$(sha256sum "$3" | cut -d' ' -f1)}" "$2" >>"$d/SHA256SUMS"
	resign "$d"
	[ -n "${FRESH:-}" ] || touch -d '2 hours ago' "$d"/*
}
fresh_addon() { FRESH=1 add_addon "$@"; }
two=$(new_stub two)
add_build "$two" nightly "$(nightly_apk)"
add_addon "$two" nightly "$(naddon_apk)"
add_build "$two" devel "$(devel_apk)"
add_addon "$two" devel "$(daddon_apk)"
# facts_two <repo> <package>: what the index of two packages says of one of them
facts_two() {
	python3 -I - "$1" "$2" <<'PY'
import json
import sys

repo, package = sys.argv[1], sys.argv[2]
v2 = json.load(open(repo + "/index-v2.json"))
assert sorted(v2["packages"]) == ["ch.metaworx.massimo.nightly", "ch.metaworx.massimo.nightly.server"], sorted(v2["packages"])
versions = sorted(v2["packages"][package]["versions"].values(), key=lambda v: v["manifest"]["versionCode"])
codes = ",".join(str(v["manifest"]["versionCode"]) for v in versions)
beta = ",".join(str(v["manifest"]["versionCode"]) for v in versions if v.get("releaseChannels") == ["Beta"])
apps = {a["packageName"]: a for a in json.load(open(repo + "/index-v1.json"))["apps"]}
print("codes=%s beta=%s suggested=%s name=%s" % (codes, beta or "-", apps[package].get("suggestedVersionCode"), apps[package].get("suggestedVersionName", "-")))
PY
}
pub_two=$work/pub-two
: >"$STUB_LOG"
STUB_DIR=$two rpublish "$pub_two" >"$work/publish-two.out"
cat "$work/publish-two.out"
[ "$(cut -f1 "$pub_two/apks.tsv" | sort)" = "$(printf '%s\n' "${nightly_pkg}_$code_n.apk" "${nightly_pkg}_$code_d.apk" "${addon_pkg}_$code_n.apk" "${addon_pkg}_$code_d.apk" | sort)" ] ||
	fail "apks.tsv of two packages lists $(cut -f1 "$pub_two/apks.tsv" | tr '\n' ' ')"
while IFS=$'\t' read -r path _ what; do
	case "$path" in "$addon_pkg"_*) asset=massimo-server-android-$what.apk ;; *) asset=massimo-android-$what.apk ;; esac
	grep -q -- "^release download release/$what .*--pattern $asset " "$STUB_LOG" || fail "publish.sh did not fetch $asset for $path"
done <"$pub_two/apks.tsv"
want_facts="codes=$code_n,$code_d beta=$code_d suggested=$code_n name=0.19.0-0.dev-100-gaaaaaaaaa"
for pkg in "$nightly_pkg" "$addon_pkg"; do
	[ "$(facts_two "$pub_two/repo" "$pkg")" = "$want_facts" ] || fail "the index says of $pkg $(facts_two "$pub_two/repo" "$pkg")"
done
python3 -I - "$pub_two/repo" "$here/rolling/server/metadata/android" <<'PY' || fail "the index does not have the add-on's own texts (above)"
import json
import sys

repo, texts = sys.argv[1], sys.argv[2]
meta = json.load(open(repo + "/index-v2.json"))["packages"]["ch.metaworx.massimo.nightly.server"]["metadata"]
for locale in ("en-US", "de-DE"):
    for key, name in (("name", "title"), ("summary", "short_description"), ("description", "full_description")):
        want = open("%s/%s/%s.txt" % (texts, locale, name), encoding="utf-8").read()
        assert meta[key][locale] == (want.strip() if key != "description" else want), (locale, key, meta[key][locale])
assert meta["name"]["en-US"] == "Massimo Server nightly", meta["name"]
PY
echo "fdroid rolling test: the repository of the nightly app and its add-on: ok"

# The add-on's builds are chosen on its own: a devel build with no add-on, and a
# nightly with none, each leave the add-on to the other, and the app's choice
# as it was.
mixed() { # <name> <nightly add-on|-> <devel add-on|-> <facts of the add-on>
	local stub
	stub=$(new_stub "$1")
	add_build "$stub" nightly "$(nightly_apk)"
	[ "$2" = - ] || add_addon "$stub" nightly "$2"
	add_build "$stub" devel "$(devel_apk)"
	[ "$3" = - ] || add_addon "$stub" devel "$3"
	STUB_DIR=$stub rpublish "$work/m-$1" >"$work/m-$1.out"
	[ "$(facts_two "$work/m-$1/repo" "$nightly_pkg")" = "$want_facts" ] || fail "$1: the app's choice changed with the add-on: $(facts_two "$work/m-$1/repo" "$nightly_pkg")"
	[ "$(facts_two "$work/m-$1/repo" "$addon_pkg")" = "$4" ] || fail "$1: the index says of the add-on $(facts_two "$work/m-$1/repo" "$addon_pkg"), not $4"
}
mixed nightly-addon "$(naddon_apk)" - "codes=$code_n beta=- suggested=$code_n name=0.19.0-0.dev-100-gaaaaaaaaa"
mixed devel-addon - "$(daddon_apk)" "codes=$code_d beta=- suggested=$code_d name=-"
# A devel build of the nightly's commit: its app is left out, and an add-on that
# the devel build alone carries stays, since the rule is run for each package.
low=$(new_stub devel-addon-low)
add_build "$low" nightly "$(nightly_apk)"
add_build "$low" devel "$(devel_apk "$code_n" 0.19.0-0.dev-100-gaaaaaaaaa)"
add_addon "$low" devel "$(daddon_apk "$code_n" 0.19.0-0.dev-100-gaaaaaaaaa)"
STUB_DIR=$low rpublish "$work/m-low" >"$work/m-low.out"
[ "$(cut -f1,3 "$work/m-low/apks.tsv" | sort)" = "$(printf '%s\t%s\n' "${nightly_pkg}_$code_n.apk" nightly "${addon_pkg}_$code_n.apk" devel | sort)" ] ||
	fail "a devel build of the nightly's commit with the add-on: apks.tsv lists $(cut -f1,3 "$work/m-low/apks.tsv" | tr '\n\t' '  ')"
[ "$(facts_two "$work/m-low/repo" "$addon_pkg")" = "codes=$code_n beta=- suggested=$code_n name=-" ] ||
	fail "a devel build of the nightly's commit with the add-on: the index says $(facts_two "$work/m-low/repo" "$addon_pkg")"
STUB_DIR=$low rsign "$work/m-low" "$work/signed-low" >"$work/sign-low.out" ||
	fail "sign.sh refused the index of a nightly app and a devel add-on of one commit"
echo "fdroid rolling test: the add-on's builds are chosen on their own: ok"

# What publish.sh refuses of an add-on.
addon_bad() { # <stub name> <nightly add-on> [<sum>]
	local stub
	stub=$(new_stub "$1")
	add_build "$stub" nightly "$(nightly_apk)"
	add_addon "$stub" nightly "$2" "${3:-}"
	echo "$stub"
}
bad=$(addon_bad asigner "$(naddon_apk "$code_n" 0.19.0-0.dev-100-gaaaaaaaaa numbered)")
STUB_DIR=$bad refuses "an add-on of the numbered app's key" "is signed by the certificate" rpublish "$work/a1"
nothing "$work/a1"
bad=$(addon_bad apackage "$(nightly_apk)")
STUB_DIR=$bad refuses "the nightly app as its add-on" "is the package $nightly_pkg, not $addon_pkg" rpublish "$work/a2"
nothing "$work/a2"
bad=$(addon_bad asum "$(naddon_apk)" "$(printf 'another file' | sha256sum | cut -d' ' -f1)")
STUB_DIR=$bad refuses "an add-on that SHA256SUMS does not name by its sum" "SHA256SUMS names" rpublish "$work/a3"
nothing "$work/a3"
bad=$(addon_bad acode "$(naddon_apk 18000101)")
STUB_DIR=$bad refuses "an add-on of another versionCode than its build's app" "the add-on has the versionCode" rpublish "$work/a4"
nothing "$work/a4"
echo "fdroid rolling test: what publish.sh refuses of an add-on: ok"

# Signing the two packages, and what sign.sh refuses of the add-on.
signed_two=$work/signed-two
asset_two=$work/two-rolling.tar.gz
STUB_DIR=$two rsign "$pub_two" "$signed_two" --index-asset "$asset_two" >"$work/sign-two.out"
for f in "${addon_pkg}_$code_n.apk" "${addon_pkg}_$code_d.apk" "${nightly_pkg}_$code_n.apk" entry.jar index-v1.jar; do
	[ -s "$signed_two/fdroid/repo/$f" ] || fail "the signed rolling repository of two packages has no $f"
done
[ "$(wc -l <"$signed_two/fdroid/apks.tsv")" = 4 ] || fail "the signed list of two packages does not hold four APKs"
two_copy() { rm -rf "$work/in"; cp -R "$pub_two" "$work/in"; }
two_refused() { # <what> <message> <in> [<sign.sh options>]
	STUB_DIR=$two sign_refused "$@"
}
two_copy
sed -i "/^${addon_pkg}_$code_d/d" "$work/in/apks.tsv"
rm "$work/in/repo/${addon_pkg}_$code_d.apk"
two_refused "a list without the devel add-on, whose index still has it" "is not an APK of the list" "$work/in"
two_refused "an index without the devel add-on that the releases carry, none newer" "no file of the releases is newer than the index" "$work/m-nightly-addon"
two_copy
sed -i "/^${addon_pkg}_$code_n/s/\\tnightly\$/\\tdevel/" "$work/in/apks.tsv"
two_refused "a list that names a build twice for the add-on" "names the build devel twice for $addon_pkg" "$work/in"
two_copy
sed -i "/^${nightly_pkg}_/d" "$work/in/apks.tsv"
rm "$work"/in/repo/"$nightly_pkg"_*.apk
two_refused "a list of the add-on alone" "apks.tsv lists no APK of the app" "$work/in"
two_copy
sed -i "s/\\tnightly\$/\\tX/; s/\\tdevel\$/\\tnightly/; s/\\tX\$/\\tdevel/" "$work/in/apks.tsv"
two_refused "a list whose devel builds are below the nightly's" "and the rule keeps" "$work/in"
# The rule is held for each package: here the app's list is right and the add-on's is not.
two_copy
lower=$(daddon_apk 18000050 0.19.0-0.dev-50-gbbbbbbbbb)
sed -i "/^${nightly_pkg}_$code_d/d" "$work/in/apks.tsv"
rm "$work/in/repo/${nightly_pkg}_$code_d.apk" "$work/in/repo/${addon_pkg}_$code_d.apk"
cp "$lower" "$work/in/repo/${addon_pkg}_18000050.apk"
sed -i "/^${addon_pkg}_$code_d/{s#_$code_d\\.apk#_18000050.apk#;s#\\t[0-9a-f]\\{64\\}\\t#\\t$(sha256sum "$lower" | cut -d' ' -f1)\\t#}" "$work/in/apks.tsv"
two_refused "a list whose devel add-on is below the nightly's" "of $addon_pkg, and the rule keeps" "$work/in"
two_copy
ADDON_PKG=$addon_pkg PATCH='del v2["packages"][os.environ["ADDON_PKG"]]' patch_index "$work/in"
two_refused "an index-v2 without the add-on" "not ch.metaworx.massimo.nightly and $addon_pkg" "$work/in"
two_copy
ADDON_PKG=$addon_pkg PATCH='for v in v2["packages"][os.environ["ADDON_PKG"]]["versions"].values(): v.pop("releaseChannels", None)' patch_index "$work/in"
two_refused "an index-v2 that leaves the devel add-on unmarked" "has the release channels" "$work/in"
# An add-on of another versionCode than its build's app, which the release's SHA256SUMS name.
odd=$work/stub-odd
rm -rf "$odd"
cp -a "$two" "$odd"
later=$(naddon_apk 18000101)
add_build "$odd" nightly "$(nightly_apk)"
add_addon "$odd" nightly "$later"
two_copy
rm "$work/in/repo/${addon_pkg}_$code_n.apk"
cp "$later" "$work/in/repo/${addon_pkg}_18000101.apk"
sed -i "/^${addon_pkg}_$code_n/{s#_$code_n\\.apk#_18000101.apk#;s#\\t[0-9a-f]\\{64\\}\\t#\\t$(sha256sum "$later" | cut -d' ' -f1)\\t#}" "$work/in/apks.tsv"
STUB_DIR=$odd sign_refused "an add-on of another versionCode than its build's app, which SHA256SUMS name" "a build's two have one" "$work/in"

# DRIFT and TAMPER of the add-on: it moved on (a file newer than the index), or
# the index is not the releases' and no file is newer.
newer=$work/stub-addon-newer
drift_two() { STUB_DIR=$newer drift "$1" "$2"; }
rm -rf "$newer"
cp -a "$two" "$newer"
add_build "$newer" devel "$(devel_apk 18000200 0.19.0-0.dev-200-gbbbbbbbbb)"
fresh_addon "$newer" devel "$(daddon_apk 18000200 0.19.0-0.dev-200-gzzzzzzzzz)"
drift_two "another build of the devel add-on" "$pub_two"
rm -rf "$newer"
cp -a "$two" "$newer"
fresh_build "$newer" devel "$(devel_apk)"
drift_two "a devel release that lost its add-on" "$pub_two"
rm -rf "$newer"
cp -a "$two" "$newer"
fresh_build "$newer" nightly "$(nightly_apk)"
fresh_addon "$newer" nightly "$(naddon_apk)"
STUB_DIR=$newer drift "an add-on that came after an index without one" "$pub"
STUB_DIR=$two sign_refused "an index without the add-on while the releases carry it, none newer" "no file of the releases is newer than the index" "$pub"
# An add-on's file that is newer than the index says the releases moved on, as the app's does.
rm -rf "$newer"
cp -a "$two" "$newer"
add_build "$newer" nightly "$(nightly_apk)"
add_addon "$newer" nightly "$(naddon_apk)"
touch "$newer/releases/release_nightly/massimo-server-android-nightly.apk"
STUB_DIR=$newer drift "an add-on's file alone that is newer than an index without the add-on" "$pub"
# The add-on of an index is signed where the releases are the index's still.
STUB_DIR=$work/stub-devel-addon rsign "$work/m-devel-addon" "$work/signed-devel-addon" >"$work/sign-devel-addon.out" ||
	fail "sign.sh refused the index of a devel add-on alone"
echo "fdroid rolling test: signing and drift of the add-on: ok"
echo "fdroid rolling test: ok"
