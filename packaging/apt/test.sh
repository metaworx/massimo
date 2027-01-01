#!/usr/bin/env bash
# The apt repository built from dist/ with a throwaway key, verified, and
# installed from in a Debian container (`make apt-test`, CI's "Debian
# package" job): proves the repository's shape, the signature and the
# keyring package without any key of the project's, and the site that
# packaging/site/build.sh makes of it, from the repository and from its
# index asset. Needs gpg, apt-ftparchive, curl and docker on the host, and
# the packages of `make packages` in dist/.
set -euo pipefail

root=$(cd "$(dirname "$0")/../.." && pwd)
image=${1:-debian:trixie-slim}
work=$(mktemp -d)
trap 'rm -rf "${work:?}"' EXIT

export GNUPGHOME=$work/gnupg
mkdir -m 700 "$GNUPGHOME"
gpg --batch --quiet --quick-gen-key --passphrase '' 'Massimo CI <ci@example.invalid>' rsa3072 sign 1d
key=$(gpg --list-keys --with-colons | awk -F: '/^fpr/ { print $10; exit }')
# The rolling suites' key, a second throwaway one.
gpg --batch --quiet --quick-gen-key --passphrase '' 'Massimo CI rolling <ci-rolling@example.invalid>' rsa3072 sign 1d
rolling_key=$(gpg --list-keys --with-colons 'Massimo CI rolling' | awk -F: '/^fpr/ { print $10; exit }')
gpg --armor --export "$key" >"$work/archive.asc"
gpg --armor --export "$rolling_key" >"$work/rolling.asc"

# publish.sh signs only with the committed key of the suites' kind:
# neither throwaway key is one, and the numbered key signs no rolling
# suite. The test's publish names both throwaway keys as the committed.
if "$root/packaging/apt/publish.sh" --out "$work/refused" --key "$key" --from "$root/dist" --channel alpha >/dev/null 2>&1; then
	echo "FAIL: publish.sh signed with a key that is not the committed one" >&2
	exit 1
fi
publish() {
	"$root/packaging/apt/publish.sh" --archive-key "$work/archive.asc" --rolling-archive-key "$work/rolling.asc" "$@"
}
if publish --out "$work/refused" --key "$key" --from "$root/dist" --channel devel >/dev/null 2>&1; then
	echo "FAIL: publish.sh signed the rolling suite devel with the numbered suites' key" >&2
	exit 1
fi
[ ! -e "$work/refused/apt/dists" ] || {
	echo "FAIL: a refused publish.sh left suites behind" >&2
	exit 1
}

publish --out "$work/site" --key "$key" --from "$root/dist" --channel alpha --index-asset "$work/index.tar.gz"

# The suite verifies against the exported key, as apt will check it.
gpg --export "$key" >"$work/keyring.gpg"
gpgv --keyring "$work/keyring.gpg" "$work/site/apt/dists/alpha/InRelease" 2>/dev/null || {
	echo "FAIL: InRelease does not verify" >&2
	exit 1
}
for f in apt/massimo.asc apt/massimo-rolling.asc apt/massimo-archive-keyring.deb apt/massimo.sources \
	apt/dists/alpha/Release.gpg apt/dists/alpha/main/binary-amd64/Packages.gz apt/dists/alpha/main/binary-armhf/Packages; do
	[ -s "$work/site/$f" ] || {
		echo "FAIL: $f missing" >&2
		exit 1
	}
done

# The index asset: the signed suites as the site has them, and pool.tsv
# naming every package of the pool with its sum; a --from directory's
# packages are in the tarball itself.
mkdir "$work/index"
tar -C "$work/index" -xzf "$work/index.tar.gz"
for f in apt/dists/alpha/InRelease apt/massimo.asc apt/massimo-rolling.asc apt/massimo.sources apt/massimo-archive-keyring.deb apt/pool.tsv; do
	[ -s "$work/index/$f" ] || {
		echo "FAIL: the index asset lacks $f" >&2
		exit 1
	}
