// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/tlscommand.tsx
 *
 * The command that prints the server's certificate on its box, as the
 * texts that name it (header.selfSigned) put it in their {command}: code
 * that copies itself, inside the sentence (AP MobileApp v1.7, D194-D).
 */

import { Copy } from "./copy";

/** TLS_COMMAND is the command that prints the certificate's fingerprint on the server's box. */
export const TLS_COMMAND = "massimo tls show";

/** TlsCommand is TLS_COMMAND as code with its copy icon, for the {command} of a text (tParts). */
export function TlsCommand() {
  return <Copy text={TLS_COMMAND} icon cls="mono tls-command" />;
}
