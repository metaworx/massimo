#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
#
# Signs the project's own F-Droid repository (AP MobileApp v2.0, Block 23;
# packaging/README.md, "The F-Droid repository"): the index publish.sh made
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
set -euo pipefail

FD_PROG=sign.sh
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
# shellcheck source=packaging/fdroid/lib.sh
. "$here/lib.sh"

usage() {
	cat >&2 <<'EOF'
usage: sign.sh --in <dir> --out <dir> --keystore <p12> --cert <fdroid-cert.pem> [--alias <alias>]
               [--app-cert <app-cert.pem>] [--release-key <pem>] [--repo <owner/name>]
               [--repo-url <url>] [--index-asset <file>]

  --in <dir>           what publish.sh --out made: repo/ and apks.tsv
  --out <dir>          <dir>/fdroid/repo is the signed repository, with the APKs, which a site serves,
                       and <dir>/fdroid/apks.tsv the list of the APKs (path under repo/, SHA-256 and the
                       download URL of the release asset), which is not served; <dir>/fdroid must not
                       exist yet
  --keystore <p12>     the PKCS#12 keystore holding the repository key; its password is FDROID_KS_PASS
  --alias <alias>      the key's alias in it (default fdroid)
  --cert <pem>         the committed certificate of the repository key (app/android/signing/fdroid-cert.pem):
                       a keystore whose certificate is another is refused, and nothing is signed
  --app-cert <pem>     the certificate every APK must be signed by (default app/android/signing/app-cert.pem)
  --release-key <pem>  the release key that signs SHA256SUMS (default internal/update/release-key.pem)
  --repo <o/n>         the GitHub repository the releases come from (default metaworx/massimo)
  --repo-url <url>     the repository's address, which the index must carry (default
                       https://massimo.metaworx.ch/fdroid/repo)
  --index-asset <f>    also write the signed index as a tarball, the release asset
                       massimo-fdroid-index.tar.gz, for a site built without the key: fdroid/repo/ without
                       the APKs, and fdroid/apks.tsv, from which the site fetches each APK by its URL and
                       checks its SHA-256

Checked again before it signs: which releases are in it (the releases of --repo are listed here, as
publish.sh lists them, and choose-versions.sh's rule is run on them: apks.tsv must name exactly those,
each by the release asset's own URL; a release published since publish.sh ran fails this, and the run
is made again); every APK of apks.tsv against its release's SHA256SUMS, fetched here and verified with
the release key, the package, the one signer, and its versionCode and versionName, which the index must
carry; the index of fdroid update named by entry.json, with the sum it names, listing those APKs and
no other package, address or request, with timestamps at most 7 days in the past and 1 hour in the
future (the job waits for an approval between the two jobs; after more than 7 days it refuses, and the
whole workflow is run again), the newest stable release as the suggested version (and no other as one)
and no file but the APKs; and no link among the index files, the list and the APKs. Signed: entry.jar
and index-v1.jar, read back with apksigner and jarsigner against --cert.

Needs gh, openssl, python3, keytool, jarsigner, tar and gzip, and the SDK's apksigner and aapt2
(BUILD_TOOLS, or ANDROID_HOME's build-tools/36.0.0).
EOF
	exit 2
}

in=""
out=""
ks=""
alias=fdroid
cert=""
app_cert=$root/app/android/signing/app-cert.pem
release_key=$root/internal/update/release-key.pem
repo=metaworx/massimo
repo_url=https://massimo.metaworx.ch/fdroid/repo
index_asset=""
while [ $# -gt 0 ]; do
	case "$1" in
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
if [ -z "$in" ] || [ -z "$out" ] || [ -z "$ks" ] || [ -z "$cert" ]; then
	usage
fi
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

# 2. The first job's output again, from the releases. WHICH releases first:
# the releases of --repo are listed here, with publish.sh's own list, and
# choose-versions.sh's rule (D176-E) run on them; apks.tsv must name exactly
# the tags that come out, each by the asset's own URL. The first job lists
# the releases too, and it is not trusted with the choice: it could leave the
# newest out, keep only old ones, keep a pre-release the rule drops, or point
# the suggested version at an old release with a known flaw. A release
# published between the two jobs makes the lists differ: that is a refusal,
# and the site then keeps the index made last, which is the cost of not
# trusting the first job.
rows=$(fd_chosen_releases "$repo")
chosen=()
while IFS=$'\t' read -r tag _; do
	chosen+=("$tag")
done <<<"$rows"
declare -A tag_seen=()
listed_tags=()
paths=()
sums=()
tags=()
while IFS=$'\t' read -r path total url; do
	[ -n "$path" ] || continue
	[[ "$path" =~ ^[A-Za-z0-9._-]+\.apk$ ]] || fd_die "apks.tsv names $path, no APK of the repository"
	tag=$(fd_tag_of_url "$url")
	if [ "$url" != "$(fd_asset_url "$repo" "$tag")" ]; then
		fd_die "apks.tsv: $url is not the asset of the release $tag of $repo ($(fd_asset_url "$repo" "$tag"))"
	fi
	[ -z "${tag_seen[$tag]:-}" ] || fd_die "apks.tsv names the release $tag twice"
	tag_seen[$tag]=1
	listed_tags+=("$tag")
	paths+=("$path")
	sums+=("$total")
	tags+=("$tag")
done <"$in/apks.tsv"
[ "${#paths[@]}" -gt 0 ] || fd_die "apks.tsv lists no APK"
if [ "$(printf '%s\n' "${chosen[@]}" | sort)" != "$(printf '%s\n' "${listed_tags[@]}" | sort)" ]; then
	fd_die "apks.tsv names the releases ${listed_tags[*]}, and the rule keeps ${chosen[*]} of the releases of $repo now (a release published since publish.sh ran also fails this: sign again from a new run)"
fi
# Then each APK: the one its release's signed SHA256SUMS name, ours and signed
# by the app's certificate, with the versionCode and versionName that the
# index has to carry; nothing in repo/ is an APK that the list does not name.
repo_in=$in/repo
declare -A code_of_tag=()
declare -A listed=()
: >"$work/versions.tsv"
for i in "${!paths[@]}"; do
	path=${paths[$i]}
	total=${sums[$i]}
	tag=${tags[$i]}
	if [ ! -f "$repo_in/$path" ] || [ -L "$repo_in/$path" ]; then
		fd_die "$path is not a plain file of $repo_in (it is missing, or a link)"
	fi
	want=$(fd_release_sum "$repo" "$tag" "$release_key" "$work/release/$tag")
	got=$(sha256sum "$repo_in/$path" | cut -d' ' -f1)
	if [ "$got" != "$want" ] || [ "$got" != "$total" ]; then
		fd_die "$path has the SHA-256 $got; $tag's signed SHA256SUMS name $want, apks.tsv $total"
	fi
	fd_check_apk "$repo_in/$path" "$app_sum"
	version=$(fd_apk_version "$repo_in/$path")
	read -r code name <<<"$version"
	code_of_tag[$tag]=$code
	printf '%s\t%s\t%s\n' "$path" "$code" "$name" >>"$work/versions.tsv"
	listed[$path]=1
done
for apk in "$repo_in"/*.apk; do
	if [ -e "$apk" ] && [ -z "${listed[$(basename "$apk")]:-}" ]; then
		fd_die "$(basename "$apk") is in $repo_in and not in apks.tsv"
	fi
done
# The suggested version is the newest stable release's, the first stable tag
# of the chosen list, which is newest first; none while no release is stable.
suggested=none
for tag in "${chosen[@]}"; do
	if [[ "$tag" != *-* ]]; then
		suggested=${code_of_tag[$tag]}
		break
	fi
done
python3 -I "$here/check-index.py" --repo "$repo_in" --apks "$in/apks.tsv" --versions "$work/versions.tsv" \
	--suggested "$suggested" --signer "$app_sum" --address "$repo_url" ||
	fd_die "the index is not the one of the releases"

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
while IFS= read -r -d '' f; do
	rel=${f#"$repo_in"/}
	[[ "$rel" =~ ^(icons(-[0-9]+)?|ch\.metaworx\.massimo)/[A-Za-z0-9._/-]+\.(png|jpg|jpeg)$ ]] || continue
	[[ "$rel" != *..* ]] || continue
	mkdir -p "$repo_out/$(dirname "$rel")"
	cp "$f" "$repo_out/$rel"
done < <(find "$repo_in" -mindepth 2 -type f -print0)
cp "$in/apks.tsv" "$stage/fdroid/apks.tsv"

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

# 6. Done: the signed repository, and the index without the APKs.
if [ -n "$index_asset" ]; then
	asset=$work/asset
	mkdir -p "$asset"
	cp -R "$stage/fdroid" "$asset/fdroid"
	for path in "${paths[@]}"; do
		rm -f "$asset/fdroid/repo/$path"
	done
	tar -C "$asset" --sort=name --mtime=@0 --owner=0 --group=0 --numeric-owner -cf - fdroid | gzip -9 -n >"$work/asset.tar.gz"
fi
mkdir -p "$out"
mv "$stage/fdroid" "$out/fdroid"
if [ -n "$index_asset" ]; then
	mv "$work/asset.tar.gz" "$index_asset"
	echo "sign.sh: $index_asset holds the signed index and apks.tsv"
fi
echo "sign.sh: $out/fdroid holds the repository, signed by the certificate $cert_sum: ${#paths[@]} APKs"
