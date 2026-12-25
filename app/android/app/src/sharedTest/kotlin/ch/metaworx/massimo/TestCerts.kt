// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo

import org.json.JSONObject
import java.io.ByteArrayOutputStream
import java.io.File
import java.math.BigInteger
import java.security.AlgorithmParameters
import java.security.KeyFactory
import java.security.KeyPair
import java.security.KeyPairGenerator
import java.security.PrivateKey
import java.security.PublicKey
import java.security.Signature
import java.security.cert.CertificateFactory
import java.security.cert.X509Certificate
import java.security.spec.ECGenParameterSpec
import java.security.spec.ECParameterSpec
import java.security.spec.ECPrivateKeySpec
import java.text.SimpleDateFormat
import java.util.Base64
import java.util.Date
import java.util.Locale
import java.util.TimeZone

/**
 * TestCerts makes the certificates of a fake box at test time: a CA with a
 * box CA's subject, server certificates it signs, self-signed ones and
 * signing certificates, with fresh keys. The test classes have no library
 * for it, so the DER is written here.
 */
object TestCerts {
    /** Made is a certificate with the key of its own. */
    class Made(val cert: X509Certificate, val key: PrivateKey) {
        /** ca is the public key in a [Pin]'s form. */
        val ca: String get() = Base64.getEncoder().encodeToString(cert.publicKey.encoded)
    }

    private const val DAY = 24L * 60 * 60 * 1000

    fun keys(): KeyPair = KeyPairGenerator.getInstance("EC").apply { initialize(ECGenParameterSpec("secp256r1")) }.generateKeyPair()

    /** box is a CA as a box's, `Massimo box CA` and eight digits, with a name limit. */
    fun box(digits: String = "0badcafe", keys: KeyPair = keys()): Made {
        val cn = "Massimo box CA $digits"
        val cert = make(cn, keys.public, cn, keys.private, ca = true, permitted = listOf("local", "home.arpa"), excluded = listOf(".co.uk"))
        return Made(cert, keys.private)
    }

    /** leaf is a server certificate [by] signs, for 127.0.0.1 and localhost, valid from [from] to [until] days from now. */
    fun leaf(by: Made, cn: String = "massimo", from: Int = -1, until: Int = 30): Made {
        val keys = keys()
        return Made(make(cn, keys.public, by.cert.subjectCn(), by.key, from = from, until = until, names = true), keys.private)
    }

    /** selfSigned is a certificate of its own, as a server's before the CA. */
    fun selfSigned(cn: String = "massimo"): Made {
        val keys = keys()
        return Made(make(cn, keys.public, cn, keys.private, names = true), keys.private)
    }

    /** proofCert is a signing certificate [by] signs, as the signed answer's. */
    fun proofCert(by: Made, cn: String = "massimo server proof", from: Int = -1, until: Int = 30): Made {
        val keys = keys()
        return Made(make(cn, keys.public, by.cert.subjectCn(), by.key, from = from, until = until), keys.private)
    }

    /** sign is text signed by [key], as the server signs a statement and an answer. */
    fun sign(text: String, key: PrivateKey): String {
        val s = Signature.getInstance("SHA256withECDSA")
        s.initSign(key)
        s.update(text.toByteArray(Charsets.UTF_8))
        return Base64.getEncoder().encodeToString(s.sign())
    }

    /** statement is a key statement of [kind] signed by [by]: for [node], naming [pinned] and the new CA [new]. */
    fun statement(kind: String, node: String, pinned: String, new: Made, by: Made): JSONObject {
        val text = listOf("massimo key statement v1", kind, node, pinned, new.ca, "2026-12-14").joinToString("\n")
        return JSONObject().put("text", text).put("signature", sign(text, by.key))
            .put("certificate", if (kind == "certificate") Base64.getEncoder().encodeToString(by.cert.encoded) else "")
    }

    /** answer is a signed answer of [signer]'s for the request [asked], naming [kind] and [value]. */
    fun answer(signer: Made, asked: JSONObject, node: String, kind: String, value: String): JSONObject {
        val text = listOf("massimo server proof v1", asked.getString("purpose"), asked.getString("nonce"), node, kind, value).joinToString("\n")
        return JSONObject().put("text", text).put("signature", sign(text, signer.key))
            .put("certificate", Base64.getEncoder().encodeToString(signer.cert.encoded))
    }

    /** vector reads a test vector of the Go server's, from the repository. */
    fun vector(path: String): JSONObject = JSONObject(File("../../../$path").readText())

    /** vectorKey is the fake box CA of the Go vectors (identity_key_vector.json), a test key of no box. */
    fun vectorKey(): PrivateKey = privateKey(vector("internal/store/testdata/identity_key_vector.json").getJSONObject("ca").getString("private_hex"))

