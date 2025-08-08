package app

import (
	"context"
	"time"

	"github.com/t0nylombardi/wispl/internal/domain"
	"github.com/t0nylombardi/wispl/internal/fsio"
	"github.com/t0nylombardi/wispl/internal/runner"
)

type EditorService struct {
	overrideLang string
}

func NewEditorService(override string) *EditorService {
	return &EditorService{overrideLang: override}
}

// DetectLanguage decides the language from override or domain rules.
func (s *EditorService) DetectLanguage(code string) string {
	if s.overrideLang != "" {
		return s.overrideLang
	}
	return domain.DetectLanguage(code)
}

// Save writes code to a file in the CWD.
func (s *EditorService) Save(code, lang string) (string, error) {
	return fsio.SaveInteractive(code, lang)
}

// Run executes code in a temp file and returns an OutputMsg.
func (s *EditorService) Run(code, lang string) func() OutputMsg {
	return func() OutputMsg {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()

		stdout, stderr, err := runner.Run(ctx, code, lang)
		if err != nil {
			if stderr != "" {
				stderr += "\n"
			}
			stderr += err.Error()
		}
		return OutputMsg{Stdout: stdout, Stderr: stderr}
	}
}
