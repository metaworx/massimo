- The Android app sends no session check or revoke code by itself over
  `http://`, and makes and sends no key there: the fingerprint login and
  Store login need an `https://` address, the home network too.
