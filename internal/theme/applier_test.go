package theme

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestIsSigmaOSInstalledRequiresPublicCLI(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("SigmaOS is only supported on Linux")
	}

	binDir := t.TempDir()
	t.Setenv("PATH", binDir)
	writeExecutable(t, filepath.Join(binDir, "sigmaos-theme-set"))

	if IsSigmaOSInstalled() {
		t.Fatal("IsSigmaOSInstalled() = true with only an internal command")
	}

	writeExecutable(t, filepath.Join(binDir, "sigmaos"))
	if !IsSigmaOSInstalled() {
		t.Fatal("IsSigmaOSInstalled() = false with public CLI")
	}
}

func writeExecutable(t *testing.T, path string) {
	t.Helper()
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
}