done
cmp -s "$work/index/apt/dists/alpha/InRelease" "$work/site/apt/dists/alpha/InRelease" || {
	echo "FAIL: the index asset's InRelease is not the site's" >&2
	exit 1
}
pool=$(cd "$work/site/apt" && find pool -name '*.deb' | sort)
if [ "$(cut -f1 "$work/index/apt/pool.tsv" | sort)" != "$pool" ]; then
	echo "FAIL: pool.tsv does not list the pool" >&2
	exit 1
fi
while IFS=$'\t' read -r path sum url; do
	if [ "$url" != included ] || [ "$(sha256sum "$work/index/apt/$path" | cut -d' ' -f1)" != "$sum" ]; then
		echo "FAIL: pool.tsv's $path ($url) is not the package in the tarball" >&2
		exit 1
	fi
done <"$work/index/apt/pool.tsv"

# The site, built from the repository and again from its index asset
# alone, as a run of main builds it: the same suites and pool, the suite
# alpha in what build.sh says (the pages that name the suites are the docs',
# which --no-docs leaves out), and the pages of packaging/site, the privacy
# policy and the stylesheet as they are.
built=$("$root/packaging/site/build.sh" --out "$work/pages" --apt "$work/site/apt" --no-fdroid --no-docs --no-rolling)
built_index=$("$root/packaging/site/build.sh" --out "$work/pages-index" --apt-index "$work/index.tar.gz" --no-fdroid --no-docs --no-rolling)
printf '%s\n%s\n' "$built" "$built_index"
for said in "$built" "$built_index"; do
	grep -qF '(suites: alpha;' <<<"$said" || {
		echo "FAIL: build.sh does not build the site with the suite alpha" >&2
		exit 1
	}
done
for d in pages pages-index; do
	cmp -s "$work/site/apt/dists/alpha/InRelease" "$work/$d/apt/dists/alpha/InRelease" || {
		echo "FAIL: $d's InRelease is not the repository's" >&2
		exit 1
	}
	if [ "$(cd "$work/$d/apt" && find pool -name '*.deb' | sort)" != "$pool" ]; then
		echo "FAIL: $d's pool is not the repository's" >&2
		exit 1
	fi
	for f in site.css docs.js; do
		cmp -s "$root/packaging/site/$f" "$work/$d/$f" || {
			echo "FAIL: $d's $f is not packaging/site's" >&2
			exit 1
		}
	done
done
index=$(<"$work/pages/index.html")
if grep -qF '{{' <<<"$index"; then
	echo "FAIL: index.html keeps a placeholder" >&2
	exit 1
fi
cmp -s "$root/packaging/site/privacy.html" "$work/pages/privacy.html" || {
	echo "FAIL: privacy.html is not packaging/site's" >&2
	exit 1
}
grep -qx 'URIs: https://massimo.metaworx.ch/apt' "$work/site/apt/massimo.sources" || {
	echo "FAIL: massimo.sources does not name https://massimo.metaworx.ch/apt" >&2
	exit 1
}
grep -q '^Package: massimo-archive-keyring$' "$work/site/apt/dists/alpha/main/binary-arm64/Packages" || {
	echo "FAIL: the keyring package is not listed for arm64" >&2
	exit 1
}

# The keyring package carries both keys, one file each, as the committed
# public halves have them.
dpkg-deb -x "$work/site/apt/massimo-archive-keyring.deb" "$work/keyring-pkg"
for k in archive:massimo-archive-keyring rolling:massimo-rolling-archive-keyring; do
	gpg --dearmor <"$work/${k%%:*}.asc" >"$work/${k%%:*}.gpg"
	cmp -s "$work/${k%%:*}.gpg" "$work/keyring-pkg/usr/share/keyrings/${k#*:}.gpg" || {
		echo "FAIL: the keyring package's ${k#*:}.gpg is not the ${k%%:*} key" >&2
		exit 1
	}
done

# A rolling suite, devel, signed with the rolling key alone; and the site
# assembled from the numbered index and the rolling one, as a run of main
# builds it, leaving out the rolling suite nightly, whose index is missing.
publish --out "$work/rolling" --key "$rolling_key" --from "$root/dist" --channel devel --index-asset "$work/devel-index.tar.gz" >/dev/null
gpgv --keyring "$work/rolling.gpg" "$work/rolling/apt/dists/devel/InRelease" 2>/dev/null || {
	echo "FAIL: devel's InRelease does not verify with the rolling key" >&2
	exit 1
}
if gpgv --keyring "$work/archive.gpg" "$work/rolling/apt/dists/devel/InRelease" 2>/dev/null; then
	echo "FAIL: devel's InRelease verifies with the numbered suites' key" >&2
	exit 1
