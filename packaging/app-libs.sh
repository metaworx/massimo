#!/usr/bin/env bash
# The native libraries of an APK or an AAB of the apps (AP MobileApp v2.0,
# Block 7, D204-J). The server on the phone is the add-on's, Massimo Server:
# the app holds no library of the core, and the add-on holds it, for the ABIs
# the .aar was bound for. build.yml checks the unsigned files of a release
# and of a rolling build with it, ci.yml the debug and release builds.
#
#   app-libs.sh none <file>...
#       fails where a file holds libgojni.so, the core's library, for any ABI
#   app-libs.sh core <abi>[,<abi>...] <file>...
#       fails where a file lacks libgojni.so of an ABI named, or holds a
#       native library of an ABI not named: arm64-v8a alone for a release
#
# A file is an APK (lib/<abi>/) or an AAB (base/lib/<abi>/), listed with
# unzip; one that cannot be listed fails.
set -euo pipefail

die() {
	echo "::error::app-libs: $*" >&2
	exit 1
}
usage() {
	echo "usage: app-libs.sh none <file>... | core <abi>[,<abi>...] <file>..." >&2
	exit 2
}

mode="${1:-}"
want=""
case "$mode" in
none) shift ;;
core)
	[ "$#" -ge 2 ] || usage
	[[ $2 =~ ^[a-z0-9_-]+(,[a-z0-9_-]+)*$ ]] || usage
	want="$(tr ',' '\n' <<<"$2" | LC_ALL=C sort -u | paste -sd, -)"
	shift 2
	;;
*) usage ;;
esac
[ "$#" -ge 1 ] || usage

for f in "$@"; do
	names="$(unzip -Z1 "$f")" || die "$f cannot be listed"
	if [ "$mode" = none ]; then
		core="$(grep -E '(^|/)lib/[^/]+/libgojni\.so$' <<<"$names" || true)"
		[ -z "$core" ] || die "$f holds the core's library, which the add-on Massimo Server alone carries: ${core//$'\n'/, }"
		echo "app-libs: $f holds no library of the core"
		continue
	fi
	libs="$(grep -E '^(base/)?lib/[^/]+/[^/]+$' <<<"$names" || true)"
	have="$(sed -E 's,^(base/)?lib/([^/]+)/.*,\2,' <<<"$libs" | LC_ALL=C sort -u | paste -sd, -)"
	[ "$have" = "$want" ] || die "$f holds native libraries for ${have:-no ABI}, and not for ${want} alone"
	for abi in ${want//,/ }; do
		grep -qE "^(base/)?lib/${abi}/libgojni\.so$" <<<"$libs" || die "$f holds no lib/${abi}/libgojni.so, the core's library"
	done
	echo "app-libs: $f holds the core's library for ${want} alone"
done
