// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

/**
 * CoreLib is the server this build carries, if any. This build has none: there
 * was no `app/android/core/core.aar` when it was made (`make app-core-android`
 * makes it; `app/README.md`), so the app is the client alone and the bridge has
 * no `core`. The sibling in `src/withCore` is the build with the core.
 */
internal object CoreLib {
    /** factory makes the server's host, which loads its library; null where the build has no core. */
    val factory: (() -> CoreHost)? = null
}