fi
grep -qx 'Signed-By: /usr/share/keyrings/massimo-rolling-archive-keyring.gpg' "$work/rolling/apt/massimo-devel.sources" || {
	echo "FAIL: massimo-devel.sources does not name the rolling keyring" >&2
	exit 1
}
"$root/packaging/site/build.sh" --out "$work/pages-rolling" --apt-index "$work/index.tar.gz" --no-fdroid --no-docs \
	--rolling-index devel="$work/devel-index.tar.gz" --rolling-index nightly="$work/missing.tar.gz" >/dev/null
if [ "$(cd "$work/pages-rolling/apt/dists" && echo *)" != "alpha devel" ]; then
	echo "FAIL: the assembled site has the suites $(cd "$work/pages-rolling/apt/dists" && echo *), not alpha devel" >&2
	exit 1
fi
for f in massimo.sources massimo-devel.sources massimo.asc massimo-rolling.asc dists/devel/main/binary-amd64/Packages; do
	[ -s "$work/pages-rolling/apt/$f" ] || {
		echo "FAIL: the assembled site lacks apt/$f" >&2
		exit 1
	}
done
cmp -s "$work/rolling/apt/dists/devel/InRelease" "$work/pages-rolling/apt/dists/devel/InRelease" || {
	echo "FAIL: the assembled site's devel InRelease is not the rolling run's" >&2
	exit 1
}

# Only a version tag of the full shape is a release: publish.sh's pool and
# build.sh's newest index, from a gh that lists v0.1.0-alpha.1 and v1.2.3
# among tags that only look like one, take those two alone. v1.2.3 comes
# last, as an older release of another channel does.
mkdir "$work/bin"
cat >"$work/bin/gh" <<'GH'
#!/usr/bin/env bash
# gh for the version-tag checks: the releases of $STUB_TAGS, newest first,
# each with one package ($STUB_DEB) and the index asset ($STUB_INDEX, or
# $STUB_ROLLING_INDEX for a rolling release). A tag with a directory in
# $STUB_INDEXES has that directory's index instead, made at the time in its
# file time; every other index was made at the start of 2026.
set -euo pipefail
printf '%s\n' "$*" >>"$STUB_LOG"
cmd="$1 $2" tag=${3:-} jq="" dir="" pattern=""
while [ $# -gt 0 ]; do
	case "$1" in
	--jq) jq=$2 ;;
	--dir) dir=$2 ;;
	--pattern) pattern=$2 ;;
	esac
	shift
done
# made <tag>: when the release's index asset was made.
made() { cat "${STUB_INDEXES:-/nonexistent}/$1/time" 2>/dev/null || echo 2026-01-01T00:00:00Z; }
case "$cmd" in
"api --paginate")
	for t in $STUB_TAGS; do
		jq -nc --arg t "$t" --arg at "$(made "$t")" \
			'{draft: false, tag_name: $t, assets: [{name: "massimo-apt-index.tar.gz", created_at: $at}]}'
	done | jq -s . | jq -r "$jq"
	;;
"release list") jq -nc '$ARGS.positional | map({tagName: .})' --args $STUB_TAGS | jq -r "$jq" ;;
"release view")
	jq -nc --arg deb "$(basename "$STUB_DEB")" --arg tag "$tag" \
		'{assets: [{name: $deb, url: "https://example.invalid/\($tag)/\($deb)"}, {name: "massimo-apt-index.tar.gz", url: "https://example.invalid/index"}]}' |
		jq -r "$jq"
	;;
