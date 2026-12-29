// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

import groovy.json.JsonSlurper

plugins {
    alias(libs.plugins.android.application) apply false
    alias(libs.plugins.android.library) apply false
}

// The version of the app and of its add-on "Massimo Server", one for both:
// app/version.json, which make release writes with the tag's version and its
// versionCode (packaging/app-version.sh); a checkout without the file is
// 0.0.0-dev. A nightly build gives its own, packaging/version.sh's name for
// the commit, as -Pmassimo.version and -Pmassimo.versionCode
// (.github/workflows/build.yml). The modules read it here.
val versionFile = rootProject.file("../version.json")
val fileVersion: Pair<String, Int> =
    if (versionFile.isFile) {
        val v = JsonSlurper().parse(versionFile) as Map<*, *>
        (v["version"] as String) to (v["versionCode"] as Number).toInt()
    } else {
        "0.0.0-dev" to 1
    }
extra["massimoVersionName"] = providers.gradleProperty("massimo.version").orNull ?: fileVersion.first
extra["massimoVersionCode"] = providers.gradleProperty("massimo.versionCode").orNull?.toInt() ?: fileVersion.second
