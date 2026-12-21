// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

/** Which public address a server added from the LAN is asked to use when away from home (AP ServerTrust v1.4, Block 13, D57-B). */
class PublicOfferTest {
    private val lan = "https://192.168.1.10:8099/"
    private val box = "https://box.example.invalid/"

    // a server found on the LAN: its address and no public one
    private fun found(remote: String = "", declined: Set<String> = emptySet(), home: List<String> = emptyList()) =
        Server("s1", "Home", "node-a", lan, remote, "", Server.ASK_START, false, home = home, declined = declined)

    @Test
    fun onePublicHttpsAddressIsOffered() {
        val offer = PublicOffer.choose(found(), listOf(box, lan))
        assertEquals(Offer(box, "box.example.invalid"), offer)
        // the form the app dials: the host in lower case, port 443 left out, other ports kept, a path kept
        assertEquals(Offer(box, "box.example.invalid"), PublicOffer.choose(found(), listOf("https://BOX.Example.invalid:443/")))
        assertEquals(Offer("https://box.example.invalid:8443/m/", "box.example.invalid:8443"), PublicOffer.choose(found(), listOf("https://box.example.invalid:8443/m/")))
        assertEquals(Offer(box, "box.example.invalid"), PublicOffer.choose(found(), listOf("https://box.example.invalid")))
    }

    @Test
    fun aPublicIpAddressCounts() {
        assertEquals(Offer("https://203.0.113.7:8443/", "203.0.113.7:8443"), PublicOffer.choose(found(), listOf("https://203.0.113.7:8443/")))
        assertEquals(Offer("https://[2001:db8::7]/", "[2001:db8::7]"), PublicOffer.choose(found(), listOf("https://[2001:db8::7]/")))
    }

    @Test
    fun noOfferWhereTheServerHasAPublicAddressAlready() {
        assertNull("by link, QR or hand", PublicOffer.choose(found(remote = "https://other.example.invalid/"), listOf(box)))
        assertNull("the same address", PublicOffer.choose(found(remote = box), listOf(box)))
        assertNull("a plain one is the user's too", PublicOffer.choose(found(remote = "http://other.example.invalid/"), listOf(box)))
    }

    @Test
    fun noOfferForTheHomeNetworkAlone() {
        val home = listOf(
            lan, "https://192.168.1.77:8099/", "https://10.1.2.3/", "https://172.16.0.9/", "https://172.31.255.1/", "https://127.0.0.1:8099/",
            "https://169.254.3.4/", "https://100.64.1.1/", "https://0.0.0.0/", "https://224.0.0.1/", "https://massimo.local:8099/", "https://massimo.local./",
            "https://box.lan/", "https://box.internal/", "https://box.home.arpa/", "https://localhost/", "https://box.home/", "https://nas.corp/", "https://nas.intranet/", "https://box.localdomain/", "https://box/", "https://[::1]:8099/",
            "https://[fd00::20]:8099/", "https://[fe80::1]/", "https://[::]/", "https://[::ffff:192.168.1.5]/", "https://[ff02::1]/",
            "https://[64:ff9b::c0a8:105]/", "https://[64:ff9b::192.168.1.5]/", "https://[2002:c0a8:105::1]/", "https://[2002:7f00:1::]/",
        )
        for (a in home) assertNull(a, PublicOffer.choose(found(), listOf(a)))
        assertNull(PublicOffer.choose(found(), home))
        // just outside the ranges: public
        for (a in listOf("https://172.32.0.1/", "https://172.15.0.1/", "https://100.128.0.1/", "https://11.0.0.1/", "https://193.168.1.1/")) {
            assertEquals(a, a, PublicOffer.choose(found(), listOf(a))?.address)
        }
    }

    @Test
    fun theServersOwnAddressesAreNoCandidates() {
        // its own LAN address by another name of the same place, and those it told of before (home)
        val named = Server("s1", "Home", "node-a", "https://home.example.invalid:8099/", "", "", Server.ASK_START, false)
        assertNull(PublicOffer.choose(named, listOf("https://home.example.invalid:8099/")))
        assertEquals("another port is another place", "https://home.example.invalid/", PublicOffer.choose(named, listOf("https://home.example.invalid/"))?.address)
        assertNull(PublicOffer.choose(found(home = listOf("https://nas.example.invalid:8099/")), listOf("https://nas.example.invalid:8099/")))
    }

