// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.json.JSONObject
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Assert.fail
import org.junit.Test
import java.io.File

// AP AppPages v1.4, Block 17 (F6, D31-D): the codes a server took, in memory alone
class TakenCodesTest {
    private var now = 1_000_000L
    private val taken = TakenCodes { now }

    @Test
    fun aCodeCountsFor90SecondsAfterTheTaking() {
        taken.took("s1", "123456")
        now += 89_999
        assertTrue(taken.wasTaken("s1", "123456"))
        now += 1
        assertFalse(taken.wasTaken("s1", "123456"))
    }

    @Test
    fun aCodeIsKeptPerServerAndSpacesAreLeftOut() {
        taken.took("s1", "123 456")
        assertTrue(taken.wasTaken("s1", "123456"))
        assertTrue(taken.wasTaken("s1", " 123 456 "))
        assertFalse("another server's", taken.wasTaken("s2", "123456"))
        assertFalse(taken.wasTaken("s1", "654321"))
    }

    @Test
    fun onlySixDigitsAreKept() {
        for (c in listOf("", "12345", "1234567", "abcdef", "ABCD-EFGH-IJKL", "12345a")) {
            taken.took("s1", c)
            assertFalse(c, taken.wasTaken("s1", c))
        }
    }

    @Test
    fun atMost16AreKeptForEachServerTheOldestDropped() {
        for (i in 0 until 17) {
            taken.took("s1", "%06d".format(i))
            now += 1
        }
        taken.took("s2", "999999")
        assertFalse("the oldest", taken.wasTaken("s1", "000000"))
        for (i in 1 until 17) assertTrue(i.toString(), taken.wasTaken("s1", "%06d".format(i)))
        assertTrue("another server's is not pushed out", taken.wasTaken("s2", "999999"))
    }

    @Test
    fun aCodeTakenAgainIsOneEntryWithTheNewTime() {
        taken.took("s1", "123456")
        now += 60_000
        taken.took("s1", "123456")
        now += 60_000
        assertTrue("120 s after the first taking, 60 s after the second", taken.wasTaken("s1", "123456"))
        now += 30_000
        assertFalse(taken.wasTaken("s1", "123456"))
    }

    @Test
    fun clearForgetsEveryCode() {
        taken.took("s1", "123456")
        taken.took("s2", "234567")
        taken.clear()
        assertFalse(taken.wasTaken("s1", "123456"))
        assertFalse(taken.wasTaken("s2", "234567"))
    }

    @Test
    fun anAnswerThatIsNoRefusalRecordsTheCodeAndARefusedOneDoesNot() {
        assertEquals("ok", taken.relayed("s1", "123456") { "ok" })
        assertTrue(taken.wasTaken("s1", "123456"))
        // a wrong code is not recorded: typed again it is wrong, not used
        for (i in 0 until 2) {
            try {
                taken.relayed("s1", "000000") { throw ServerApi.Refused("Wrong", "2fa_wrong", JSONObject().put("tries", 2)) }
                fail("a wrong code passed")
            } catch (e: ServerApi.Refused) {
                assertFalse(e.params?.has("used") == true)
                assertEquals(2, e.params?.optInt("tries"))
            }
        }
        assertFalse(taken.wasTaken("s1", "000000"))
    }

    @Test
    fun aWrongAnswerForACodeOnTheRecordCarriesUsed() {
        taken.relayed("s1", "123456") { "ok" }
        try {
            taken.relayed("s1", "123456") { throw ServerApi.Refused("Wrong", "2fa_wrong", JSONObject().put("tries", 1)) }
            fail("a used code passed")
        } catch (e: ServerApi.Refused) {
            assertEquals("2fa_wrong", e.code)
            assertEquals(true, e.params?.optBoolean("used"))
            assertEquals(1, e.params?.optInt("tries"))
        }
        // a refusal without params still carries it, another refusal's code never
        try {
            taken.relayed("s1", "123456") { throw ServerApi.Refused("Wrong", "2fa_wrong") }
            fail()
        } catch (e: ServerApi.Refused) {
            assertEquals(true, e.params?.optBoolean("used"))
        }
        try {
            taken.relayed("s1", "123456") { throw ServerApi.Refused("Spent", "2fa_not_started") }
            fail()
        } catch (e: ServerApi.Refused) {
            assertNull(e.params)
        }
        // once its time is over the refusal is the wrong code's
        now += TakenCodes.TAKEN_MS
        try {
            taken.relayed("s1", "123456") { throw ServerApi.Refused("Wrong", "2fa_wrong", JSONObject().put("tries", 0)) }
            fail()
        } catch (e: ServerApi.Refused) {
            assertFalse(e.params?.has("used") == true)
        }
    }

    @Test
    fun aRecoveryCodeIsNeverRecorded() {
        taken.relayed("s1", "ABCD-EFGH-IJKL") { "ok" }
        assertFalse(taken.wasTaken("s1", "ABCD-EFGH-IJKL"))
    }

    // it takes a clock and nothing else, and its source reaches no store, file, JSON writer or log
    @Test
    fun itHasNothingToWriteWith() {
        val ctor = TakenCodes::class.java.declaredConstructors.flatMap { it.parameterTypes.toList() }
        assertTrue(ctor.all { it.name.startsWith("kotlin.jvm.functions.Function") || it.name == "int" || it.name == "kotlin.jvm.internal.DefaultConstructorMarker" })
        val src = listOf("src/main/kotlin/ch/metaworx/massimo/TakenCodes.kt", "app/src/main/kotlin/ch/metaworx/massimo/TakenCodes.kt")
            .map { File(it) }.first { it.exists() }.readText()
        val code = src.lines().filterNot { it.trimStart().startsWith("*") || it.trimStart().startsWith("/") }.joinToString("\n")
        for (w in listOf("ServerStore", "File(", "toJson", "SharedPreferences", "Logger", "log.", "println", "Log.")) {
            assertFalse(w, code.contains(w))
        }
    }
}
