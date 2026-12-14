- The Android app no longer takes a server's clock from a plain http://
  answer: a forged one could have it sign a bound login's proofs ahead
  of time. It takes the clock of the server's https:// address, if any.
