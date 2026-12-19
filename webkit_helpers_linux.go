//go:build linux

package main

import (
	"fmt"
	"os"
)

func webkitHelperCandidates() []string {
	return []string{
		"/usr/lib/webkit2gtk-4.1/WebKitNetworkProcess",
		"/usr/lib/x86_64-linux-gnu/webkit2gtk-4.1/WebKitNetworkProcess",
	}
}

func requireWebKitHelpers() error {
	return requireWebKitHelperPaths(webkitHelperCandidates())
}

func requireWebKitHelperPaths(paths []string) error {
	for _, path := range paths {
		if st, err := os.Stat(path); err == nil && !st.IsDir() {
			return nil
		}
	}
	return fmt.Errorf("WebKitGTK 4.1 helpers are missing; install webkit2gtk-4.1 and start the client again")
}
