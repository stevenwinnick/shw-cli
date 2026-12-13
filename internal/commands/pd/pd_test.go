package pd

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestPrimaryPrintsRepoRootFromSubdirectory(t *testing.T) {
	repoDir := initRepo(t)
	subDir := filepath.Join(repoDir, "nested", "dir")
	if err := os.MkdirAll(subDir, 0o755); err != nil {
		t.Fatalf("failed to create subdirectory: %v", err)
	}

	assertPrimary(t, subDir, repoDir)
}

func TestPrimaryPrintsPrimaryWorktreeFromLinkedWorktree(t *testing.T) {
	repoDir := initRepo(t)
	linkedDir := filepath.Join(t.TempDir(), "linked")
	runGit(t, repoDir, "worktree", "add", "-b", "feature", linkedDir)

	assertPrimary(t, linkedDir, repoDir)
}

func TestPrimaryFailsForBareRepoWithLinkedWorktree(t *testing.T) {
	sourceRepo := initRepo(t)
	bareDir := filepath.Join(t.TempDir(), "repo.git")
	runGit(t, "", "clone", "--bare", sourceRepo, bareDir)

	linkedDir := filepath.Join(t.TempDir(), "linked")
	runGit(t, bareDir, "worktree", "add", "-b", "feature", linkedDir)

	stdout := &bytes.Buffer{}
	err := Primary(linkedDir, stdout)
	if err == nil {
		t.Fatal("expected an error for a bare repository")
	}
	if !strings.Contains(err.Error(), "bare") {
		t.Fatalf("expected error to mention bare repository, got %v", err)
	}
	if stdout.Len() != 0 {
		t.Fatalf("expected no path to be printed, got %q", stdout.String())
	}
}

func TestPrimaryFailsOutsideRepo(t *testing.T) {
	stdout := &bytes.Buffer{}

	if err := Primary(t.TempDir(), stdout); err == nil {
		t.Fatal("expected an error outside a git repo")
	}
	if stdout.Len() != 0 {
		t.Fatalf("expected no path to be printed, got %q", stdout.String())
	}
}

func TestCommandShape(t *testing.T) {
	cmd := Command()

	if cmd.Name != "pd" {
		t.Fatalf("unexpected name: %q", cmd.Name)
	}
	if len(cmd.Children) != 1 || cmd.Children[0].Name != "primary" {
		t.Fatalf("expected a single primary subcommand, got %v", cmd.Children)
	}
	if cmd.Children[0].Run == nil {
		t.Fatal("expected primary Run handler")
	}
}

func assertPrimary(t *testing.T, dir string, wantDir string) {
	t.Helper()

	stdout := &bytes.Buffer{}
	if err := Primary(dir, stdout); err != nil {
		t.Fatalf("Primary returned error: %v", err)
	}

	got := resolveSymlinks(t, strings.TrimSpace(stdout.String()))
	want := resolveSymlinks(t, wantDir)
	if got != want {
		t.Fatalf("primary worktree got %q, want %q", got, want)
	}
}

func initRepo(t *testing.T) string {
	t.Helper()

	repoDir := filepath.Join(t.TempDir(), "repo")
	runGit(t, "", "init", "--initial-branch", "trunk", repoDir)
	runGit(t, repoDir, "config", "user.name", "Test User")
	runGit(t, repoDir, "config", "user.email", "test@example.com")
	runGit(t, repoDir, "commit", "--allow-empty", "-m", "initial")
	return repoDir
}

func resolveSymlinks(t *testing.T, path string) string {
	t.Helper()

	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatalf("failed to resolve %q: %v", path, err)
	}
	return resolved
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()

	cmd := exec.Command("git", args...)
	if dir != "" {
		cmd.Dir = dir
	}
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, string(output))
	}
}
