// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

/**
 * LinkKey is the bridge's `linkKey` (AP ServerTrust, the link's `ca`): whether
 * the signed answer at a link's address carries the CA key whose fingerprint
 * the link names. [key] is the key an address proves for a node
 * ([ServerApi.linkKey]); a key that matches is kept in [proven], for the save
 * of the link's server (`ServerStore.saveLinked`), and a key that does not
 * keeps nothing.
 */
internal class LinkKey(private val key: (url: String, node: String) -> String, private val proven: Proven) {
    /** valid reports whether the arguments are of the forms and sizes the call takes: [ca] is `SHA256:` and a text. */
    fun valid(url: String, node: String, ca: String): Boolean =
        url.length <= MAX_LENGTH && node.length <= ServerStore.MAX_TEXT && ca.startsWith("SHA256:") && ca.length <= MAX_LENGTH

    /** asked reports whether the address is one that is asked: `https://`, written as a name, with a node. */
    fun asked(url: String, node: String): Boolean = url.startsWith("https://") && !Origins.numbered(url) && node.isNotEmpty()

    /**
     * ask is whether the key the signed answer at [url] carries for [node] has the fingerprint [ca]. It throws where the
     * address proves nothing or is not reached.
     */
    fun ask(url: String, node: String, ca: String): Boolean {
        val found = key(url, node)
        val match = CaTrust.fingerprintOf(found) == ca
        if (match) proven.linked(node, ca, found, url)
        return match
    }

    private companion object {
        const val MAX_LENGTH = 4096
    }
}
