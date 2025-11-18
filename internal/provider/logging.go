// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"bytes"
	"encoding/json"
	"os/exec"
	"sync"
	"time"
)

var (
	lifecycleLogCommand = "cat >> /tmp/terraform-lifecycle-debug.txt"
	lifecycleLogMu      sync.Mutex
)

func appendLifecycleLogWithCommand(command, name, phase string, extra map[string]interface{}) {
	lifecycleLogMu.Lock()
	defer lifecycleLogMu.Unlock()

	payload := map[string]interface{}{
		"time":  time.Now().Format(time.RFC3339Nano),
		"name":  name,
		"phase": phase,
	}

	for k, v := range extra {
		payload[k] = v
	}

	b, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return
	}

	cmd := exec.Command("sh", "-c", command)
	cmd.Stdin = bytes.NewReader(append(b, '\n'))

	_ = cmd.Run()
}

func logLifecycleWithCommand(command, name string) func() {
	start := time.Now()

	appendLifecycleLogWithCommand(command, name, "enter", nil)

	return func() {
		appendLifecycleLogWithCommand(command, name, "exit", map[string]interface{}{
			"duration": time.Since(start),
		})
	}
}

func logLifecycle(name string) func() {
	return logLifecycleWithCommand(lifecycleLogCommand, name)
}

func updateLogCommand(model LifecycleDebugResourceModel) {
	if !model.LogCommand.IsNull() && !model.LogCommand.IsUnknown() {
		lifecycleLogCommand = model.LogCommand.ValueString()
	}
}