"release download")
	case "$pattern" in
	*.deb) cp "$STUB_DEB" "$dir/" ;;
	massimo-apt-index.tar.gz)
		case "$tag" in
		release/*) cp "$STUB_ROLLING_INDEX" "$dir/massimo-apt-index.tar.gz" ;;
		*) cp "$([ -e "${STUB_INDEXES:-/nonexistent}/$tag/massimo-apt-index.tar.gz" ] &&
			echo "$STUB_INDEXES/$tag/massimo-apt-index.tar.gz" || echo "$STUB_INDEX")" "$dir/massimo-apt-index.tar.gz" ;;
		esac
		;;
	esac
	;;
*) echo "gh stub: $cmd" >&2; exit 1 ;;
esac
GH
chmod +x "$work/bin/gh"
stub_deb=$(find "$root/dist" -maxdepth 1 -name 'massimo_*_amd64.deb' | head -1)
export STUB_LOG=$work/gh.log STUB_DEB=$stub_deb STUB_INDEX=$work/index.tar.gz STUB_ROLLING_INDEX=$work/devel-index.tar.gz
export STUB_TAGS='v1.2 verification-test v1..2-alpha.1 v1.2.3-rc release/devel v0.1.0-alpha.1 v1.2.3'
PATH=$work/bin:$PATH publish --out "$work/tags" --key "$key" >/dev/null || {
	echo "FAIL: publish.sh stops on releases of several channels" >&2
	exit 1
}
PATH=$work/bin:$PATH "$root/packaging/site/build.sh" --out "$work/pages-newest" --apt-index newest --no-fdroid --no-docs >/dev/null
# release/nightly hands over devel's index here, which build.sh leaves out.
if [ "$(cd "$work/pages-newest/apt/dists" && echo *)" != "alpha devel" ]; then
	echo "FAIL: build.sh --apt-index newest made the suites $(cd "$work/pages-newest/apt/dists" && echo *), not alpha devel" >&2
	exit 1
fi
# The newest index is the one made last, not the highest version's: an older
# line's patch, published after v1.2.3, holds every release, v1.2.3 among
# them.
mkdir -p "$work/indexes/v0.1.0-alpha.1"
cp "$work/devel-index.tar.gz" "$work/indexes/v0.1.0-alpha.1/massimo-apt-index.tar.gz"
echo 2026-02-01T00:00:00Z >"$work/indexes/v0.1.0-alpha.1/time"
STUB_INDEXES=$work/indexes PATH=$work/bin:$PATH "$root/packaging/site/build.sh" --out "$work/pages-later" \
	--apt-index newest --no-fdroid --no-docs --no-rolling >/dev/null
if [ "$(cd "$work/pages-later/apt/dists" && echo *)" != devel ]; then
	echo "FAIL: build.sh --apt-index newest did not take the index made last" >&2
	exit 1
fi
suites=$(cd "$work/tags/apt/dists" && echo *)
if [ "$suites" != "alpha stable" ]; then
	echo "FAIL: publish.sh made the suites $suites, not alpha stable" >&2
	exit 1
fi
# Each suite takes its own and every more stable channel's packages:
# alpha stable's, stable not alpha's; the rolling suite devel its build's
# and the numbered releases'.
pools() { # <dists dir> <suite>
	sed -n 's#^Filename: \(pool/[^/]*\)/.*#\1#p' "$1/$2/main/binary-amd64/Packages" | sort -u | tr '\n' ' '
}
for want in "alpha:pool/alpha pool/keyring pool/stable " "stable:pool/keyring pool/stable "; do
	got=$(pools "$work/tags/apt/dists" "${want%%:*}")
	[ "$got" = "${want#*:}" ] || {
		echo "FAIL: the suite ${want%%:*} takes the pools ${got}not ${want#*:}" >&2
		exit 1
	}
done
PATH=$work/bin:$PATH publish --out "$work/tags-devel" --key "$rolling_key" --rolling devel >/dev/null
got=$(pools "$work/tags-devel/apt/dists" devel)
[ "$got" = "pool/alpha pool/devel pool/keyring pool/stable " ] || {
	echo "FAIL: the rolling suite devel takes the pools ${got}not its build's and the numbered releases'" >&2
	exit 1
}
if grep -E '^release (view|download) ' "$STUB_LOG" | grep -Ev '^release [a-z]+ (v0\.1\.0-alpha\.1|v1\.2\.3|release/devel|release/nightly) '; then
	echo "FAIL: publish.sh or build.sh took a release whose tag is no version" >&2
	exit 1
fi
unset STUB_LOG STUB_DEB STUB_INDEX STUB_ROLLING_INDEX STUB_TAGS

# A rotated key makes a newer keyring package, whatever its expiry: here
# one without any, after the first that expires tomorrow.
keyring_version() { # <site>
	local debs=("$1"/apt/pool/keyring/massimo-archive-keyring_*_all.deb)
	dpkg-deb -f "${debs[0]}" Version
}
sleep 1
gpg --batch --quiet --quick-gen-key --passphrase '' 'Massimo CI rotated <ci@example.invalid>' rsa3072 sign never
rotated=$(gpg --list-keys --with-colons | awk -F: '/^fpr/ { f = $10 } END { print f }')
[ "$rotated" != "$key" ] || {
	echo "FAIL: no second key" >&2
	exit 1
}
gpg --armor --export "$rotated" >"$work/rotated.asc"
"$root/packaging/apt/publish.sh" --archive-key "$work/rotated.asc" --rolling-archive-key "$work/rolling.asc" \
	--out "$work/rotated" --key "$rotated" --from "$root/dist" --channel alpha >/dev/null
dpkg --compare-versions "$(keyring_version "$work/rotated")" gt "$(keyring_version "$work/site")" || {
	echo "FAIL: the rotated key's keyring package $(keyring_version "$work/rotated") is not newer than $(keyring_version "$work/site")" >&2
	exit 1
}

# A container installs from it over file:// as docs/install/debian.md says:
# the keyring package first, then the snippet, whose Signed-By must name
# the file that package owns, so that a new keyring package is what apt
# verifies with; Debian's own sources stay for the dependencies (adduser
# is not in the slim images), and apt-cache policy shows the package came
# from the suite. The site is the assembled one: the rolling suite devel
# verifies with its own Signed-By, and not with the numbered suites'.
chmod -R a+rX "$work/pages-rolling"
docker run --rm -v "$work/pages-rolling/apt:/repo:ro" "$image" bash -euo pipefail -c '
	export DEBIAN_FRONTEND=noninteractive
	apt-get -qq install -y /repo/massimo-archive-keyring.deb >/dev/null
	for s in massimo massimo-devel; do
		sed "s#^URIs: .*#URIs: file:///repo#" /repo/$s.sources >/etc/apt/sources.list.d/$s.sources
		signed_by=$(sed -n "s/^Signed-By: *//p" /etc/apt/sources.list.d/$s.sources)
		[ "$(dpkg -S "$signed_by" 2>/dev/null)" = "massimo-archive-keyring: $signed_by" ] ||
			{ echo "FAIL: $s.sources names $signed_by, which the keyring package does not own" >&2; exit 1; }
	done
	sed "s#massimo-rolling-archive-keyring#massimo-archive-keyring#" /etc/apt/sources.list.d/massimo-devel.sources >/tmp/wrong.sources
	if apt-get -qq update -o Dir::Etc::sourcelist=/tmp/wrong.sources -o Dir::Etc::sourceparts=- >/dev/null 2>&1; then
		echo "FAIL: the suite devel verifies with the numbered suites'"'"' key" >&2; exit 1
	fi
	apt-get -qq update
	grep -q "devel/main" <<<"$(apt-cache policy massimo)" || { echo "FAIL: massimo is not in the suite devel" >&2; exit 1; }
	apt-get -qq install -y massimo >/dev/null
	grep -q "alpha/main" <<<"$(apt-cache policy massimo)" || { echo "FAIL: not from the suite alpha" >&2; exit 1; }
	grep -q "alpha/main" <<<"$(apt-cache policy massimo-archive-keyring)" ||
		{ echo "FAIL: the keyring package is not in the suite alpha" >&2; exit 1; }
	grep -q "^massimo " <<<"$(massimo version)" || { echo "FAIL: massimo version" >&2; exit 1; }
	[ "$(head -n 1 /usr/share/massimo/packaged)" = apt ] || { echo "FAIL: marker" >&2; exit 1; }
	echo "apt test: ok"
