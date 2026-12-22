- The box refuses a browser handover whose TLS handshake offered no
  ALPN, as a proxy that ends TLS may send none; its refusal says a
  session is taken over from the home network, straight to the box.
