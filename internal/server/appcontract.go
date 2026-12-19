// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// AppContractMin is the lowest contract version of the app's bridge
// (massimo.version, app/android/.../raw/bridge.js) at which this server's
// page works as it is meant to: GET /healthz says it as app_contract.min
// (AP AppPages v1.4, Block 22, D30-A), the app's list and the page itself
// compare it with the app's own number and say "Update the app".
//
// It is the one source of the number. It holds while the contract number
// rises with every app release that changes what the app asks of a server
// or what a page of it needs, not for bridge changes alone (docs/app.md,
// "What the number says of a server"). Version 9 is the lowest at which
// the page works as it is meant to: its calls up to 9 change what it does,
// the bound login's proof and login.off (8) and login.keep(trade) (9). A
// call the page does without, at no loss but a message's words, does not
// raise it (Block 17's codeTaken and codeWasTaken at 12 have a full
// fallback).
//
// The field is read where the TLS is not proven, so it only shows a
// message: nothing is allowed, loosened or hidden by it.
const AppContractMin = 9

// appContractMin is the number /healthz says: AppContractMin, or the
// hidden option's of a test server (serve -app-contract-min).
func (s *Server) appContractMin() int {
	if s.opts.AppContractMin > 0 {
		return s.opts.AppContractMin
	}
	return AppContractMin
}
