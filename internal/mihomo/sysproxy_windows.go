//go:build windows

package mihomo

import "golang.org/x/sys/windows/registry"

// DetectOSSystemProxy reads the Windows per-user Internet Settings ProxyEnable flag.
// Read-only; returns StateUnknown on registry errors.
func DetectOSSystemProxy() TriState {
	k, err := registry.OpenKey(
		registry.CURRENT_USER,
		`Software\Microsoft\Windows\CurrentVersion\Internet Settings`,
		registry.QUERY_VALUE,
	)
	if err != nil {
		return StateUnknown
	}
	defer k.Close()

	val, _, err := k.GetIntegerValue("ProxyEnable")
	if err != nil {
		return StateUnknown
	}
	if val != 0 {
		return StateOn
	}
	return StateOff
}
