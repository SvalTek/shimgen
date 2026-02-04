package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

func main() {
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s -name OUT [-cwd inherit|target] <cmd> [cmdArgs...] [-- embeddedArgs...]\n\n", filepath.Base(os.Args[0]))
		fmt.Fprintln(os.Stderr, "Positional arguments:")
		fmt.Fprintln(os.Stderr, "  <cmd> [cmdArgs...]       Baked command and fixed args. Path-like args are frozen to absolute at build time.")
		fmt.Fprintln(os.Stderr, "  -- embeddedArgs...       Optional fixed args appended before runtime args.")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Examples:")
		fmt.Fprintln(os.Stderr, "  shimgen -name mytool python scripts/main.py")
		fmt.Fprintln(os.Stderr, "  shimgen -name mytool ./lua ./app/main.lua -- --no-color")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Flags:")
		flag.PrintDefaults()
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Notes:")
		fmt.Fprintln(os.Stderr, "  -cwd=target requires a path-like baked entrypoint: either <cmd> or its first arg must be path-like.")
		fmt.Fprintln(os.Stderr, "  For interpreter-style commands, put the script path as the first arg: e.g. python ./scripts/main.py")
	}

	name := flag.String("name", "", "output shim exe name")
	cwd := flag.String("cwd", "inherit", "cwd mode: inherit | target")
	flag.Parse()

	if *name == "" {
		flag.Usage()
		die("name is required")
	}
	if *cwd != "inherit" && *cwd != "target" {
		flag.Usage()
		die("cwd must be inherit or target")
	}

	args := flag.Args()
	if len(args) == 0 {
		flag.Usage()
		die("no target command provided")
	}

	split := -1
	for i, a := range args {
		if a == "--" {
			split = i
			break
		}
	}

	var baked []string
	var embedded []string

	if split == -1 {
		baked = args
	} else {
		baked = args[:split]
		embedded = args[split+1:]
	}

	if len(baked) == 0 {
		flag.Usage()
		die("no baked command before --")
	}

	baked = absolutizePaths(baked)
	embedded = absolutizePaths(embedded)

	bakedSrc := quoteSlice(baked)
	embeddedSrc := quoteSlice(embedded)

	source := shimTemplate
	source = strings.ReplaceAll(source, "{{BAKED}}", bakedSrc)
	source = strings.ReplaceAll(source, "{{EMBEDDED}}", embeddedSrc)
	source = strings.ReplaceAll(source, "{{CWD}}", *cwd)

	tmp, err := os.MkdirTemp("", "shimgen-*")
	if err != nil {
		die(err.Error())
	}
	defer os.RemoveAll(tmp)

	mainGo := filepath.Join(tmp, "main.go")
	if err := os.WriteFile(mainGo, []byte(source), 0644); err != nil {
		die(err.Error())
	}
	tmpGoMod := filepath.Join(tmp, "go.mod")
	if err := os.WriteFile(tmpGoMod, []byte("module shimgen.local\n\ngo 1.25.1\n"), 0644); err != nil {
		die(err.Error())
	}

	cmd := exec.Command(
		"go", "build",
		"-ldflags=-s -w",
		"-o", *name,
	)
	cmd.Dir = tmp
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		os.Exit(1)
	}
}

// absolutizePaths turns path-like args into absolute paths, but leaves plain command names alone.
// Path-like means: contains '/' or '\\' or starts with '.' (./, ../).
func absolutizePaths(in []string) []string {
	out := make([]string, len(in))
	for i, v := range in {
		isPath := strings.ContainsRune(v, '/') || strings.ContainsRune(v, '\\') || strings.HasPrefix(v, ".")
		if isPath {
			if abs, err := filepath.Abs(v); err == nil {
				out[i] = abs
				continue
			}
		}
		out[i] = v
	}
	return out
}

func quoteSlice(s []string) string {
	out := make([]string, len(s))
	for i, v := range s {
		out[i] = strconv.Quote(v)
	}
	return strings.Join(out, ",")
}

func die(msg string) {
	fmt.Fprintln(os.Stderr, msg)
	os.Exit(1)
}

const shimTemplate = `
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

var baked = []string{ {{BAKED}} }
var embedded = []string{ {{EMBEDDED}} }
const cwdMode = "{{CWD}}"

func main() {
	if len(baked) == 0 {
		os.Exit(1)
	}

	args := make([]string, 0, len(baked)+len(embedded)+len(os.Args))
	args = append(args, baked[1:]...)
	args = append(args, embedded...)
	args = append(args, os.Args[1:]...)

	cmd := exec.Command(baked[0], args...)

	switch cwdMode {
	case "target":
		if isPathLike(baked[0]) {
			cmd.Dir = filepath.Dir(baked[0])
		} else if len(baked) > 1 && isPathLike(baked[1]) {
			cmd.Dir = filepath.Dir(baked[1])
		} else {
			fmt.Fprintf(os.Stderr, "shim: -cwd=target requires a path-like baked entrypoint (baked[0] or baked[1]); baked=%q\n", baked)
			os.Exit(1)
		}
	case "inherit":
		// leave as-is
	}

	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			os.Exit(exitErr.ExitCode())
		}
		os.Exit(1)
	}
}

func isPathLike(v string) bool {
	return strings.ContainsRune(v, '/') || strings.ContainsRune(v, '\\') || strings.HasPrefix(v, ".")
}
`
