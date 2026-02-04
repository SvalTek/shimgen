package main

import (
    "os"
    "path/filepath"
    "strings"
    "testing"
)

func TestAbsolutizePaths(t *testing.T) {
    tmp := t.TempDir()

    cwd, err := os.Getwd()
    if err != nil {
        t.Fatalf("Getwd: %v", err)
    }
    if err := os.Chdir(tmp); err != nil {
        t.Fatalf("Chdir: %v", err)
    }
    t.Cleanup(func() {
        _ = os.Chdir(cwd)
    })

    in := []string{"python", "./script.lua", "../other.lua", "nope"}
    out := absolutizePaths(in)

    if out[0] != "python" {
        t.Fatalf("expected non-path to remain, got %q", out[0])
    }
    if !filepath.IsAbs(out[1]) || !strings.HasSuffix(out[1], "script.lua") {
        t.Fatalf("expected absolute path for ./script.lua, got %q", out[1])
    }
    if !filepath.IsAbs(out[2]) || !strings.HasSuffix(out[2], "other.lua") {
        t.Fatalf("expected absolute path for ../other.lua, got %q", out[2])
    }
    if out[3] != "nope" {
        t.Fatalf("expected non-path to remain, got %q", out[3])
    }
}

func TestQuoteSlice(t *testing.T) {
    got := quoteSlice([]string{"a", "b c", "d"})
    want := "\"a\",\"b c\",\"d\""
    if got != want {
        t.Fatalf("quoteSlice mismatch: got %q want %q", got, want)
    }
}
