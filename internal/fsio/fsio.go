package fsio

import (
	"fmt"
	"os"
	"path/filepath"
)

func WriteTemp(code, lang string) (path string, cleanup func(), err error) {
	ext := extFor(lang)
	f, err := os.CreateTemp("", "wispl-*"+ext)
	if err != nil {
		return "", func() {}, err
	}
	if _, err := f.WriteString(code); err != nil {
		f.Close()
		os.Remove(f.Name())
		return "", func() {}, err
	}
	f.Close()
	return f.Name(), func() { _ = os.Remove(f.Name()) }, nil
}

func SaveInteractive(code, lang string) (string, error) {
	// super basic: write to CWD with timestamped name
	name := fmt.Sprintf("script.%s", trimDot(extFor(lang)))
	if _, err := os.Stat(name); err == nil {
		// avoid overwrite for now
		for i := 2; ; i++ {
			cand := fmt.Sprintf("script_%d.%s", i, trimDot(extFor(lang)))
			if _, err := os.Stat(cand); os.IsNotExist(err) {
				name = cand
				break
			}
		}
	}
	return name, os.WriteFile(name, []byte(code), 0644)
}

func extFor(lang string) string {
	switch lang {
	case "python":
		return ".py"
	case "javascript":
		return ".js"
	case "bash":
		return ".sh"
	case "ruby":
		return ".rb"
	case "go":
		return ".go"
	default:
		return ".txt"
	}
}

func trimDot(ext string) string {
	return ext[1:] // assumes ext starts with '.'
}

func Cwd() string {
	d, _ := os.Getwd()
	return d
}

func Abs(p string) string {
	a, _ := filepath.Abs(p)
	return a
}
