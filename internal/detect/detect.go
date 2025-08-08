package detect

import "strings"

// dumb but effective MVP: shebang → keywords → fallback
func Detect(code string) string {
	first := firstLine(code)
	if strings.HasPrefix(first, "#!") {
		switch {
		case strings.Contains(first, "python"):
			return "python"
		case strings.Contains(first, "node"), strings.Contains(first, "deno"):
			return "javascript"
		case strings.Contains(first, "bash"), strings.Contains(first, "sh"):
			return "bash"
		case strings.Contains(first, "ruby"):
			return "ruby"
		case strings.Contains(first, "go"):
			return "go"
		}
	}

	// keywords
	s := strings.ToLower(code)
	switch {
	case strings.Contains(s, "def ") && strings.Contains(s, "print("):
		return "python"
	case strings.Contains(s, "console.log"):
		return "javascript"
	case strings.Contains(s, "function ") && strings.Contains(s, "{"):
		return "javascript"
	case strings.Contains(s, "puts ") || strings.Contains(s, "def "):
		return "ruby"
	case strings.Contains(s, "fmt.Println(") || strings.Contains(s, "package main"):
		return "go"
	case strings.Contains(s, "echo ") || strings.Contains(s, "#!/bin/bash"):
		return "bash"
	default:
		return "plain"
	}
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}