    @Test
    fun noOfferForAPlainAddress() {
        assertNull(PublicOffer.choose(found(), listOf("http://box.example.invalid/")))
        assertNull(PublicOffer.choose(found(), listOf("ftp://box.example.invalid/", "box.example.invalid", "//box.example.invalid/", "")))
        // the plain one counts for nothing: the one https address beside it is offered
        assertEquals(box, PublicOffer.choose(found(), listOf("http://other.example.invalid/", box))?.address)
    }

    @Test
    fun noOfferWhereTwoAddressesArePublic() {
        assertNull(PublicOffer.choose(found(), listOf(box, "https://other.example.invalid/")))
        assertNull("one host at two ports", PublicOffer.choose(found(), listOf(box, "https://box.example.invalid:8099/")))
        assertEquals("the same address twice is one", box, PublicOffer.choose(found(), listOf(box, "https://BOX.example.invalid/"))?.address)
    }

    @Test
    fun noOfferForAnAddressTheAppWouldNotSave() {
        for (a in listOf(
            "https://user@box.example.invalid/", "https://user:pw@box.example.invalid/", "https://@box.example.invalid/",
            "https://box.example.invalid/#x", "https://box.example.invalid/?a=b", "https://box.example.invalid/m", "https://box.example.invalid/ m/",
            "https://box.example.invalid:0/", "https://box.example.invalid:99999/", "https://box.example.invalid:x/", "https://box.example.invalid:/x/",
            "https:///", "https://", "https://.example.invalid/", "https://box..example.invalid/", "https://-box.example.invalid/",
            "https://box_1.example.invalid/", "https://1.2.3/", "https://1.2.3.999/", "https://[2001:db8::7/", "https://[2001:db8::g]/",
            "https://box.example.invalid:8099:1/", "https://012.0.0.1/", "https://8.08.8.8/", "https://[::ffff:010.1.1.1]/", "https://[64:ff9b::08.8.8.8]/", "https://" + "a".repeat(64) + ".example.invalid/",
        )) assertNull(a, PublicOffer.choose(found(), listOf(a)))
        // the bad one is no candidate: the good one beside it is offered
        assertEquals(box, PublicOffer.choose(found(), listOf("https://user@other.example.invalid/", box))?.address)
    }

    @Test
    fun noOfferForAnAddressDeclinedBefore() {
        assertNull(PublicOffer.choose(found(declined = setOf(box)), listOf(box, lan)))
        // another address is asked for
        assertEquals("https://other.example.invalid/", PublicOffer.choose(found(declined = setOf(box)), listOf("https://other.example.invalid/"))?.address)
    }

    @Test
    fun noOfferWhereTheLinkListsNone() {
        assertNull(PublicOffer.choose(found(), emptyList()))
    }

    @Test
    fun aNameOfOtherScriptsIsShownAsTheAppDialsIt() {
        val offer = PublicOffer.choose(found(), listOf("https://bücher.example.invalid:8443/"))
        assertEquals(Offer("https://xn--bcher-kva.example.invalid:8443/", "xn--bcher-kva.example.invalid:8443", "bücher.example.invalid"), offer)
        // the address saved is one the app's own check takes
        assertEquals(offer?.address, ServerStore.address(offer!!.address))
        // a name the box wrote in punycode already reads in its own letters beside it
        assertEquals(
            Offer("https://xn--bcher-kva.example.invalid/", "xn--bcher-kva.example.invalid", "bücher.example.invalid"),
            PublicOffer.choose(found(), listOf("https://xn--bcher-kva.example.invalid/")),
        )
        // an ASCII name and an IP address have no other form
        assertEquals("", PublicOffer.choose(found(), listOf(box))?.unicode)
        assertEquals("", PublicOffer.choose(found(), listOf("https://203.0.113.7/"))?.unicode)
    }

