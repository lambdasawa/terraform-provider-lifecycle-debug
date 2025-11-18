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

func appendLifecycleLogWithCommand(command, name, phase string) {
	lifecycleLogMu.Lock()
	defer lifecycleLogMu.Unlock()

	payload := map[string]interface{}{
		"time":  time.Now().Format(time.RFC3339Nano),
		"name":  name,
		"phase": phase,
	}

	b, err := json.Marshal(payload)
	if err != nil {
		payload["request_error"] = err.Error()
		b, err = json.Marshal(payload)
		if err != nil {
			return
		}
	}

	cmd := exec.Command("sh", "-c", command)
	cmd.Stdin = bytes.NewReader(append(b, '\n'))

	_ = cmd.Run()
}

func logLifecycleWithCommand(command, name string) func() {
	appendLifecycleLogWithCommand(command, name, "enter")

	return func() {
		appendLifecycleLogWithCommand(command, name, "exit")
	}
}

func logLifecycle(name string) func() {
	return logLifecycleWithCommand(lifecycleLogCommand, name)
}

func updateLogCommand(model ExampleResourceModel) {
	if !model.LogCommand.IsNull() && !model.LogCommand.IsUnknown() {
		lifecycleLogCommand = model.LogCommand.ValueString()
	}
}
