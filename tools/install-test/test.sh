#!/usr/bin/env bash
# The Linux install blocks of docs/install/ run against a published
# release (AP ReaderDocs, Block 15): each scenario of blocks.py in a
# container of its own, systemd its first process, as
# packaging/deb/systemd-test.sh runs its cases. The blocks are read from
# the pages, so a failure names the page and the line.
#
# A block's first lines that are downloads or preparations (blocks.py,
# ONLINE) run with the network; before anything else the container is taken
# off it, and the script stops where massimo runs by then, so that no server
# of the test reaches a LAN, a Cube or GitHub.
#
# Needs Docker, python3, curl and the network. Not run by CI.
#
# usage: tools/install-test/test.sh [<scenario>...]
#   RELEASE=vX.Y.Z-alpha.N  the release; else the newest of the site's apt
#                           suite alpha
#   IMAGE=debian:trixie-slim  the image the containers are built from
#   ROOT=<dir>              another tree's pages
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
root=${ROOT:-$(cd "$here/../.." && pwd)}
image=${IMAGE:-debian:trixie-slim}
scenarios=("$@")
[ ${#scenarios[@]} -gt 0 ] || scenarios=(try service armv6 deb apt)

if [ -z "${RELEASE:-}" ]; then
	# The newest massimo of the apt suite alpha, which takes every more
	# stable release too: the newest the public site serves.
	versions=$(curl -fsSL --retry 3 https://massimo.metaworx.ch/apt/dists/alpha/main/binary-amd64/Packages |
		awk '$1 == "Package:" { p = $2 } $1 == "Version:" && p == "massimo" { print $2 }')
	newest=$(sort -V <<<"$versions" | tail -n 1)
	[ -n "$newest" ] || { echo "install-test: the apt suite alpha names no massimo" >&2; exit 1; }
	RELEASE="v${newest//\~/-}"
fi
echo "install-test: the release $RELEASE, image $image"

work=$(mktemp -d)
names=()
cleanup() {
	for n in "${names[@]}"; do docker rm -f "$n" >/dev/null 2>&1 || true; done
	rm -rf "${work:?}"
}
trap cleanup EXIT

python3 "$here/blocks.py" --root "$root" --out "$work" --tag "$RELEASE"
# The apt scenario compares what apt installed with the release.
printf '%s' "$RELEASE" | sed 's/^v//; s/-/~/' >"$work/want-version"

# systemd as the first process, and no policy-rc.d, which refuses every
# start (packaging/deb/systemd-test.sh); with what the pages take a box to
# have.
tag="massimo-install-test:${image//[:\/]/-}"
docker build -q -t "$tag" - >/dev/null <<DOCKERFILE
FROM $image
RUN apt-get update \\
 && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \\
	systemd systemd-sysv dbus adduser init-system-helpers curl sudo ca-certificates \\
 && rm -rf /var/lib/apt/lists/* /usr/sbin/policy-rc.d
STOPSIGNAL SIGRTMIN+3
CMD ["/sbin/init"]
DOCKERFILE

failed=()
for s in "${scenarios[@]}"; do
	name="massimo-install-$s-$$"
	names+=("$name")
	docker run -d --name "$name" --hostname massimo-test \
		--privileged --cgroupns=private --tmpfs /run --tmpfs /run/lock \
		-v "$work:/test:ro" "$tag" >/dev/null
	state=
	for _ in $(seq 1 60); do
		state=$(docker exec "$name" systemctl is-system-running 2>/dev/null || true)
		case "$state" in running | degraded) break ;; esac
		sleep 0.5
	done
	case "$state" in
	running | degraded) ;;
	*)
		echo "FAIL $s: systemd did not come up ($state)" >&2
		failed+=("$s")
		continue
		;;
	esac
	echo "== $s"
	# apt answers its own question, as the reader of the page does.
	docker exec "$name" sh -c 'echo "APT::Get::Assume-Yes \"true\";" >/apt.conf; cp /test/want-version /want-version; apt-get -qq update'
	ok=1
	docker exec -e RELEASE="$RELEASE" "$name" bash -c "cat /test/prelude.sh /test/$s.online.sh | bash" || ok=
	if ! docker exec "$name" bash /test/guard.sh; then
		echo "install-test: stopped at $s: massimo ran with the network on" >&2
		exit 1
	fi
	docker network disconnect bridge "$name"
	if [ -n "$ok" ]; then
		docker exec -e RELEASE="$RELEASE" "$name" bash -c "cat /test/prelude.sh /test/$s.offline.sh | bash" || ok=
	fi
	if [ -z "$ok" ]; then
		failed+=("$s")
		docker exec "$name" journalctl -u massimo.service --no-pager -o cat 2>/dev/null | tail -10 || true
	else
		echo "ok $s"
	fi
	docker rm -f "$name" >/dev/null
done

if [ ${#failed[@]} -gt 0 ]; then
	echo "install-test: failed: ${failed[*]}" >&2
	exit 1
fi
echo "install test: ok ($RELEASE)"
