package site

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestGitDates(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	repository := t.TempDir()
	content := filepath.Join(repository, "docs", "content")
	write := func(name, body string) {
		t.Helper()
		path := filepath.Join(content, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git := func(date string, args ...string) {
		t.Helper()
		command := exec.Command("git", append([]string{"-C", repository, "-c", "user.name=T", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)...)
		command.Env = append(os.Environ(), "GIT_AUTHOR_DATE="+date, "GIT_COMMITTER_DATE="+date)
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, output)
		}
	}
	first, second := "2024-01-02T03:04:05+10:00", "2025-06-07T08:09:10Z"
	of := func(dates pageDates, name string) string {
		if got := dates.of(filepath.Join(content, name)); !got.IsZero() {
			return got.Format(time.RFC3339)
		}
		return ""
	}
	write("old.md", "old")
	write("fr/old.md", "vieux")
	write("café page.md", "accent")
	write("edited.md", "before")
	if of(gitDates(content), "old.md") != "" {
		t.Fatal("a directory outside a repository has no dates")
	}
	git(first, "init", "-q")
	git(first, "add", ".")
	git(first, "commit", "-qm", "first")
	write("new.md", "new")
	write("fr/old.md", "ancien")
	git(second, "add", ".")
	git(second, "commit", "-qm", "second")
	git(second, "commit", "-qm", "empty", "--allow-empty")
	// A conflict resolved by hand changes the file in the merge itself.
	write("merged.md", "base")
	git(second, "add", ".")
	git(second, "commit", "-qm", "base")
	git(second, "switch", "-qc", "side")
	write("merged.md", "side")
	git(second, "commit", "-qam", "side")
	git(second, "switch", "-q", "-")
	write("merged.md", "main")
	git(second, "commit", "-qam", "main")
	conflicting := exec.Command("git", "-C", repository, "-c", "user.name=T", "-c", "user.email=t@example.com", "merge", "-q", "side")
	if err := conflicting.Run(); err == nil {
		t.Fatal("expected a merge conflict")
	}
	write("merged.md", "both")
	git("2026-02-03T04:05:06Z", "commit", "-qam", "resolve")
	write("edited.md", "after")
	write("untracked.md", "draft")

	dates := gitDates(content)
	for name, want := range map[string]string{
		"old.md":       "2024-01-01T17:04:05Z",
		"café page.md": "2024-01-01T17:04:05Z",
		"fr/old.md":    "2025-06-07T08:09:10Z",
		"new.md":       "2025-06-07T08:09:10Z",
		"edited.md":    "",
		"untracked.md": "",
		"merged.md":    "2026-02-03T04:05:06Z",
	} {
		if got := of(dates, name); got != want {
			t.Errorf("%s: got %q, want %q", name, got, want)
		}
	}

	clone := filepath.Join(t.TempDir(), "clone")
	if output, err := exec.Command("git", "clone", "-q", "--depth", "1", "file://"+filepath.ToSlash(repository), clone).CombinedOutput(); err != nil {
		t.Fatalf("clone: %v: %s", err, output)
	}
	shallow := filepath.Join(clone, "docs", "content")
	if got := gitDates(shallow).of(filepath.Join(shallow, "old.md")); !got.IsZero() {
		t.Errorf("a shallow clone must not date pages, got %v", got)
	}
}
