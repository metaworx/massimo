// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo.link;

import ch.metaworx.massimo.link.IMassimoServerListener;

// IMassimoServer is what the app asks of the add-on "Massimo Server"
// (docs/app.md, "The server on the phone"): the bound service
// ch.metaworx.massimo.server.LinkService. The add-on checks who calls in
// every one of these (SecurityException for anyone but the app of the same
// signature). The status is the status object of the bridge's core.status()
// without its `addon` field, as JSON text.
//
// protocol() stays the first method for good, and a method is only ever
// added at the end, with Link.PROTOCOL raised where an old side would not
// cope: a method's transaction code is its place in this list.
interface IMassimoServer {
    int protocol();
    String status();
    String setMode(String mode);
    String setLan(boolean on);
    String setBoot(boolean on);
    void attach(IMassimoServerListener listener);
    void detach(IMassimoServerListener listener);
    void foreground(IMassimoServerListener listener, boolean on);
}
