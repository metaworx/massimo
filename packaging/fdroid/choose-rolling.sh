#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
#
# Which builds the rolling F-Droid repository holds (AP MobileApp v2.0,
# Block 24): a pure function of the versionCodes of the two rolling builds'
# APKs of one package, the nightly's and the devel's, each a number or `none`
# where its release carries no APK. It is run for the app and, where a release
# carries it, for the add-on. It prints one line for each build the repository
# holds, the nightly first: the flavour, a blank and its role:
#
#   nightly suggested     the nightly build, which is the suggested version
#                         (fdroidserver's CurrentVersionCode)
#   devel unstable        the devel build, above the suggested version, which
#                         F-Droid offers as an unstable update only
#   devel alone           the devel build with no nightly to suggest: the
#                         only version, and none is suggested
#
# The rule:
#   - the nightly's APK is always kept, and it is the suggested version;
#   - the devel's APK is kept only where its versionCode is above the
#     nightly's: equal is the same commit (both are a pure function of the
#     commit), one APK, the nightly's; lower is an older build, which F-Droid
#     would take for the newest and offer as an update that is none, so it is
#     left out, as D176-E leaves out a pre-release older than the newest
#     stable release;
#   - with no nightly APK nothing is suggested (F-Droid marks nothing as
#     unstable) and the devel's APK, if there is one, stands alone; with
#     neither, nothing is printed.
# packaging/fdroid/publish.sh calls it, sign.sh asks again from the releases,
# and the test (test-rolling.sh) calls it with a table.
set -euo pipefail

if [ "$#" -eq 1 ] && { [ "$1" = -h ] || [ "$1" = --help ]; }; then
	echo "usage: choose-rolling.sh <nightly versionCode|none> <devel versionCode|none>" >&2
	exit 2
fi
if [ "$#" -ne 2 ]; then
	echo "usage: choose-rolling.sh <nightly versionCode|none> <devel versionCode|none>" >&2
	exit 2
fi

nightly=$1
devel=$2
for code in "$nightly" "$devel"; do
	if [ "$code" != none ] && ! [[ "$code" =~ ^[0-9]+$ ]]; then
		echo "choose-rolling.sh: $code is no versionCode and not none" >&2
		exit 2
	fi
done

if [ "$nightly" != none ]; then
	printf 'nightly suggested\n'
	# 10#: a code is a decimal number whatever its first digit.
	if [ "$devel" != none ] && [ "$((10#$devel))" -gt "$((10#$nightly))" ]; then
		printf 'devel unstable\n'
	fi
elif [ "$devel" != none ]; then
	printf 'devel alone\n'
fi
