# shellcheck shell=bash
# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
#
# What publish.sh and sign.sh share (AP MobileApp v2.0, Block 23): the checks
# of a release's app. A sourced library, so it sets no shell option; the
# script that sources it sets FD_PROG, the name its messages carry, and has
# run `set -euo pipefail`. Both scripts check a release's APK with these
# functions, publish.sh where it makes the repository and sign.sh again, in
# the job that holds the key, from the release itself.

# The one app the repository holds, and the asset it is on every release.
FD_PACKAGE=ch.metaworx.massimo
FD_APK=massimo-android.apk

# This directory, where choose-versions.sh is.
FD_LIB_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)

# The version tags that are numbered releases (the shape of app-version.sh,
# apt's publish.sh and the site's build.sh): release/devel and
# release/nightly are not.
FD_TAG_RE='^v[0-9]+\.[0-9]+\.[0-9]+(-[a-z][a-z0-9]*\.[0-9]+)?$'

fd_die() {
	echo "${FD_PROG:-fdroid}: $*" >&2
	exit 1
}

# fd_hex: lower-case hex without colons or blanks, as the tools print a
# digest, read from standard input.
fd_hex() { tr -d ': \t' | tr 'A-F' 'a-f'; }

# fd_cert_sha256 <pem>: the SHA-256 of a PEM certificate's DER form, the way
# apksigner and keytool name a signer. Dies on a file that is no certificate.
fd_cert_sha256() {
	local der
	der="$(mktemp)"
	if ! openssl x509 -in "$1" -outform DER >"$der" 2>/dev/null || [ ! -s "$der" ]; then
		rm -f "$der"
		fd_die "$1 is not a PEM certificate"
	fi
	sha256sum "$der" | cut -d' ' -f1
	rm -f "$der"
}

# fd_require_rsa <pem>: the index-v1 jar is signed with SHA1withRSA, which
# only an RSA key makes.
fd_require_rsa() {
	local text
	# Not a pipe into grep -q: grep stops at its first match, and openssl,
	# still writing, would be killed and fail the pipeline under pipefail.
	text=$(openssl x509 -in "$1" -noout -text 2>/dev/null) || text=""
	grep -q 'Public Key Algorithm: rsaEncryption' <<<"$text" || fd_die "$1 is not the certificate of an RSA key"
}

# fd_build_tools: the SDK's build-tools directory, as app-sign.sh finds it.
fd_build_tools() {
	printf '%s\n' "${BUILD_TOOLS:-${ANDROID_HOME:?neither BUILD_TOOLS nor ANDROID_HOME is set}/build-tools/36.0.0}"
}

# fd_asset_url <repo> <tag>: where a release's app is downloaded from. The one
# form the scripts write and accept, so that no other address, and no other
# repository's release, stands in apks.tsv: the strict tag shape needs no
# escaping in it.
fd_asset_url() {
	printf 'https://github.com/%s/releases/download/%s/%s\n' "$1" "$2" "$FD_APK"
}

# fd_tag_of_url <download URL of a release asset>: the release's tag, the
# directory above the asset's name, which the strict tag shape lets stand
# in a URL. Whether the URL is the asset's own is fd_asset_url's to say.
fd_tag_of_url() {
	local dir tag
	dir="${1%/*}"
	tag="${dir##*/}"
	[[ "$tag" =~ $FD_TAG_RE ]] || fd_die "$1 is not the asset of a numbered release"
	printf '%s\n' "$tag"
}

# fd_chosen_releases <repo>: the releases the repository holds, one a line,
# the tag and the download URL of its app, a tab between, the newest first.
# publish.sh makes the repository from them and sign.sh asks again, so that
# the job that holds the key does not take its list of releases from the one
# that made the index: both list the numbered releases of <repo> that are no
# draft and carry the app, and run choose-versions.sh (D176-E) on their tags.
# A release published between the two runs can make them differ, which is
# the second one's refusal: the site then keeps the index made last.
fd_chosen_releases() {
	local repo="$1" rows tags chosen tag
	rows=$(gh api --paginate "repos/$repo/releases?per_page=100" --jq '.[] | select(.draft | not) | select(.tag_name | test("^v[0-9]+\\.[0-9]+\\.[0-9]+(-[a-z][a-z0-9]*\\.[0-9]+)?$")) | select(any(.assets[]; .name == "massimo-android.apk")) | .tag_name') ||
		fd_die "the releases of $repo are not listed"
	[ -n "$rows" ] || fd_die "no release of $repo carries $FD_APK"
	tags=()
	while IFS= read -r tag; do
		[ -z "$tag" ] || tags+=("$tag")
	done <<<"$rows"
	chosen=$("$FD_LIB_DIR/choose-versions.sh" "${tags[@]}") || fd_die "choose-versions.sh failed"
	[ -n "$chosen" ] || fd_die "no release is chosen"
	while IFS= read -r tag; do
		printf '%s\t%s\n' "$tag" "$(fd_asset_url "$repo" "$tag")"
	done <<<"$chosen"
}