    @Test
    fun theNatAndSixToFourFormsAreJudgedByTheirIpv4Address() {
        // NAT64 (64:ff9b::/96) and 6to4 (2002::/16) hold an IPv4 address: public only where that is
        assertEquals("https://[64:ff9b::8.8.8.8]/", PublicOffer.choose(found(), listOf("https://[64:ff9b::8.8.8.8]/"))?.address)
        assertEquals("https://[64:ff9b::808:808]/", PublicOffer.choose(found(), listOf("https://[64:ff9b::808:808]/"))?.address)
        assertEquals("https://[2002:808:808::1]/", PublicOffer.choose(found(), listOf("https://[2002:808:808::1]/"))?.address)
        assertEquals("https://[::ffff:8.8.8.8]/", PublicOffer.choose(found(), listOf("https://[::ffff:8.8.8.8]/"))?.address)
    }

    @Test
    fun theLinksOwnHomeNamesAreNoCandidates() {
        // a name of the box at home that is no reserved one (MASSIMO_LAN_ADDRESSES), told by the link's lan and proxy_lan
        val name = "https://massimo.fritz.example.invalid:8099/"
        val proxy = "https://proxy.example.invalid/"
        assertEquals("the public one beside the box's own name", box, PublicOffer.choose(found(), listOf(name, box), lan = listOf(name))?.address)
        assertEquals("beside the proxy's", box, PublicOffer.choose(found(), listOf(proxy, box), proxy = listOf(proxy))?.address)
        assertNull("the box's name alone", PublicOffer.choose(found(), listOf(name), lan = listOf(name)))
        assertNull("the proxy's alone", PublicOffer.choose(found(), listOf(proxy), proxy = listOf(proxy)))
        assertNull("without the link's word it would be one", PublicOffer.choose(found(), listOf(name, box, proxy)))
        // what the server told of before (home, homeProxy) counts as well
        val told = Server("s1", "Home", "node-a", lan, "", "", Server.ASK_START, false, homeProxy = listOf(proxy))
        assertNull(PublicOffer.choose(told, listOf(proxy)))
    }

    @Test
    fun aDeclinedOriginIsDeclinedAtEveryPath() {
        val a = "https://box.example.invalid/m/"
        assertNull("another path of the same host", PublicOffer.choose(found(declined = setOf(box)), listOf(a)))
        assertNull("a file written with a full address", PublicOffer.choose(found(declined = setOf("https://BOX.example.invalid:443/x/")), listOf(box)))
        assertEquals("another port is another origin", "https://box.example.invalid:8443/", PublicOffer.choose(found(declined = setOf(box)), listOf("https://box.example.invalid:8443/"))?.address)
    }

    @Test
    fun anOwnAddressWithTheRootDotMatchesTheCandidate() {
        val dotted = Server("s1", "Home", "node-a", "https://nas.example.invalid.:8099/", "", "", Server.ASK_START, false, home = listOf("https://nas.example.invalid./"))
        assertNull("the home address", PublicOffer.choose(dotted, listOf("https://nas.example.invalid/")))
        assertNull("the link's lan", PublicOffer.choose(found(), listOf("https://nas.example.invalid/"), lan = listOf("https://nas.example.invalid./")))
        assertNull("the LAN address", PublicOffer.choose(dotted, listOf("https://nas.example.invalid:8099/")))
        assertNull("declined", PublicOffer.choose(found(declined = setOf("https://box.example.invalid./")), listOf(box)))
        assertEquals("another host stays one", "https://other.example.invalid/", PublicOffer.choose(dotted, listOf("https://nas.example.invalid/", "https://other.example.invalid./"))?.address)
    }

    // the app's list of names of the home network holds every suffix of the server's own list (internal/server/private-suffixes.txt)
    @Test
    fun theHomeSuffixesHoldTheServersPrivateSuffixes() {
        // the module's directory is the test's working directory: the repository's root is three above it
        val file = generateSequence(java.io.File("").absoluteFile) { it.parentFile }.map { java.io.File(it, "internal/server/private-suffixes.txt") }.firstOrNull { it.isFile }
        org.junit.Assert.assertNotNull("internal/server/private-suffixes.txt is found above ${java.io.File("").absolutePath}", file)
        val suffixes = file!!.readLines().map { it.trim() }.filter { it.isNotEmpty() && !it.startsWith("#") }.map { it.removePrefix(".") }
        org.junit.Assert.assertTrue("the file lists suffixes", suffixes.size >= 5)
        for (suffix in suffixes) org.junit.Assert.assertTrue(".$suffix is a home suffix of the app", suffix in PublicOffer.homeSuffixes)
    }
}
