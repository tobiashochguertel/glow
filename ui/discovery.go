package ui

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/muesli/gitcha"
	ignore "github.com/sabhiram/go-gitignore"
)

const glowIgnoreFileName = ".glowignore"

type resultFilter func(gitcha.SearchResult) bool

func findMarkdownFiles(cwd string, cfg Config) (chan gitcha.SearchResult, error) {
	patterns := []string(nil)
	if !cfg.ShowAllFiles {
		patterns = builtInIgnorePatterns(cfg)
	}

	var (
		ch  chan gitcha.SearchResult
		err error
	)
	switch {
	case cfg.ShowAllFiles:
		ch, err = gitcha.FindAllFilesExcept(cwd, markdownExtensions, nil)
	case cfg.UseGitIgnoreFiles:
		ch, err = gitcha.FindFilesExcept(cwd, markdownExtensions, patterns)
	default:
		ch, err = gitcha.FindAllFilesExcept(cwd, markdownExtensions, patterns)
	}
	if err != nil {
		return nil, err
	}

	filter, err := newIgnoreFilter(cwd, cfg)
	if err != nil {
		return nil, err
	}
	if filter == nil {
		return ch, nil
	}

	return filterResults(ch, filter), nil
}

func newIgnoreFilter(cwd string, cfg Config) (resultFilter, error) {
	patterns := append([]string(nil), cfg.IgnorePatterns...)
	applyGlowIgnore := !cfg.ShowAllFiles

	if !applyGlowIgnore && len(patterns) == 0 {
		return nil, nil
	}

	root, err := filepath.Abs(cwd)
	if err != nil {
		return nil, fmt.Errorf("unable to resolve ignore root: %w", err)
	}
	if resolved, resolveErr := filepath.EvalSymlinks(root); resolveErr == nil {
		root = resolved
	}

	glowIgnorePath := filepath.Join(root, glowIgnoreFileName)

	var parser ignore.IgnoreParser
	switch {
	case applyGlowIgnore:
		parser, err = compileIgnoreParser(glowIgnorePath, patterns)
	case len(patterns) > 0:
		parser, err = ignore.CompileIgnoreLines(patterns...)
	}
	if err != nil {
		return nil, err
	}
	if parser == nil {
		return nil, nil
	}

	return func(res gitcha.SearchResult) bool {
		rel, err := filepath.Rel(root, res.Path)
		if err != nil {
			return false
		}
		return parser.MatchesPath(rel)
	}, nil
}

func compileIgnoreParser(path string, additionalPatterns []string) (ignore.IgnoreParser, error) {
	_, err := os.Stat(path)
	switch {
	case err == nil:
		parser, parseErr := ignore.CompileIgnoreFileAndLines(path, additionalPatterns...)
		if parseErr != nil {
			return nil, fmt.Errorf("unable to parse %s: %w", filepath.Base(path), parseErr)
		}
		return parser, nil
	case errors.Is(err, os.ErrNotExist):
		if len(additionalPatterns) == 0 {
			return nil, nil
		}
		parser, parseErr := ignore.CompileIgnoreLines(additionalPatterns...)
		if parseErr != nil {
			return nil, fmt.Errorf("unable to parse ignore patterns: %w", parseErr)
		}
		return parser, nil
	default:
		return nil, fmt.Errorf("unable to inspect %s: %w", filepath.Base(path), err)
	}
}

func filterResults(ch chan gitcha.SearchResult, filter resultFilter) chan gitcha.SearchResult {
	filtered := make(chan gitcha.SearchResult)
	go func() {
		defer close(filtered)
		for res := range ch {
			if filter(res) {
				continue
			}
			filtered <- res
		}
	}()
	return filtered
}
