package provider

import (
	"fmt"
	"os"
	"sync"
	"time"
)

var (
	lifecycleFilePath = "/tmp/terraform-lifecycle-debug.txt"
	lifecycleFileMu   sync.Mutex
)

func appendLifecycleFileLogWithPath(path, name, phase string, extra map[string]interface{}) {
	lifecycleFileMu.Lock()
	defer lifecycleFileMu.Unlock()

	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()

	line := fmt.Sprintf("%s %s %s", time.Now().Format(time.RFC3339Nano), name, phase)
	for k, v := range extra {
		line += fmt.Sprintf(" %s=%v", k, v)
	}

	fmt.Fprintln(f, line)
}

func logLifecycleWithPath(path, name string) func() {
	start := time.Now()

	appendLifecycleFileLogWithPath(path, name, "enter", nil)

	return func() {
		appendLifecycleFileLogWithPath(path, name, "exit", map[string]interface{}{
			"duration": time.Since(start),
		})
	}
}

func logLifecycle(name string) func() {
	return logLifecycleWithPath(lifecycleFilePath, name)
}

func updateLogPath(model ExampleResourceModel) {
	if !model.LogFile.IsNull() && !model.LogFile.IsUnknown() {
		lifecycleFilePath = model.LogFile.ValueString()
	}
}
