// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

import groovy.json.JsonSlurper
import java.io.ByteArrayOutputStream
import javax.inject.Inject
import org.gradle.process.ExecOperations

plugins {
    alias(libs.plugins.android.application)
}

// The version is the server's: app/version.json, which make release writes
// with the tag's version and its versionCode (packaging/app-version.sh);
// a checkout without the file is 0.0.0-dev. A nightly build gives its own,
// packaging/version.sh's name for the commit, as -Pmassimo.version and
// -Pmassimo.versionCode (.github/workflows/build.yml).
val versionFile = rootProject.file("../version.json")
val fileVersion: Pair<String, Int> =
    if (versionFile.isFile) {
        val v = JsonSlurper().parse(versionFile) as Map<*, *>
        (v["version"] as String) to (v["versionCode"] as Number).toInt()
    } else {
        "0.0.0-dev" to 1
    }
val appVersion: Pair<String, Int> =
    (providers.gradleProperty("massimo.version").orNull ?: fileVersion.first) to
        (providers.gradleProperty("massimo.versionCode").orNull?.toInt() ?: fileVersion.second)

// The server as a library, which make app-core-android binds from app/core
// into app/android/core/core.aar (docs/app.md, "The core"; gitignored). Where
// the .aar is there, the app is built with it: src/withCore holds the one
// class that calls it (CoreLib) and the .aar is a dependency, its libraries
// for the four ABIs in the APK. Where it is not, src/noCore holds a CoreLib
// that has none and the app is the client alone, which builds, lints and
// passes its JVM tests as before: the bridge has no `core` then. A source set
// that is chosen, and not a flavour or reflection, so that neither the variants
// nor the app's code change with it, and a call of the core's is checked by
// the compiler wherever the core is. The build with it is the one that runs the
// server; no release build has it yet: ci.yml's app jobs do, while build.yml,
// release.yml and F-Droid do not run make app-core-android.
val coreAar = rootProject.file("core/core.aar")

