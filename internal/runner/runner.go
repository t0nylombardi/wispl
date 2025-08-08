package runner

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/t0nylombardi/wispl/internal/fsio"
)

func Run(ctx context.Context, code, lang string) (stdout, stderr string, err error) {
	tmpFile, cleanup, err := fsio.WriteTemp(code, lang)
	if err != nil {
		return "", "", err
	}
	defer cleanup()

	cmd := commandFor(lang, tmpFile)
	if cmd == nil {
		return "", "", fmt.Errorf("no runner for language: %s", lang)
	}

	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf

	// context timeout safety
	if ctx == nil {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
	}
	cmd = withContext(ctx, cmd)

	err = cmd.Run()
	return outBuf.String(), errBuf.String(), err
}

func commandFor(lang, file string) *exec.Cmd {
	switch lang {
	case "python":
		return exec.Command("python3", file)
	case "javascript":
		return exec.Command("node", file)
	case "bash":
		return exec.Command("bash", file)
	case "ruby":
		return exec.Command("ruby", file)
	case "go":
		// small trick: run a temp main with `go run`
		return exec.Command("go", "run", file)
	default:
		// fallback: try /bin/sh
		return exec.Command("sh", file)
	}
}

func withContext(ctx context.Context, cmd *exec.Cmd) *exec.Cmd {
	ec := exec.CommandContext(ctx, cmd.Path, cmd.Args[1:]...)
	ec.Env = append(os.Environ(), "GOTOOLCHAIN=auto") // helpful on fresh systems
	ec.Dir = cmd.Dir
	ec.Stdout = cmd.Stdout
	ec.Stderr = cmd.Stderr
	ec.Stdin = cmd.Stdin
	return ec
}

func tmpName(prefix, ext string) string {
	return filepath.Join(os.TempDir(), fmt.Sprintf("%s-*%s", prefix, ext))
}