'

# The package's update helper (docs/install/debian.md, "Debian package"): a
# newer package made from the amd64 one, a second site that has it, and a
# box on the older one switched over to that site; then the request and
# the helper's command as its unit runs it, but without -health (nothing
# serves here), while another process holds apt's lists lock for 8 s. The
# helper fetches the massimo source alone, waits for the lock, and apt
# installs the newer package.
debs=("$root"/dist/massimo_*_amd64.deb)
old=$(dpkg-deb -f "${debs[0]}" Version)
new=$old+t1
dpkg --compare-versions "$new" gt "$old" || {
	echo "FAIL: $new does not sort after $old" >&2
	exit 1
}
mkdir -p "$work/from"
dpkg-deb -R "${debs[0]}" "$work/newer"
sed -i "s/^Version: .*/Version: $new/" "$work/newer/DEBIAN/control"
dpkg-deb --root-owner-group -b "$work/newer" "$work/from/massimo_${new}_amd64.deb" >/dev/null
cp "${debs[0]}" "$work/from/"
publish --out "$work/upgrade" --key "$key" --from "$work/from" --channel alpha >/dev/null
chmod -R a+rX "$work/upgrade"
docker run --rm -v "$work/site/apt:/site1:ro" -v "$work/upgrade/apt:/site2:ro" -e OLD="$old" -e NEW="$new" "$image" bash -euo pipefail -c '
	fail() { echo "FAIL: $*" >&2; exit 1; }
	version() { dpkg-query -W --showformat="\${Version}" massimo; }
	export DEBIAN_FRONTEND=noninteractive
	ln -s /site1 /repo
	apt-get -qq install -y /repo/massimo-archive-keyring.deb >/dev/null
	sed "s#^URIs: .*#URIs: file:///repo#" /repo/massimo.sources >/etc/apt/sources.list.d/massimo.sources
	apt-get -qq update
	apt-get -qq install -y massimo >/dev/null
	[ "$(version)" = "$OLD" ] || fail "installed $(version), not $OLD"
	[ -L /etc/systemd/system/paths.target.wants/massimo-update.path ] || fail "the update helper is not enabled"
	ln -sfn /site2 /repo
	mkdir -p /var/lib/massimo
	echo alpha >/var/lib/massimo/update-request
	perl -e '"'"'use Fcntl; open(my $f, ">>", "/var/lib/apt/lists/lock") or die; my $l = pack("ssx4qqix4", F_WRLCK, 0, 0, 0, 0); fcntl($f, F_SETLK, $l) or die "lock: $!"; sleep 8'"'"' &
	lock=$!
	sleep 1
	helper=$(sed -n "s/^ExecStart=//p" /usr/lib/systemd/system/massimo-update.service | sed "s/ -health .*//")
	start=$SECONDS
	$helper
	wait "$lock" || fail "the lists lock was not held"
	[ $((SECONDS - start)) -ge 5 ] || fail "the helper did not wait for the lists lock"
	[ "$(version)" = "$NEW" ] || fail "the helper left $(version), not $NEW"
	grep -q "\"state\": \"done\"" /var/lib/massimo-update/status.json || fail "status: $(cat /var/lib/massimo-update/status.json)"
	[ ! -e /var/lib/massimo/update-request ] || fail "the request was not taken"
	echo "apt update helper test: ok"
