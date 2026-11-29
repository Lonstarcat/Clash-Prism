//go:build !darwin && !windows

package mihomo

import "os"

func DetectOSSystemProxy() TriState {
	if os.Getenv("HTTP_PROXY") != "" || os.Getenv("http_proxy") != "" ||
		os.Getenv("HTTPS_PROXY") != "" || os.Getenv("https_proxy") != "" ||
		os.Getenv("ALL_PROXY") != "" || os.Getenv("all_proxy") != "" {
		return StateOn
	}
	return StateUnknown
}
