// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// What the app (:app) and the add-on "Massimo Server" (:server) share: the
// AIDL of the link between them and its constants (Link.kt). Nothing else,
// and no dependency (app/README.md). Lint runs over it through the two
// apps (checkDependencies), and its tests are theirs.
plugins {
    alias(libs.plugins.android.library)
}

android {
    namespace = "ch.metaworx.massimo.link"
    compileSdk = 37
    buildToolsVersion = "36.0.0"

    defaultConfig {
        minSdk = 26
    }

    buildFeatures {
        aidl = true
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }

    lint {
        abortOnError = true
        warningsAsErrors = true
        disable += setOf("GradleDependency", "NewerVersionAvailable", "AndroidGradlePluginVersion", "OldTargetApi")
    }
}