# fd_release_sum <repo> <tag> <release key> <dir>: downloads a release's
# SHA256SUMS and its signature into <dir>, verifies the signature against
# the release key (the Ed25519 key of internal/update/release-key.pem, as
# release.yml's app-publish does), and prints the SHA-256 the file names
# for the app, exactly one.
fd_release_sum() {
	local repo="$1" tag="$2" key="$3" dir="$4" lines
	mkdir -p "$dir"
	gh release download "$tag" --repo "$repo" --pattern SHA256SUMS --pattern SHA256SUMS.sig \
		--dir "$dir" --clobber >/dev/null || fd_die "$tag: SHA256SUMS and its signature not downloaded"
	if [ ! -s "$dir/SHA256SUMS" ] || [ ! -s "$dir/SHA256SUMS.sig" ]; then
		fd_die "$tag: the release has no SHA256SUMS with a signature"
	fi
	base64 -d "$dir/SHA256SUMS.sig" >"$dir/sig.bin" 2>/dev/null || fd_die "$tag: SHA256SUMS.sig is no base64"
	openssl pkeyutl -verify -pubin -inkey "$key" -rawin -in "$dir/SHA256SUMS" -sigfile "$dir/sig.bin" >/dev/null 2>&1 ||
		fd_die "$tag: the signature of SHA256SUMS is not the release key's"
	# sha256sum's line: the sum, a blank, a blank or a star, the name.
	lines="$(grep -E "^[0-9a-f]{64} [ *]${FD_APK//./\\.}\$" "$dir/SHA256SUMS" || true)"
	[ "$(grep -c . <<<"$lines")" -eq 1 ] || fd_die "$tag: SHA256SUMS does not name $FD_APK exactly once"
	printf '%s\n' "${lines%% *}"
}

# fd_check_apk <apk> <the SHA-256 of the app certificate>: the file is an
# APK of the app, with one signer, which is the committed certificate, and
# the v3 signature the app's minSdk 26 reads (app-sign.sh signs it so).
fd_check_apk() {
	local apk="$1" want="$2" bt pkg report signers got
	bt="$(fd_build_tools)"
	pkg="$("$bt/aapt2" dump packagename "$apk" 2>/dev/null)" || fd_die "$apk: aapt2 does not read the package"
	[ "$pkg" = "$FD_PACKAGE" ] || fd_die "$apk is the package ${pkg:-unnamed}, not $FD_PACKAGE"
	report="$("$bt/apksigner" verify --min-sdk-version 26 --verbose --print-certs "$apk" 2>&1)" ||
		fd_die "$apk: apksigner does not verify it"
	signers="$(grep -c '^Signer #[0-9]* certificate SHA-256 digest:' <<<"$report" || true)"
	[ "$signers" = 1 ] || fd_die "$apk has ${signers:-no} signers; one is the app's"
	grep -qx 'Verified using v3 scheme (APK Signature Scheme v3): true' <<<"$report" ||
		fd_die "$apk carries no v3 signature"
	got="$(sed -n 's/^Signer #1 certificate SHA-256 digest: //p' <<<"$report" | fd_hex)"
	[ "$got" = "$want" ] || fd_die "$apk is signed by the certificate ${got:-none}, not the app's ($want)"
}

# fd_apk_version <apk>: "<versionCode> <versionName>" of an APK.
fd_apk_version() {
	local badging line
	# aapt2's output is read whole: sed stops at the package line, and
	# aapt2, still writing the rest to a pipe, would be killed by it.
	badging=$("$(fd_build_tools)/aapt2" dump badging "$1" 2>/dev/null) || fd_die "$1: aapt2 does not read it"
	line=$(sed -n "/^package: /{s/^package: name='[^']*' versionCode='\([0-9]*\)' versionName='\([^']*\)'.*/\1 \2/p;q;}" <<<"$badging")
	[ -n "$line" ] || fd_die "$1: no versionCode and versionName"
	printf '%s\n' "$line"
}
