//go:build darwin
// +build darwin

package ui

import "path/filepath"

func builtInIgnorePatterns(cfg Config) []string {
	return []string{
		filepath.Join(cfg.HomeDir, "Library"),
		cfg.Gopath,
		"node_modules",
		".*",
	}
}
