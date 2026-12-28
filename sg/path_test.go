package sg

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestFromGitRoot(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not found")
	}
	// Do not inherit the git environment of whatever runs the tests.
	for _, key := range []string{"GIT_DIR", "GIT_WORK_TREE"} {
		t.Setenv(key, "")
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if out, err := exec.CommandContext(t.Context(), "git", "init", "--quiet", root).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	subdir := filepath.Join(root, ".sage")
	if err := os.Mkdir(subdir, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(subdir)
	for _, tt := range []struct {
		name string
		env  map[string]string
	}{
		{
			name: "no git environment",
		},
		{
			// Git does this when it runs a command from a linked worktree, for example with git rebase --exec.
			name: "GIT_DIR without GIT_WORK_TREE",
			env:  map[string]string{"GIT_DIR": filepath.Join(root, ".git")},
		},
		{
			name: "GIT_DIR with GIT_WORK_TREE",
			env: map[string]string{
				"GIT_DIR":       filepath.Join(root, ".git"),
				"GIT_WORK_TREE": root,
			},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			for key, value := range tt.env {
				t.Setenv(key, value)
			}
			if actual := FromGitRoot(); actual != root {
				t.Errorf("expected %q but got %q", root, actual)
			}
		})
	}
}
