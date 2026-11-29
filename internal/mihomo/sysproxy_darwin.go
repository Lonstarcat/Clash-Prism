//go:build darwin

package mihomo

import (
	"context"
	"os/exec"
	"strings"
	"time"
)

// DetectOSSystemProxy checks macOS system proxy configuration via `scutil --proxy`.
// Read-only; returns StateUnknown if detection fails (never conflates unknown with OFF).
func DetectOSSystemProxy() TriState {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	out, err := exec.CommandContext(ctx, "scutil", "--proxy").Output()
	if err != nil {
		return StateUnknown
	}
	text := string(out)
	if strings.Contains(text, "HTTPEnable : 1") ||
		strings.Contains(text, "HTTPSEnable : 1") ||
		strings.Contains(text, "SOCKSEnable : 1") {
		return StateOn
	}
	if strings.Contains(text, "HTTPEnable : 0") || strings.Contains(text, "SOCKSEnable : 0") {
		return StateOff
	}
	return StateUnknown
}
