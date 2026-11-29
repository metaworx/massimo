- Android app: closing the list while it searches the LAN no longer holds
  the app up until Android ends it as not responding: the search's calls
  into the system are made off the main thread (`app/README.md`).
