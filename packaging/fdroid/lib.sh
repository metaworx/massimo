# shellcheck shell=bash
# shellcheck disable=SC2034  # the profile's variables are read by publish.sh and sign.sh
# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
#
# What publish.sh and sign.sh share (AP MobileApp v2.0, Blocks 23, 24 and 7):
# the checks of a release's app and of its add-on, Massimo Server. A sourced library, so it sets no shell option; the
# script that sources it sets FD_PROG, the name its messages carry, and has
# run `set -euo pipefail`. Both scripts check a release's APK with these
# functions, publish.sh where it makes the repository and sign.sh again, in
# the job that holds the key, from the release itself.
#
# There are two repositories and one set of checks: the NUMBERED one, the app
# ch.metaworx.massimo from the numbered releases, and the ROLLING one, the app
# ch.metaworx.massimo.nightly from the two rolling releases, release/nightly
# and release/devel. fd_profile <kind> sets what differs between them, and every
# check is the same code, so that no check of the one is a copy that a change
# to the other can leave behind.
#
# Each holds two packages: the app and, from the first release that carries it,
# the add-on Massimo Server, <app's id>.server, which the same key signs and
# which has the release's versionCode. A release without the add-on is as good
# as one with it: the app is listed, the add-on is not. The choice of the
# releases (choose-versions.sh, choose-rolling.sh) is made for each package
# from the releases that carry it, since Android installs no older version over
# a newer one; an add-on is taken only from a release that carries the app too,
# and the add-on of a release where both are chosen has the app's versionCode.

# The profile of a repository kind (--kind of publish.sh and sign.sh). The
# paths are relative to the repository's root; a script that is given no option
# for one takes the kind's own.
fd_profile() {
	case "${1:-}" in
	numbered)
		FD_KIND=numbered
		# The app and its add-on, and the asset each is on a release.
		FD_PACKAGE=ch.metaworx.massimo
		FD_APK=massimo-android.apk
		FD_ADDON_PACKAGE=ch.metaworx.massimo.server
		FD_ADDON_APK=massimo-server-android.apk
		FD_ALIAS=fdroid
		FD_CERT_REL=app/android/signing/fdroid-cert.pem
		FD_APP_CERT_REL=app/android/signing/app-cert.pem
		FD_RELEASE_KEY_REL=internal/update/release-key.pem
		FD_REPO_URL=https://massimo.metaworx.ch/fdroid/repo
		FD_REPO_NAME=Massimo
		FD_REPO_DESCRIPTION='The Massimo app for Android, released by the Massimo project: https://massimo.metaworx.ch'
		FD_METADATA_REL=app/android/fastlane/metadata/android
		FD_ADDON_METADATA_REL=app/android/server/fastlane/metadata/android
		FD_INDEX_ASSET=massimo-fdroid-index.tar.gz
		# What the other kind has, which this kind must never be given.
		FD_OTHER_CERT_REL=app/android/signing/fdroid-rolling-cert.pem
		FD_OTHER_APP_CERT_REL=app/android/signing/rolling-cert.pem
		FD_OTHER_RELEASE_KEY_REL=internal/update/rolling-key.pem
		;;
	rolling)
		FD_KIND=rolling
		# The nightly app, an app of its own beside the release (its own
		# package id, signed by the rolling app key), and its add-on. A build's
		# assets are massimo-android-<flavour>.apk and
		# massimo-server-android-<flavour>.apk (fd_rolling_asset), so FD_APK
		# and FD_ADDON_APK are empty here. The key's
		# secrets in the workflow are MASSIMO_FDROID_ROLLING_KEYSTORE and its
		# password: the workflow gives them to sign.sh as --keystore and as
		# FDROID_KS_PASS, as it does for the numbered repository's.
		FD_PACKAGE=ch.metaworx.massimo.nightly
		FD_APK=""
		FD_ADDON_PACKAGE=ch.metaworx.massimo.nightly.server
		FD_ADDON_APK=""
		FD_ALIAS=fdroid-rolling
		FD_CERT_REL=app/android/signing/fdroid-rolling-cert.pem
		FD_APP_CERT_REL=app/android/signing/rolling-cert.pem
		FD_RELEASE_KEY_REL=internal/update/rolling-key.pem
		FD_REPO_URL=https://massimo.metaworx.ch/fdroid/rolling/repo
		FD_REPO_NAME='Massimo rolling'
		FD_REPO_DESCRIPTION='The nightly and devel builds of the Massimo app for Android, built from the newest code and signed with a key of their own, for testing: https://massimo.metaworx.ch'
		FD_METADATA_REL=packaging/fdroid/rolling/metadata/android
		FD_ADDON_METADATA_REL=packaging/fdroid/rolling/server/metadata/android
		FD_INDEX_ASSET=massimo-fdroid-rolling-index.tar.gz
		FD_OTHER_CERT_REL=app/android/signing/fdroid-cert.pem
		FD_OTHER_APP_CERT_REL=app/android/signing/app-cert.pem
		FD_OTHER_RELEASE_KEY_REL=internal/update/release-key.pem
		;;
	*)
		fd_die "--kind ${1:-} is not numbered or rolling"
		;;
	esac
}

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

