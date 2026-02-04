package main

import (
    "bytes"
    "os"
    "os/exec"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
)

func TestShimgenBuildAndRun(t *testing.T) {
    tmp := t.TempDir()

    shimgenExe := filepath.Join(tmp, "shimgen-test")
    if runtime.GOOS == "windows" {
        shimgenExe += ".exe"
    }

	build := exec.Command("go", "build", "-buildvcs=false", "-o", shimgenExe, ".")
    build.Stdout = os.Stdout
    build.Stderr = os.Stderr
    if err := build.Run(); err != nil {
        t.Fatalf("build shimgen: %v", err)
    }

    shimExe := filepath.Join(tmp, "shim-test")
    if runtime.GOOS == "windows" {
        shimExe += ".exe"
    }

    gen := exec.Command(shimgenExe, "-name", shimExe, "go", "env", "GOROOT")
    gen.Stdout = os.Stdout
    gen.Stderr = os.Stderr
    if err := gen.Run(); err != nil {
        t.Fatalf("generate shim: %v", err)
    }

    out, err := exec.Command(shimExe).Output()
    if err != nil {
        t.Fatalf("run shim: %v", err)
    }

    want, err := exec.Command("go", "env", "GOROOT").Output()
    if err != nil {
        t.Fatalf("go env GOROOT: %v", err)
    }

    gotTrim := strings.TrimSpace(string(bytes.TrimSpace(out)))
    wantTrim := strings.TrimSpace(string(bytes.TrimSpace(want)))
    if gotTrim != wantTrim {
        t.Fatalf("shim output mismatch: got %q want %q", gotTrim, wantTrim)
    }
}
