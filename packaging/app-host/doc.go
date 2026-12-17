// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// Package apphost holds nothing a program uses: this directory is the source
// of the pages of the app's host, https://app.massimo.metaworx.ch
// (packaging/README.md, "The app's host"), and the package is its tests.
//
// The pages are add.html with add.js and app-host.css, privacy.html, CNAME
// and .nojekyll; build.sh makes them, with /.well-known/assetlinks.json
// from the signing certificates, into the folder the host's publishing
// workflow deploys; that workflow lives in the host's own repository,
// metaworx/massimo-app-host (packaging/README.md, "The app's host").
package apphost
