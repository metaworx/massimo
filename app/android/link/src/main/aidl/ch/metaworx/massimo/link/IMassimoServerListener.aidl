// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo.link;

// IMassimoServerListener is what the add-on tells the app: the status as
// JSON text, at each change. oneway, so that the add-on never waits for an
// app that Android has frozen.
oneway interface IMassimoServerListener {
    void onStatus(String json);
}
