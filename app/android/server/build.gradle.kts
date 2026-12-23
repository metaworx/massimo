// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// The add-on "Massimo Server" (AP MobileApp v2.0, Block 7; docs/app.md, "The
// server on the phone"): the server on the phone, an application of its own
// beside the app, which drives it over the bound service of :link. Its
// application id is the app's of the same flavour plus .server, its version
// the app's (the root build.gradle.kts), its icon the app's (res-brand/),
// and it is signed with the app's key, which both sides check.

plugins {
    alias(libs.plugins.android.application)
}

// The server as a library, which make app-core-android binds from app/core
// into app/android/core/core.aar (docs/app.md, "The core"; gitignored). Where
// the .aar is there, the add-on is built with it: src/withCore holds the one
// class that calls it (CoreLib) and the .aar is a dependency, its libraries
// for the ABIs it was bound for in the APK. Where it is not, src/noCore holds
// a CoreLib that has none, and the add-on builds, lints and passes its JVM
// tests without it, with no server to run. A source set that is chosen, and
// not a flavour or reflection, so that neither the variants nor the code
// change with it, and a call of the core's is checked by the compiler
// wherever the core is. Which ABIs the APK holds is the .aar's alone, what
// APP_CORE_ANDROID_TARGETS named at the bind: no abiFilters here.
val coreAar = rootProject.file("core/core.aar")

android {
    namespace = "ch.metaworx.massimo.server"
    compileSdk = 37
    buildToolsVersion = "36.0.0"

    defaultConfig {
        applicationId = "ch.metaworx.massimo.server"
        minSdk = 26
        targetSdk = 36
        versionName = rootProject.extra["massimoVersionName"] as String
        versionCode = rootProject.extra["massimoVersionCode"] as Int
        manifestPlaceholders["appPackage"] = "ch.metaworx.massimo"
    }

    testOptions {
        // The JVM tests read the merged manifest (ManifestTest).
        unitTests.isIncludeAndroidResources = true
    }

    // As the app's, but no play flavour for now: foss is the F-Droid build and
    // nightly the one of the devel and nightly builds, an add-on of its own
    // beside the release's, for the nightly app.
    flavorDimensions += "store"
    productFlavors {
        create("foss") { dimension = "store" }
        create("nightly") {
            dimension = "store"
            // not a suffix: the app's id is ch.metaworx.massimo.nightly, and the add-on's is that plus .server
            applicationId = "ch.metaworx.massimo.nightly.server"
            manifestPlaceholders["appPackage"] = "ch.metaworx.massimo.nightly"
        }
    }

    buildTypes {
        // A developer's build never passes for the release it follows.
        debug {
            versionNameSuffix = "-dev"
        }
        release {
            isMinifyEnabled = true
            isShrinkResources = true
            proguardFiles(getDefaultProguardFile("proguard-android-optimize.txt"), "proguard-rules.pro")
            // No checkout path or commit in the APK: F-Droid rebuilds it
            // from the tag and compares.
            vcsInfo.include = false
        }
    }

    buildFeatures {
        buildConfig = true
    }

    // The icon's layers, written from Massimo's mark by make ui-brand into the
    // app's res-brand/ (tools/brand/README.md), the app's own; the core is the
    // one source set more, which of the two it is depends on the .aar
    // (coreAar, above).
    sourceSets {
        getByName("main") {
            res.directories.add("../app/src/main/res-brand")
            kotlin.directories.add(if (coreAar.isFile) "src/withCore/kotlin" else "src/noCore/kotlin")
        }
        // the helpers the two modules' JVM tests share (app/android/testing)
        getByName("test") {
            kotlin.directories.add("../testing/kotlin")
        }
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }

    // Reproducible builds: no dependency metadata signed by Google's key.
    dependenciesInfo {
        includeInApk = false
        includeInBundle = false
    }

    lint {
        abortOnError = true
        warningsAsErrors = true
        // :link has no lint step of its own.
        checkDependencies = true
        // Versions move by a decision, not by the day lint runs.
        disable += setOf("GradleDependency", "NewerVersionAvailable", "AndroidGradlePluginVersion", "OldTargetApi")
    }
}

// A release is downloaded, and size counts: its libraries are stored
// compressed, and the phone unpacks them at install (useLegacyPackaging).
androidComponents {
    onVariants(selector().withBuildType("release")) { variant ->
        variant.packaging.jniLibs.useLegacyPackaging.set(true)
    }
}

dependencies {
    implementation(project(":link"))
    implementation(libs.androidx.core)

    if (coreAar.isFile) implementation(files(coreAar))

    testImplementation(libs.junit)
    testImplementation(libs.json)
}
