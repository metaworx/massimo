# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
#
# How the emulator suite judges what its two Gradle runs ran
# (tools/app-emulator/README.md, "The results"), sourced by run.sh: the
# tally of a run (tally/), strict or not, and the enrollment, which stops
# the run where EnrollTest alone did not run and pass, strict or not (AP
# SteadyTests, D40-A): Gradle passes a run that gave no results, or that
# skipped or left out its test, and the suite would then run with no
# finger enrolled.
#
# A library: it sets no shell option. Its functions read the caller's
# work (the directory that holds the tally command), root (the checkout),
# out (the results' directory) and arg (the prefix of the
# instrumentation's arguments), and call the caller's connected (Gradle's
# connected tests with the arguments given), reports (Gradle's report and
# results moved into a directory), deaths (what the device's log says of
# how the app's processes ended) and die, which shellcheck cannot see
# assigned or defined here.
# shellcheck shell=bash disable=SC2154

# tally what dir class strict says what the Gradle run named what ran, from
# its results moved into dir, against the tests the sources declare,
# narrowed by the class filter class ("" for all of them); strict (1, and
# not 0), it fails where a test was skipped, failed or not run, none ran,
# or the results cannot be read.
tally() {
	local a=(-what "$1" -tests "$root/app/android/app/src/androidTest/kotlin")
	[ -z "$3" ] || a+=(-class "$3")
	[ "$4" = 0 ] || a+=(-strict)
	"$work/tally" "${a[@]}" "$2"
}

# enrollment runs EnrollTest alone, which enrolls the finger that every
# case needs, and stops the run where it did not run and pass: where Gradle
# fails, and, its tally always strict, where Gradle passes a run without
# it.
enrollment() {
	local class=ch.metaworx.massimo.EnrollTest
	if ! connected "$arg.class=$class"; then
		reports "$out/enroll"
		tally "the enrollment" "$out/enroll/test-results" "$class" 1 || true
		deaths
		die "no finger was enrolled, which every case needs, so the suite did not start; Settings' screen is kept in $out/shots, the steps in $out/logcat.txt (MassimoEmu), Gradle's report in $out/enroll/report"
	fi
	reports "$out/enroll"
	if ! tally "the enrollment" "$out/enroll/test-results" "$class" 1; then
		deaths
		die "the enrollment did not run as it should (above), so the suite did not start"
	fi
}