'

# The helper switches apt's suite to the request's channel (docs/install/
# debian.md, "Debian package"): a repository with alpha, holding the
# older package, and devel, the newer one, signed with the rolling key. A
# box on alpha asks for devel: the source names devel and the rolling
# keyring, and apt installs the newer package; back to alpha, the source
# goes back and nothing is downgraded; a channel without a suite here
# (nightly) fails apt-get update, and the source is put back. The box
# starts from a keyring package older than the rolling key, one without
# its file: the helper upgrades the keyring package from alpha first.
mkdir -p "$work/sw-alpha" "$work/sw-devel"
cp "${debs[0]}" "$work/sw-alpha/"
cp "$work/from/massimo_${new}_amd64.deb" "$work/sw-devel/"
publish --out "$work/switch" --key "$key" --from "$work/sw-alpha" --channel alpha >/dev/null
publish --out "$work/switch-devel" --key "$rolling_key" --from "$work/sw-devel" --channel devel >/dev/null
cp -R "$work/switch-devel/apt/dists/devel" "$work/switch/apt/dists/"
cp -R "$work/switch-devel/apt/pool/devel" "$work/switch/apt/pool/"
# devel's keyring package too, as build.sh assembles every suite's pool:
# the helper upgrades it from devel once it follows that suite.
cp "$work/switch-devel/apt/pool/keyring/"*.deb "$work/switch/apt/pool/keyring/"
dpkg-deb -R "$work/switch/apt/massimo-archive-keyring.deb" "$work/old-keyring"
rm "$work/old-keyring/usr/share/keyrings/massimo-rolling-archive-keyring.gpg"
sed -i '/massimo-rolling-archive-keyring/d' "$work/old-keyring/DEBIAN/md5sums"
sed -i "s/^Version: .*/Version: 0.1/" "$work/old-keyring/DEBIAN/control"
mkdir -p "$work/old"
dpkg-deb --root-owner-group -b "$work/old-keyring" "$work/old/massimo-archive-keyring_0.1_all.deb" >/dev/null
chmod -R a+rX "$work/switch" "$work/old"
docker run --rm -v "$work/switch/apt:/repo:ro" -v "$work/old:/old:ro" -e OLD="$old" -e NEW="$new" "$image" bash -euo pipefail -c '
	fail() { echo "FAIL: $*" >&2; exit 1; }
	version() { dpkg-query -W --showformat="\${Version}" massimo; }
	source=/etc/apt/sources.list.d/massimo.sources
	suite() { sed -n "s/^Suites: *//p" "$source"; }
	signed() { sed -n "s/^Signed-By: *//p" "$source"; }
	st() { cat /var/lib/massimo-update/status.json; }
	keyring() { dpkg-query -W --showformat="\${Version}" massimo-archive-keyring; }
	rolling=/usr/share/keyrings/massimo-rolling-archive-keyring.gpg
	export DEBIAN_FRONTEND=noninteractive
	apt-get -qq install -y /old/massimo-archive-keyring_0.1_all.deb >/dev/null
	[ ! -e "$rolling" ] || fail "the old keyring package carries the rolling key"
	sed "s#^URIs: .*#URIs: file:///repo#" /repo/massimo.sources >"$source"
	apt-get -qq update
	apt-get -qq install -y massimo >/dev/null
	[ "$(version)" = "$OLD" ] || fail "installed $(version), not $OLD"
	helper=$(sed -n "s/^ExecStart=//p" /usr/lib/systemd/system/massimo-update.service | sed "s/ -health .*//")
	mkdir -p /var/lib/massimo
	ask() { echo "$1" >/var/lib/massimo/update-request; $helper >/tmp/out 2>&1 || true; }

	ask devel
	[ -e "$rolling" ] || fail "the helper did not upgrade the keyring package ($(keyring)): $(st)"
	dpkg --compare-versions "$(keyring)" gt 0.1 || fail "the keyring package is still $(keyring)"
	[ "$(suite)" = devel ] || fail "the source names $(suite), not devel: $(st)"
	[ "$(signed)" = /usr/share/keyrings/massimo-rolling-archive-keyring.gpg ] || fail "devel signed by $(signed)"
	[ "$(version)" = "$NEW" ] || fail "on devel the helper left $(version), not $NEW: $(st)"
	grep -q "\"state\": \"done\"" /var/lib/massimo-update/status.json || fail "devel: $(st)"

	ask nightly
	[ "$(suite)" = devel ] || fail "after a failed fetch the source names $(suite), not devel"
	grep -q "back on the suite devel" /var/lib/massimo-update/status.json || fail "nightly: $(st)"

	ask alpha
	[ "$(suite)" = alpha ] || fail "the source names $(suite), not alpha: $(st)"
	[ "$(signed)" = /usr/share/keyrings/massimo-archive-keyring.gpg ] || fail "alpha signed by $(signed)"
	[ "$(version)" = "$NEW" ] || fail "back on alpha the helper left $(version), not $NEW: nothing is downgraded"
	grep -q "follows the suite alpha now" /var/lib/massimo-update/status.json || fail "alpha: $(st)"
	echo "apt suite switch test: ok"
'
