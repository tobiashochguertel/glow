package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"
)

func TestGlowFlags(t *testing.T) {
	tt := []struct {
		args  []string
		check func() bool
	}{
		{
			args: []string{"-p"},
			check: func() bool {
				return pager
			},
		},
		{
			args: []string{"-s", "light"},
			check: func() bool {
				return style == "light"
			},
		},
		{
			args: []string{"-w", "40"},
			check: func() bool {
				return width == 40
			},
		},
	}

	for _, v := range tt {
		err := rootCmd.ParseFlags(v.args)
		if err != nil {
			t.Fatal(err)
		}
		if !v.check() {
			t.Errorf("Parsing flag failed: %s", v.args)
		}
	}
}

func TestLoadConfigFile(t *testing.T) {
	v := viper.New()
	v.SetConfigType("yaml")
	setConfigDefaults(v)

	path := filepath.Join(t.TempDir(), "glow.yml")
	if err := os.WriteFile(path, []byte("all: false\nuseGitIgnoreFiles: true\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := loadConfigFile(v, path); err != nil {
		t.Fatal(err)
	}

	if v.ConfigFileUsed() != path {
		t.Fatalf("unexpected config file: got %q want %q", v.ConfigFileUsed(), path)
	}
	if got := v.GetBool("all"); got {
		t.Fatalf("unexpected all value: got %v want false", got)
	}
	if got := v.GetBool("useGitIgnoreFiles"); !got {
		t.Fatalf("unexpected useGitIgnoreFiles value: got %v want true", got)
	}
}

func TestSetConfigDefaults(t *testing.T) {
	v := viper.New()
	setConfigDefaults(v)

	if got := v.GetBool("all"); got {
		t.Fatalf("unexpected all default: got %v want false", got)
	}
	if got := v.GetBool("useGitIgnoreFiles"); !got {
		t.Fatalf("unexpected useGitIgnoreFiles default: got %v want true", got)
	}
}

func TestLoadConfigFileSupportsSnakeCaseUseGitIgnoreFiles(t *testing.T) {
	v := viper.New()
	v.SetConfigType("yaml")
	setConfigDefaults(v)

	path := filepath.Join(t.TempDir(), "glow.yml")
	if err := os.WriteFile(path, []byte("use_gitignore_files: false\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := loadConfigFile(v, path); err != nil {
		t.Fatal(err)
	}

	useGitIgnoreFiles := true
	if v.IsSet("useGitIgnoreFiles") {
		useGitIgnoreFiles = v.GetBool("useGitIgnoreFiles")
	}
	if v.IsSet("use_gitignore_files") {
		useGitIgnoreFiles = v.GetBool("use_gitignore_files")
	}

	if useGitIgnoreFiles {
		t.Fatalf("unexpected useGitIgnoreFiles value: got %v want false", useGitIgnoreFiles)
	}
}
