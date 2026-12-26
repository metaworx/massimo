// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

import java.io.ByteArrayOutputStream
import javax.inject.Inject
import org.gradle.process.ExecOperations

plugins {
    alias(libs.plugins.android.application)
}

// The add-on "Massimo Server", the server on the phone, is :server, an app of
// its own (docs/app.md, "The server on the phone"); this one is the client, and
// speaks to it over the link of :link. The core is the add-on's: there is none
// of it here. The version is the add-on's too (the root build.gradle.kts).

android {
    namespace = "ch.metaworx.massimo"
    compileSdk = 37
    buildToolsVersion = "36.0.0"

    defaultConfig {
        applicationId = "ch.metaworx.massimo"
        minSdk = 26
        targetSdk = 36
        versionName = rootProject.extra["massimoVersionName"] as String
        versionCode = rootProject.extra["massimoVersionCode"] as Int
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
    // from Block 11 on, where play carries the FCM distributor, and in the
    // page the add-on is got from (ADDON_PAGE), which play has none of. nightly is
    // foss as the nightly build publishes it on GitHub alone: an app of
    // its own beside the release, "Massimo nightly", with its own icon
    // (src/nightly/res) and key (AP MobileApp, D18-A).
    flavorDimensions += "store"
    productFlavors {
        create("foss") {
            dimension = "store"
            buildConfigField("String", "ADDON_PAGE", "\"https://massimo.metaworx.ch/fdroid/repo/\"")
        }
        create("play") {
            dimension = "store"
            // Google Play may not send its users to another place for an app
            buildConfigField("String", "ADDON_PAGE", "\"\"")
        }
        create("nightly") {
            dimension = "store"
            applicationIdSuffix = ".nightly"
            buildConfigField("String", "ADDON_PAGE", "\"https://massimo.metaworx.ch/fdroid/rolling/repo/\"")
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
    sourceSets {
        getByName("main") {
            res.directories.add("src/main/res-brand")
        }
        // The kit: the helpers the two modules' JVM tests share (app/android/testing), and what the JVM tests and the
        // emulator tests share, the made certificates (src/sharedTest).
        getByName("test") {
            kotlin.directories.add("../testing/kotlin")
            kotlin.directories.add("src/sharedTest/kotlin")
        }
        getByName("androidTest") {
            kotlin.directories.add("src/sharedTest/kotlin")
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

// MakeUi runs the web UI's bundler, what make ui runs, so that the app
// carries bundles made from the sources in front of it and never ones left
// from an earlier build: the connect page's own code and the shared
// floating box and its confirmation, which the page loads as
// connect-parts.js, are made from src/connect.tsx, src/connect/ and
// src/shared/, and git keeps neither (AP Dropdowns v1.2, Block 6; AP
// AppPages v2.1, Block 23). The task declares no inputs or outputs, so it
// runs at every build, and the list names what the bundle is made from, not
// a Gradle input. It runs whatever has changed, as the bundler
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
    implementation(project(":link"))
    implementation(libs.androidx.activity)
    implementation(libs.androidx.appcompat)
    implementation(libs.androidx.biometric)
    implementation(libs.androidx.core)
    implementation(libs.androidx.fragment)
    implementation(libs.androidx.lifecycle.process)
    implementation(libs.androidx.swiperefreshlayout)
    implementation(libs.androidx.webkit)

    testImplementation(libs.junit)
    testImplementation(libs.json)

    androidTestImplementation(libs.androidx.test.core)
    androidTestImplementation(libs.androidx.test.ext.junit)
    androidTestImplementation(libs.androidx.test.runner)
    androidTestImplementation(libs.androidx.test.uiautomator)
    androidTestUtil(libs.androidx.test.orchestrator)
    androidTestUtil(libs.androidx.test.services)
}
