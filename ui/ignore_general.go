//go:build !darwin
// +build !darwin

package ui

func builtInIgnorePatterns(cfg Config) []string {
	return []string{
		cfg.Gopath,
		"node_modules",
		".*",
	}
}
