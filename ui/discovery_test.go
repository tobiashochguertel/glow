package ui

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestFindMarkdownFilesUsesGitIgnoreByDefault(t *testing.T) {
	root := t.TempDir()
	mustMkdir(t, filepath.Join(root, ".git"))
	mustWriteFile(t, filepath.Join(root, ".gitignore"), "ignored.md\n")
	mustWriteFile(t, filepath.Join(root, "visible.md"), "# visible\n")
	mustWriteFile(t, filepath.Join(root, "ignored.md"), "# ignored\n")

	got := collectMarkdowns(t, root, Config{UseGitIgnoreFiles: true})

	want := []string{"visible.md"}
	if !slices.Equal(got, want) {
		t.Fatalf("unexpected files: got %v want %v", got, want)
	}
}

func TestFindMarkdownFilesCanDisableGitIgnore(t *testing.T) {
	root := t.TempDir()
	mustMkdir(t, filepath.Join(root, ".git"))
	mustWriteFile(t, filepath.Join(root, ".gitignore"), "ignored.md\n")
	mustWriteFile(t, filepath.Join(root, "visible.md"), "# visible\n")
	mustWriteFile(t, filepath.Join(root, "ignored.md"), "# ignored\n")

	got := collectMarkdowns(t, root, Config{UseGitIgnoreFiles: false})

	want := []string{"ignored.md", "visible.md"}
	if !slices.Equal(got, want) {
		t.Fatalf("unexpected files: got %v want %v", got, want)
	}
}

func TestFindMarkdownFilesUsesGlowIgnore(t *testing.T) {
	root := t.TempDir()
	mustWriteFile(t, filepath.Join(root, ".glowignore"), "docs/**\n!docs/keep.md\n")
	mustWriteFile(t, filepath.Join(root, "docs", "drop.md"), "# drop\n")
	mustWriteFile(t, filepath.Join(root, "docs", "keep.md"), "# keep\n")
	mustWriteFile(t, filepath.Join(root, "visible.md"), "# visible\n")

	got := collectMarkdowns(t, root, Config{UseGitIgnoreFiles: true})

	want := []string{"docs/keep.md", "visible.md"}
	if !slices.Equal(got, want) {
		t.Fatalf("unexpected files: got %v want %v", got, want)
	}
}

func TestFindMarkdownFilesUsesAdditionalIgnorePatterns(t *testing.T) {
	root := t.TempDir()
	mustWriteFile(t, filepath.Join(root, "cli-only.md"), "# cli\n")
	mustWriteFile(t, filepath.Join(root, "visible.md"), "# visible\n")

	got := collectMarkdowns(t, root, Config{
		UseGitIgnoreFiles: true,
		IgnorePatterns:    []string{"cli-only.md"},
	})

	want := []string{"visible.md"}
	if !slices.Equal(got, want) {
		t.Fatalf("unexpected files: got %v want %v", got, want)
	}
}

func TestFindMarkdownFilesCombinesAdditionalIgnorePatterns(t *testing.T) {
	root := t.TempDir()
	mustWriteFile(t, filepath.Join(root, "drop-one.md"), "# one\n")
	mustWriteFile(t, filepath.Join(root, "nested", "drop-two.md"), "# two\n")
	mustWriteFile(t, filepath.Join(root, "keep.md"), "# keep\n")

	got := collectMarkdowns(t, root, Config{
		UseGitIgnoreFiles: true,
		IgnorePatterns:    []string{"drop-one.md", "nested/**"},
	})

	want := []string{"keep.md"}
	if !slices.Equal(got, want) {
		t.Fatalf("unexpected files: got %v want %v", got, want)
	}
}

func TestShowAllFilesBypassesGlowIgnoreButKeepsAdditionalIgnores(t *testing.T) {
	root := t.TempDir()
	mustWriteFile(t, filepath.Join(root, ".glowignore"), "ignored-by-file.md\n")
	mustWriteFile(t, filepath.Join(root, "ignored-by-file.md"), "# from file\n")
	mustWriteFile(t, filepath.Join(root, "ignored-by-cli.md"), "# from cli\n")
	mustWriteFile(t, filepath.Join(root, "visible.md"), "# visible\n")

	got := collectMarkdowns(t, root, Config{
		ShowAllFiles:      true,
		UseGitIgnoreFiles: true,
		IgnorePatterns:    []string{"ignored-by-cli.md"},
	})

	want := []string{"ignored-by-file.md", "visible.md"}
	if !slices.Equal(got, want) {
		t.Fatalf("unexpected files: got %v want %v", got, want)
	}
}

func TestShowAllFilesBypassesGitIgnore(t *testing.T) {
	root := t.TempDir()
	mustMkdir(t, filepath.Join(root, ".git"))
	mustWriteFile(t, filepath.Join(root, ".gitignore"), "ignored-by-git.md\n")
	mustWriteFile(t, filepath.Join(root, "ignored-by-git.md"), "# git\n")
	mustWriteFile(t, filepath.Join(root, "visible.md"), "# visible\n")

	got := collectMarkdowns(t, root, Config{
		ShowAllFiles:      true,
		UseGitIgnoreFiles: true,
	})

	want := []string{"ignored-by-git.md", "visible.md"}
	if !slices.Equal(got, want) {
		t.Fatalf("unexpected files: got %v want %v", got, want)
	}
}

func TestFindMarkdownFilesKeepsGlowIgnoreWhenGitIgnoreDisabled(t *testing.T) {
	root := t.TempDir()
	mustMkdir(t, filepath.Join(root, ".git"))
	mustWriteFile(t, filepath.Join(root, ".gitignore"), "ignored-by-git.md\n")
	mustWriteFile(t, filepath.Join(root, ".glowignore"), "ignored-by-glow.md\n")
	mustWriteFile(t, filepath.Join(root, "ignored-by-git.md"), "# git\n")
	mustWriteFile(t, filepath.Join(root, "ignored-by-glow.md"), "# glow\n")
	mustWriteFile(t, filepath.Join(root, "visible.md"), "# visible\n")

	got := collectMarkdowns(t, root, Config{UseGitIgnoreFiles: false})

	want := []string{"ignored-by-git.md", "visible.md"}
	if !slices.Equal(got, want) {
		t.Fatalf("unexpected files: got %v want %v", got, want)
	}
}

func collectMarkdowns(t *testing.T, root string, cfg Config) []string {
	t.Helper()

	resolvedRoot := root
	if resolved, err := filepath.EvalSymlinks(root); err == nil {
		resolvedRoot = resolved
	}

	ch, err := findMarkdownFiles(root, cfg)
	if err != nil {
		t.Fatalf("findMarkdownFiles returned error: %v", err)
	}

	var files []string
	for res := range ch {
		rel, err := filepath.Rel(resolvedRoot, res.Path)
		if err != nil {
			t.Fatalf("filepath.Rel returned error: %v", err)
		}
		files = append(files, rel)
	}
	slices.Sort(files)
	return files
}

func mustWriteFile(t *testing.T, path string, contents string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("os.MkdirAll(%q): %v", path, err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatalf("os.WriteFile(%q): %v", path, err)
	}
}

func mustMkdir(t *testing.T, path string) {
	t.Helper()

	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatalf("os.MkdirAll(%q): %v", path, err)
	}
}