    /** privateKey is the P-256 private key of [hex], for the fake keys of the Go vectors. */
    fun privateKey(hex: String): PrivateKey {
        val curve = AlgorithmParameters.getInstance("EC").apply { init(ECGenParameterSpec("secp256r1")) }
        return KeyFactory.getInstance("EC").generatePrivate(ECPrivateKeySpec(BigInteger(hex, 16), curve.getParameterSpec(ECParameterSpec::class.java)))
    }

    fun certificate(b64: String): X509Certificate = parse(Base64.getDecoder().decode(b64))

    private fun parse(der: ByteArray): X509Certificate =
        CertificateFactory.getInstance("X.509").generateCertificate(der.inputStream()) as X509Certificate

    private fun X509Certificate.subjectCn(): String = subjectX500Principal.getName("RFC2253").removePrefix("CN=")

    private fun make(
        cn: String,
        subjectKey: PublicKey,
        issuerCn: String,
        signer: PrivateKey,
        from: Int = -1,
        until: Int = 30,
        ca: Boolean = false,
        names: Boolean = false,
        permitted: List<String> = emptyList(),
        excluded: List<String> = emptyList(),
    ): X509Certificate {
        val algorithm = seq(oid(1, 2, 840, 10045, 4, 3, 2))
        val extensions = mutableListOf<ByteArray>()
        if (ca) extensions.add(extension(oid(2, 5, 29, 19), seq(tlv(0x01, byteArrayOf(-1))), critical = true))
        if (names) {
            val san = seq(tlv(0x82, "localhost".toByteArray()), tlv(0x87, byteArrayOf(127, 0, 0, 1)))
            extensions.add(extension(oid(2, 5, 29, 17), san, critical = false))
        }
        if (permitted.isNotEmpty()) {
            fun subtrees(tag: Int, list: List<String>) = tlv(tag, join(list.map { seq(tlv(0x82, it.toByteArray())) }))
            val ranges = tlv(0xa0, join(permitted.map { seq(tlv(0x82, it.toByteArray())) } + seq(tlv(0x87, byteArrayOf(-64, -88, 0, 0, -1, -1, 0, 0)))))
            val limit = if (excluded.isEmpty()) seq(ranges) else seq(ranges, subtrees(0xa1, excluded))
            extensions.add(extension(oid(2, 5, 29, 30), limit, critical = true))
        }
        val now = System.currentTimeMillis()
        val body = mutableListOf(
            tlv(0xa0, integer(BigInteger.valueOf(2))),
            integer(BigInteger(63, java.security.SecureRandom()).add(BigInteger.ONE)),
            algorithm,
            name(issuerCn),
            seq(time(Date(now + from * DAY)), time(Date(now + until * DAY))),
            name(cn),
            subjectKey.encoded,
        )
        if (extensions.isNotEmpty()) body.add(tlv(0xa3, tlv(0x30, join(extensions))))
        val tbs = tlv(0x30, join(body))
        val s = Signature.getInstance("SHA256withECDSA")
        s.initSign(signer)
        s.update(tbs)
        return parse(seq(tbs, algorithm, tlv(0x03, byteArrayOf(0) + s.sign())))
    }

    private fun extension(oid: ByteArray, value: ByteArray, critical: Boolean) =
        if (critical) seq(oid, tlv(0x01, byteArrayOf(-1)), tlv(0x04, value)) else seq(oid, tlv(0x04, value))

    private fun name(cn: String) = seq(tlv(0x31, seq(oid(2, 5, 4, 3), tlv(0x0c, cn.toByteArray()))))

    private fun time(at: Date): ByteArray {
        val f = SimpleDateFormat("yyMMddHHmmss'Z'", Locale.ROOT).apply { timeZone = TimeZone.getTimeZone("UTC") }
        return tlv(0x17, f.format(at).toByteArray())
    }

    private fun integer(v: BigInteger) = tlv(0x02, v.toByteArray())

    private fun oid(vararg arcs: Int): ByteArray {
        val out = ByteArrayOutputStream()
        out.write(arcs[0] * 40 + arcs[1])
        for (arc in arcs.drop(2)) {
            var shift = 28
            while (shift > 0 && arc ushr shift == 0) shift -= 7
            while (shift > 0) {
                out.write(0x80 or ((arc ushr shift) and 0x7f))
                shift -= 7
            }
            out.write(arc and 0x7f)
        }
        return tlv(0x06, out.toByteArray())
    }

    private fun seq(vararg parts: ByteArray) = tlv(0x30, join(parts.toList()))

    private fun join(parts: List<ByteArray>): ByteArray = ByteArrayOutputStream().also { o -> parts.forEach(o::write) }.toByteArray()

    private fun tlv(tag: Int, value: ByteArray): ByteArray {
        val out = ByteArrayOutputStream()
        out.write(tag)
        val n = value.size
        if (n < 128) {
            out.write(n)
        } else {
            val bytes = BigInteger.valueOf(n.toLong()).toByteArray().dropWhile { it == 0.toByte() }.toByteArray()
            out.write(0x80 or bytes.size)
            out.write(bytes)
        }
        out.write(value)
        return out.toByteArray()
    }
}
