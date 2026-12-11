- A line without a newline, sent by a proxy client or by a host that
  answers as a Cube, no longer grows the server's memory without
  limit: lines over 64 KiB close the connection.
