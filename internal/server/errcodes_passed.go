// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The errors of a send to the Cube that a route passes on without
// commandError: the metadata write's (writeMetadata) and those of
// pairing's start and stop (AP ChangeRaces v1.3, Block 6, D11-B).

import (
	"errors"

	"go.metaworx.ch/massimo/internal/cubelan"
)

// cubeRefusal is err, an error a send to the Cube ended with, as the
// refusal with status, its English text the error's own: with the code
// cube_not_connected where the send met no connection
// (cubelan.ErrNotConnected), as a command's result has it; an error of
// any other kind keeps no code.
func cubeRefusal(status int, err error) error {
	if errors.Is(err, cubelan.ErrNotConnected) {
		return refuseSaying(status, err.Error(), codeCubeNotConnected)
	}
	return fail(status, "%v", err)
}
