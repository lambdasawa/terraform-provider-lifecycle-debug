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

func setLifecycleLogFile(path string) {
	lifecycleFileMu.Lock()
	defer lifecycleFileMu.Unlock()

	lifecycleFilePath = path
}

func appendLifecycleFileLog(name, phase string, extra map[string]interface{}) {
	lifecycleFileMu.Lock()
	defer lifecycleFileMu.Unlock()

	f, err := os.OpenFile(lifecycleFilePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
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

// logLifecycle logs entry/exit and duration for a named lifecycle step.
func logLifecycle(name string) func() {
	start := time.Now()

	appendLifecycleFileLog(name, "enter", nil)

	return func() {
		appendLifecycleFileLog(name, "exit", map[string]interface{}{
			"duration": time.Since(start),
		})
	}
}
