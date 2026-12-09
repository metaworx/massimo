# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
#
# serve_flags <massimo> <api-port> <discovery-port> <update-status-file>:
# sets the array flags to the flags of serve's that make.sh starts it
# with, every one of them that this release's serve -h lists: on loopback
# only, nothing searched beyond it.
#
# serve -h exits non-zero, and make.sh runs under pipefail: the help is
# read into a variable first, so that the pipeline's status is grep's
# (a `serve -h | grep -q` fails for every flag, and serve then searches
# the LAN, as it did on 2026-12-09).
serve_flags() {
	local m=$1 api_port=$2 disc_port=$3 status_file=$4 help
	help=$("$m" serve -h 2>&1 || true)
	knows() { grep -q -- "^ *-$1[ =]" <<<"$help"; }
	flags=(-proxy off -listen "127.0.0.1:$api_port")
	knows discover-target && flags+=(-discover-target "127.0.0.1:$disc_port")
	knows discover-interval && flags+=(-discover-interval 0)
	knows discover-listen && flags+=(-discover-listen 127.0.0.1:0)
	knows update-status && flags+=(-update-status "$status_file")
	return 0
}
