// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The codes of the label routes (labels_api.go; AP Apartments v1.4,
// Block 5), declared as errcodes.go declares its own. A target a label
// route does not find is refused with its own route's code: room_unknown,
// device_unknown, apartment_unknown or role_not_found.

var (
	codeLabelLanguageBad = errorCode("label_language_bad", "%q is no label language: de, en, fr, it, nl, pl or default", "language")
	codeLabelBad         = errorCode("label_bad", "a label is 1 to %d bytes of text without control characters", "max")
	codeLabelsNoStore    = errorCode("labels_no_store", "labels need the server's store, which this server has not")
)
