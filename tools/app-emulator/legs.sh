#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
#
# legs.sh <leg>: the test classes of one leg of CI's job Android emulator,
# as the comma-separated list of qualified class names that run.sh takes in
# APP_EMU_CLASS, from legs.txt (tools/app-emulator/README.md, "In CI").
#
#   APP_EMU_CLASS="$(tools/app-emulator/legs.sh 2)" tools/app-emulator/run.sh
set -euo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

if [ "$#" -ne 1 ] || [ -z "$1" ]; then
	echo "usage: legs.sh <leg>" >&2
	exit 2
fi

awk -v leg="$1" '
	/^#/ || NF == 0 { next }
	$1 == "package" { pkg = $2; next }
	$1 == leg ":" {
		for (i = 2; i <= NF; i++) {
			list = list (list == "" ? "" : ",") pkg "." $i
		}
	}
	END {
		if (pkg == "" || list == "") {
			print "legs.sh: no leg " leg " (or no package) in legs.txt" > "/dev/stderr"
			exit 1
		}
		print list
	}
' "$here/legs.txt"
