// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// The Android app (app/README.md): the web UI in a thin shell (:app), its
// add-on "Massimo Server", the server on the phone (:server), and what the two
// say to each other (:link). Every artefact comes from Google's Maven
// repository or Maven Central, the two F-Droid's build server trusts.
pluginManagement {
    repositories {
        google()
        mavenCentral()
    }
}

dependencyResolutionManagement {
    repositoriesMode = RepositoriesMode.FAIL_ON_PROJECT_REPOS
    repositories {
        google()
        mavenCentral()
    }
}

rootProject.name = "massimo"
include(":app")
include(":link")
include(":server")