android {
    namespace = "ch.metaworx.massimo"
    compileSdk = 37
    buildToolsVersion = "36.0.0"

    defaultConfig {
        applicationId = "ch.metaworx.massimo"
        minSdk = 26
        targetSdk = 36
        versionName = appVersion.first
        versionCode = appVersion.second
        testInstrumentationRunner = "androidx.test.runner.AndroidJUnitRunner"
        // Each instrumented test starts as the app installed anew: the
        // orchestrator (testOptions) clears the app's data, its Keystore
        // keys among them, before every test, so that a test of the
        // emulator suite (tools/app-emulator/README.md) finds nothing of
        // the one before.
        testInstrumentationRunnerArguments["clearPackageData"] = "true"
    }

    // Each instrumented test in an instrumentation of its own, so that a
    // crash or a hung prompt ends that test alone.
    testOptions {
        execution = "ANDROIDX_TEST_ORCHESTRATOR"
        // The JVM tests read the merged manifest (ManifestTest), whose path
        // this hands them in com/android/tools/test_config.properties.
        unitTests.isIncludeAndroidResources = true
        // The app sends its proxy's password on a CONNECT (Dialer), which
        // Android does and the JDK of the JVM tests refuses unless told.
        unitTests.all { it.systemProperty("jdk.http.auth.tunneling.disabledSchemes", "") }
    }

    // foss is the F-Droid build, play the Google Play build; they differ
    // from Block 11 on, where play carries the FCM distributor. nightly is
    // foss as the nightly build publishes it on GitHub alone: an app of
    // its own beside the release, "Massimo nightly", with its own icon
    // (src/nightly/res) and key (AP MobileApp, D18-A).
    flavorDimensions += "store"
    productFlavors {
        create("foss") { dimension = "store" }
        create("play") { dimension = "store" }
        create("nightly") {
            dimension = "store"
            applicationIdSuffix = ".nightly"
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

    // The icon's layers, written from Massimo's mark by make ui-brand
    // (tools/brand/README.md), beside the resources written by hand.
    // The core is the one source set more, which of the two it is depends on
    // the .aar (coreAar, above).
    sourceSets {
        getByName("main") {
            res.directories.add("src/main/res-brand")
            kotlin.directories.add(if (coreAar.isFile) "src/withCore/kotlin" else "src/noCore/kotlin")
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
        // Versions move by a decision, not by the day lint runs.
        disable += setOf("GradleDependency", "NewerVersionAvailable", "AndroidGradlePluginVersion", "OldTargetApi")
    }
}

// MakeUi runs the web UI's bundler, what make ui runs, so that the app
// carries bundles made from the sources in front of it and never ones left
// from an earlier build: the shared floating box and its confirmation,
// which the connect page loads as connect-parts.js, are made from
// src/shared/ and src/connect.tsx, and git keeps neither (AP Dropdowns
// v1.2, Block 6). It runs whatever has changed, as the bundler
// leaves a bundle that would not change as it is. The bundler is the one
// of the checkout the UI is taken from (-Pmassimo.ui, below), a module of
// its own (tools/uibundle/go.mod) that names the Go it needs; where Go is
// missing or older, the build stops with a message that says so, and not
// with the shell's "command not found".
abstract class MakeUi : DefaultTask() {
    @get:Internal
    abstract val bundlerDir: DirectoryProperty

    @get:Inject
    abstract val exec: ExecOperations

    @TaskAction
    fun bundle() {
        val dir = bundlerDir.get().asFile
        val goMod = File(dir, "go.mod")
        if (!goMod.isFile) {
            // Not a checkout's internal/server/ui: its bundle, if it holds
            // one, is taken as it is, and BundleUi says where it is missing.
            logger.lifecycle("No bundler at $dir: the UI's bundles are taken as they are")
            return
        }
        val want = Regex("(?m)^go\\s+(\\d+(?:\\.\\d+)*)").find(goMod.readText())?.groupValues?.get(1)
            ?: throw GradleException("$goMod names no go version")
        val needs = "The app's build runs the web UI's bundler, which needs Go $want or newer ($goMod)"

        // go -C asks the go command that will run the bundler, a newer one
        // GOTOOLCHAIN fetches included.
        val said = ByteArrayOutputStream()
        var cause: Exception? = null
        val exit =
            try {
                exec.exec {
                    commandLine("go", "-C", dir.path, "version")
                    standardOutput = said
                    errorOutput = said
                    isIgnoreExitValue = true
                }.exitValue
            } catch (e: Exception) {
                cause = e
                null
            }
        if (exit == null) {
            throw GradleException(
                "$needs, and no go runs here (${generateSequence<Throwable>(cause) { it.cause }.last().message}): " +
                    "put it on the PATH of the process that runs Gradle " +
                    "(an IDE started from a desktop may not have it; " +
                    "a Gradle daemon started before Go was on the PATH keeps the PATH it had, " +
                    "so run with --no-daemon, or from a daemon that has it)",
                cause,
            )
        }
        if (exit != 0) {
            throw GradleException("$needs, and `go -C $dir version` failed:\n${said.toString().trim()}")
        }
        val have = Regex("go(\\d+(?:\\.\\d+)*)").find(said.toString())?.groupValues?.get(1)
        if (have != null && compareVersions(have, want) < 0) {
            throw GradleException("$needs, and this is Go $have (go version: ${said.toString().trim()})")
        }

        val run =
            exec.exec {
                // make ui's command: the bundler runs on the build machine
                // whatever GOOS and GOARCH the environment holds.
                environment("GOOS", "")
                environment("GOARCH", "")
                environment("GOARM", "")
                commandLine("go", "-C", dir.path, "run", ".")
                isIgnoreExitValue = true
            }
        if (run.exitValue != 0) {
            throw GradleException("The web UI's bundler failed (its message is above); make ui at the repository's top runs it alone")
        }
    }

    // 1.26 and 1.26.0 are the same version; go1.26rc1 reads as 1.26.
    private fun compareVersions(a: String, b: String): Int {
        val x = a.split('.').map { it.toInt() }
        val y = b.split('.').map { it.toInt() }
        for (i in 0 until maxOf(x.size, y.size)) {
            val c = x.getOrElse(i) { 0 }.compareTo(y.getOrElse(i) { 0 })
            if (c != 0) return c
        }
        return 0
    }
}

// BundleUi copies the web UI's files into the app's assets under ui/,
// so the connect page is served as the server serves it (docs/app.md).
// The server's own page (index.html with its partials) and its parts (the
// TypeScript under src/ and parts.js, which make ui bundles from it) are
// the server's to serve, not the app's. The connect page's own bundle,
// connect-parts.js, comes along: MakeUi makes it first, git keeps it not,
// and without it the task fails, so that no APK goes out whose page cannot
// ask a question (AP Dropdowns v1.2, Block 6). The OPAQUE
// client (vendor/, with its licences, but its README) comes along: the
// connect page makes the proof of the password Store login may ask for
// with it (AP MobileApp, D162-A).
abstract class BundleUi : DefaultTask() {
    @get:InputDirectory
    @get:PathSensitive(PathSensitivity.RELATIVE)
    abstract val uiDir: DirectoryProperty

    @get:OutputDirectory
    abstract val outputDir: DirectoryProperty

    @get:Inject
    abstract val fs: FileSystemOperations

    @TaskAction
    fun copy() {
        // sync copies what is there and says nothing of what is missing
        val bundle = uiDir.file("connect-parts.js").get().asFile
        if (!bundle.isFile) {
            throw GradleException("$bundle is missing, and no bundler (tools/uibundle) is at the top of the checkout that holds ${uiDir.get().asFile} to make it: make ui there does (app/README.md)")
        }
        fs.sync {
            from(uiDir) {
                exclude("index.html", "partials/**", "src/**", "parts.js", "vendor/README.md")
            }
            into(outputDir.dir("ui"))
        }
    }
}

// -Pmassimo.ui=<dir> takes the UI from another checkout, for a page not
// merged yet: <dir> is that checkout's internal/server/ui, and its own
// bundler, three directories up, makes its bundles.
val uiSource = file(providers.gradleProperty("massimo.ui").getOrElse("../../../internal/server/ui"))

val makeUi = tasks.register<MakeUi>("makeUi") {
    bundlerDir.set(uiSource.resolve("../../../tools/uibundle").normalize())
}

androidComponents {
    onVariants { variant ->
        val task = tasks.register<BundleUi>("bundleUi${variant.name.replaceFirstChar { it.uppercase() }}") {
            uiDir.set(uiSource)
            dependsOn(makeUi)
        }
        variant.sources.assets?.addGeneratedSourceDirectory(task, BundleUi::outputDir)
    }
}

dependencies {
    implementation(libs.androidx.activity)
    implementation(libs.androidx.appcompat)
    implementation(libs.androidx.biometric)
    implementation(libs.androidx.core)
    implementation(libs.androidx.fragment)
    implementation(libs.androidx.lifecycle.process)
    implementation(libs.androidx.swiperefreshlayout)
    implementation(libs.androidx.webkit)

    if (coreAar.isFile) implementation(files(coreAar))

    testImplementation(libs.junit)
    testImplementation(libs.json)

    androidTestImplementation(libs.androidx.test.core)
    androidTestImplementation(libs.androidx.test.ext.junit)
    androidTestImplementation(libs.androidx.test.runner)
    androidTestImplementation(libs.androidx.test.uiautomator)
    androidTestUtil(libs.androidx.test.orchestrator)
    androidTestUtil(libs.androidx.test.services)
}
