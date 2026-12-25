// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo.server

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import java.io.File

/** The adapter's own choices about the server on the phone (AP MobileApp v2.0, Block 7): the mode, the LAN switch, the boot switch. */
class CoreSettingsTest {
    @get:Rule
    val tmp = TemporaryFolder()

    private fun file() = File(tmp.root, "core_settings.json")

    @Test
    fun offAndNothingElseUntilChosen() {
        assertEquals(CoreSettings(CoreMode.OFF, lan = false, boot = false), CoreSettingsStore(file()).get())
        assertEquals("""{"mode":"off","lan":false,"boot":false}""", CoreSettingsStore(file()).get().toJson().toString())
    }

    @Test
    fun keptAcrossStarts() {
        val st = CoreSettingsStore(file())
        st.save(CoreSettings(CoreMode.PERMANENT, lan = true, boot = true))
        assertEquals(CoreSettings(CoreMode.PERMANENT, lan = true, boot = true), CoreSettingsStore(file()).get())
        st.save(CoreSettings(CoreMode.FOREGROUND, lan = false, boot = true))
        assertEquals(CoreSettings(CoreMode.FOREGROUND, lan = false, boot = true), CoreSettingsStore(file()).get())
        assertFalse("the file it wrote beside is gone", File(file().path + ".new").exists())
    }

    // A file it cannot read is the defaults, and so is a key it cannot read: a mode that is none, a switch that is no boolean.
    @Test
    fun aFileItCannotReadIsTheDefaults() {
        file().writeText("{ not json")
        assertEquals(CoreSettings(), CoreSettingsStore(file()).get())
        file().writeText("""{"mode":"sometimes","lan":"true","boot":1}""")
        assertEquals(CoreSettings(), CoreSettingsStore(file()).get())
        file().writeText("""{"mode":"permanent","lan":"true","boot":true}""")
        assertEquals(CoreSettings(CoreMode.PERMANENT, lan = false, boot = true), CoreSettingsStore(file()).get())
        file().writeText("")
        assertEquals(CoreSettings(), CoreSettingsStore(file()).get())
    }

    @Test
    fun theModeIsReadByItsWireNameAlone() {
        assertEquals(CoreMode.FOREGROUND, CoreMode.of("foreground"))
        for (bad in listOf<Any?>("Foreground", "always", "", null, 1, true)) assertNull("$bad", CoreMode.of(bad))
    }
}
