// SPDX-FileCopyrightText: Copyright The Lima Authors
// SPDX-License-Identifier: Apache-2.0

package qemu

import (
	"regexp"
	"testing"
	"time"

	"gotest.tools/v3/assert"

	"github.com/lima-vm/lima/v2/pkg/autostart/systemd"
)

// TestSystemdUnitLetsGuestShutDown guards the stop budget of autostarted instances on Linux.
// systemd must send SIGTERM to the host agent only (KillMode=mixed): with the default
// control-group mode, QEMU gets SIGTERM too and exits at once, without shutting the guest down.
// TimeoutStopSec must leave Stop the full gracefulStopTimeout before systemd kills the unit.
func TestSystemdUnitLetsGuestShutDown(t *testing.T) {
	assert.Assert(t, regexp.MustCompile(`(?m)^KillMode=mixed$`).MatchString(systemd.Template),
		"unit must set KillMode=mixed")
	m := regexp.MustCompile(`(?m)^TimeoutStopSec=(\S+)$`).FindStringSubmatch(systemd.Template)
	assert.Assert(t, m != nil, "unit has no TimeoutStopSec")
	stopTimeout, err := time.ParseDuration(m[1] + "s")
	assert.NilError(t, err)
	assert.Assert(t, stopTimeout > gracefulStopTimeout,
		"TimeoutStopSec %v must exceed gracefulStopTimeout %v", stopTimeout, gracefulStopTimeout)
	assert.Assert(t, !regexp.MustCompile(`(?m)^TimeoutSec=`).MatchString(systemd.Template),
		"TimeoutSec also sets the stop timeout")
}
