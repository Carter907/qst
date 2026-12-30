package main

import (
	"runtime/debug"
	"testing"
)

func TestModuleVersion(t *testing.T) {
	for recorded, want := range map[string]string{
		"v0.1.0":      "0.1.0",
		"v0.2.0-rc.1": "0.2.0-rc.1",
		"(devel)":     "dev",
		"":            "dev",
	} {
		info := &debug.BuildInfo{Main: debug.Module{Version: recorded}}
		if got := moduleVersion(info); got != want {
			t.Errorf("moduleVersion(%q) = %q, want %q", recorded, got, want)
		}
	}
}