# What a script that never calls fd_profile has: the numbered repository's.
fd_profile numbered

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

# fd_asset_name <package>: the asset of a numbered release that is the
# package's APK, the app's or the add-on's.
fd_asset_name() {
	if [ "$1" = "$FD_ADDON_PACKAGE" ]; then
		printf '%s\n' "$FD_ADDON_APK"
	else
		printf '%s\n' "$FD_APK"
	fi
}

# fd_package_of_apk <file name>: which of the repository's two packages the
# file <package>_<versionCode>.apk is, by its name; fails, printing nothing,
# for a name of neither. What the APK itself is, fd_check_apk says.
fd_package_of_apk() {
	local pkg
	[[ "$1" =~ ^(.+)_[0-9]+\.apk$ ]] || return 1
	pkg=${BASH_REMATCH[1]}
	[ "$pkg" = "$FD_PACKAGE" ] || [ "$pkg" = "$FD_ADDON_PACKAGE" ] || return 1
	printf '%s\n' "$pkg"
}

# fd_asset_url <repo> <tag> [<asset>]: where a release's app (or add-on) is
# downloaded from. The one form the scripts write and accept, so that no other
# address, and no other repository's release, stands in apks.tsv: the strict tag
# shape needs no escaping in it.
fd_asset_url() {
	printf 'https://github.com/%s/releases/download/%s/%s\n' "$1" "$2" "${3:-$FD_APK}"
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

# fd_chosen_releases <repo> [<package>]: the releases the repository holds of
# a package (the app by default, else the add-on), one a line, the tag and the
# download URL of its APK, a tab between, the newest first. publish.sh makes the
# repository from them and sign.sh asks again, so that the job that holds the
# key does not take its list of releases from the one that made the index: both
# list the numbered releases of <repo> that are no draft and carry the app (and,
# for the add-on, the add-on too), and run choose-versions.sh (D176-E) on their
# tags. No release with the app is a fault; no release with the add-on prints
# nothing, as every release before the first add-on does. A release published
# between the two runs can make them differ, which is the second one's refusal:
# the site then keeps the index made last.
fd_chosen_releases() {
	local repo="$1" package="${2:-$FD_PACKAGE}" asset rows tags chosen tag
	asset=$(fd_asset_name "$package")
	rows=$(gh api --paginate "repos/$repo/releases?per_page=100" --jq '.[] | select(.draft | not) | select(.tag_name | test("^v[0-9]+\\.[0-9]+\\.[0-9]+(-[a-z][a-z0-9]*\\.[0-9]+)?$")) | select(any(.assets[]; .name == "massimo-android.apk")) | select(any(.assets[]; .name == "'"$asset"'")) | .tag_name') ||
		fd_die "the releases of $repo are not listed"
	if [ -z "$rows" ]; then
		[ "$package" != "$FD_PACKAGE" ] || fd_die "no release of $repo carries $FD_APK"
		return 0
	fi
	tags=()
	while IFS= read -r tag; do
		[ -z "$tag" ] || tags+=("$tag")
	done <<<"$rows"
	chosen=$("$FD_LIB_DIR/choose-versions.sh" "${tags[@]}") || fd_die "choose-versions.sh failed"
	[ -n "$chosen" ] || fd_die "no release is chosen"
	while IFS= read -r tag; do
		printf '%s\t%s\n' "$tag" "$(fd_asset_url "$repo" "$tag" "$asset")"
	done <<<"$chosen"
}

# fd_release_sum <repo> <tag> <release key> <dir> [<asset>]: downloads a
# release's SHA256SUMS and its signature into <dir>, verifies the signature
# against the release key (an Ed25519 key: internal/update/release-key.pem, or
# rolling-key.pem for a rolling release, as release.yml's jobs sign with them),
# and prints the SHA-256 the file names for the asset (the numbered release's
# app, or the one given), exactly one.
fd_release_sum() {
	local repo="$1" tag="$2" key="$3" dir="$4" asset="${5:-$FD_APK}" lines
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
	lines="$(grep -E "^[0-9a-f]{64} [ *]${asset//./\\.}\$" "$dir/SHA256SUMS" || true)"
	[ "$(grep -c . <<<"$lines")" -eq 1 ] || fd_die "$tag: SHA256SUMS does not name $asset exactly once"
	printf '%s\n' "${lines%% *}"
}

# fd_check_apk <apk> <the SHA-256 of the app certificate> [<package>]: the file
# is an APK of the package (the app by default, else the add-on), with one
# signer, which is the committed certificate, and the v3 signature the app's
# minSdk 26 reads (app-sign.sh signs it so).
fd_check_apk() {
	local apk="$1" want="$2" package="${3:-$FD_PACKAGE}" bt pkg report signers got
	bt="$(fd_build_tools)"
	pkg="$("$bt/aapt2" dump packagename "$apk" 2>/dev/null)" || fd_die "$apk: aapt2 does not read the package"
	[ "$pkg" = "$package" ] || fd_die "$apk is the package ${pkg:-unnamed}, not $package"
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

# fd_key_id <pem>: the SHA-256 of a PEM certificate's DER form, or, where the
# file is a PEM public key, of its DER form: what names a key or a certificate.
fd_key_id() {
	local der
	der="$(mktemp)"
	if ! { openssl x509 -in "$1" -outform DER >"$der" 2>/dev/null && [ -s "$der" ]; } &&
		! { openssl pkey -pubin -in "$1" -outform DER >"$der" 2>/dev/null && [ -s "$der" ]; }; then
		rm -f "$der"
		fd_die "$1 is neither a PEM certificate nor a PEM public key"
	fi
	sha256sum "$der" | cut -d' ' -f1
	rm -f "$der"
}

# fd_spki_id <pem>: the SHA-256 of the SubjectPublicKeyInfo of a PEM certificate
# or of a PEM public key: the public key alone, so that a certificate issued
# again over the same key has the id the first one had.
fd_spki_id() {
	local der
	der="$(mktemp)"
	if ! { openssl x509 -in "$1" -pubkey -noout 2>/dev/null | openssl pkey -pubin -outform DER >"$der" 2>/dev/null && [ -s "$der" ]; } &&
		! { openssl pkey -pubin -in "$1" -outform DER >"$der" 2>/dev/null && [ -s "$der" ]; }; then
		rm -f "$der"
		fd_die "$1 is neither a PEM certificate nor a PEM public key"
	fi
	sha256sum "$der" | cut -d' ' -f1
	rm -f "$der"
}

# fd_not_other_kind <option> <given file> <the other kind's committed file>:
# the key or certificate given is not the one the OTHER repository kind has
# committed, where that file is there, and has not its public key either: a
# certificate issued again over the other kind's private key has a digest of
# its own, and the key is the same. Two repositories, two keys of each
# kind: a call that gives the rolling repository the numbered key (a wrong
# path in a workflow, a secret in the wrong place) is refused before anything
# is signed or trusted, besides the checks that a keystore, an APK and a
# SHA256SUMS each hold to the key of their own kind.
fd_not_other_kind() {
	[ -f "$3" ] || return 0
	[ "$(fd_key_id "$2")" != "$(fd_key_id "$3")" ] ||
		fd_die "$1 $2 is the other repository's ($3), which the $FD_KIND repository must not use"
	[ "$(fd_spki_id "$2")" != "$(fd_spki_id "$3")" ] ||
		fd_die "$1 $2 has the public key of the other repository's ($3), which the $FD_KIND repository must not use"
}

# fd_fetch_apk <repo> <tag> <asset> <release key> <app certificate SHA-256> <dir> [<package>]:
# a release's APK into <dir>, held to what the release's signed SHA256SUMS
# name, to the package (the app's by default), to the one signer and to the v3
# signature; prints its SHA-256. Both repositories' APKs, in publish.sh, and the
# APKs sign.sh gets from a release again, are fetched and held so.
fd_fetch_apk() {
	local repo="$1" tag="$2" asset="$3" key="$4" app_sum="$5" d="$6" package="${7:-$FD_PACKAGE}" want got
	mkdir -p "$d"
	gh release download "$tag" --repo "$repo" --pattern "$asset" --dir "$d" --clobber >/dev/null ||
		fd_die "$tag: $asset not downloaded"
	want=$(fd_release_sum "$repo" "$tag" "$key" "$d" "$asset")
	got=$(sha256sum "$d/$asset" | cut -d' ' -f1)
	[ "$got" = "$want" ] || fd_die "$tag: $asset has the SHA-256 $got, SHA256SUMS names $want"
	fd_check_apk "$d/$asset" "$app_sum" "$package"
	printf '%s\n' "$got"
}

# The rolling repository's two builds, each the one release of its name: the
# release release/<flavour>, replaced in place by every build, with the assets
# massimo-android-<flavour>.apk and, where the build made the add-on,
# massimo-server-android-<flavour>.apk. nightly comes first, as the suggested
# version.
FD_ROLLING_FLAVOURS=(nightly devel)

fd_rolling_tag() { printf 'release/%s\n' "$1"; }
# fd_rolling_asset <flavour> [<package>]: the asset of the app (by default) or of
# the add-on.
fd_rolling_asset() {
	if [ "${2:-}" = "$FD_ADDON_PACKAGE" ]; then
		printf 'massimo-server-android-%s.apk\n' "$1"
	else
		printf 'massimo-android-%s.apk\n' "$1"
	fi
}

# fd_rolling_carriers <repo> [<package>]: the flavours whose rolling release is
# no draft and carries the app's APK together with SHA256SUMS and its signature,
# and for the add-on its APK too, one a line, nightly first. A release with one
# of these missing is passed over: it is between two builds (the files of a
# build are replaced one by one), or the build made no APK. publish.sh makes the
# repository from them and sign.sh asks again, to see whether the releases have
# moved on since.
fd_rolling_carriers() {
	local repo="$1" package="${2:-$FD_PACKAGE}" rows flavour also=""
	if [ "$package" = "$FD_ADDON_PACKAGE" ]; then
		# shellcheck disable=SC2016  # the jq program's variables
		also=' and ($n | index("massimo-server-android-" + $f + ".apk")) != null'
	fi
	# shellcheck disable=SC2016  # the jq program's variables
	rows=$(gh api --paginate "repos/$repo/releases?per_page=100" --jq '.[] | select(.draft | not) | select(.tag_name | test("^release/(nightly|devel)$")) | (.tag_name | sub("^release/"; "")) as $f | (.assets | map(.name)) as $n | select(($n | index("SHA256SUMS")) != null and ($n | index("SHA256SUMS.sig")) != null and ($n | index("massimo-android-" + $f + ".apk")) != null'"$also"') | $f') ||
		fd_die "the releases of $repo are not listed"
	for flavour in "${FD_ROLLING_FLAVOURS[@]}"; do
		if grep -qxF "$flavour" <<<"$rows"; then
			printf '%s\n' "$flavour"
		fi
	done
}

# fd_rolling_choose <nightly versionCode|none> <devel versionCode|none>: the
# builds the repository holds, one line a build (choose-rolling.sh's rule).
fd_rolling_choose() {
	"$FD_LIB_DIR/choose-rolling.sh" "$1" "$2" || fd_die "choose-rolling.sh failed"
}
