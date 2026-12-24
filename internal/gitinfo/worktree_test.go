package gitinfo

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestMainCheckout(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	// git writes resolved paths; TempDir may be a symlink (macOS).
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	at := func(p string) string { return filepath.Join(root, filepath.FromSlash(p)) }
	for _, d := range []string{"lib", "main", "plain", "hidden", "dotgit"} {
		if err := os.Mkdir(at(d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, d := range []string{"lib", "main"} {
		run(t, at(d), "init", "-q", "-b", "main")
		commit(t, at(d), "a")
	}
	run(t, at("main"), "-c", "protocol.file.allow=always", "submodule", "--quiet", "add", at("lib"), "sub")
	run(t, at("main"), "worktree", "add", "-q", at("wt"))
	run(t, at("main/sub"), "worktree", "add", "-q", at("subwt"))
	if err := os.Mkdir(at("wt/pkg"), 0o755); err != nil {
		t.Fatal(err)
	}
	for bare, wt := range map[string]string{"bare.git": "barewt", "hidden/.bare": "hidden/wt", "dotgit/.git": "dotgit/wt"} {
		run(t, root, "clone", "-q", "--bare", at("lib"), at(bare))
		run(t, at(bare), "worktree", "add", "-q", at(wt))
	}
	run(t, root, "init", "-q", "-b", "main", "--separate-git-dir", at("sepgit"), at("sep"))
	commit(t, at("sep"), "a")
	run(t, at("sep"), "worktree", "add", "-q", at("sepwt"))

	if got, err := MainCheckout(at("wt")); err != nil || got != at("main") {
		t.Errorf("wt = %q %v, want %q", got, err, at("main"))
	}
	for _, d := range []string{"main", "main/sub", "wt/pkg", "plain", "missing", "subwt", "barewt", "hidden/wt", "dotgit/wt", "sep", "sepwt"} {
		if got, err := MainCheckout(at(d)); err != nil || got != "" {
			t.Errorf("%s = %q %v, want none", d, got, err)
		}
	}

	// Relative links (git 2.48 worktree.useRelativePaths).
	// Remove first: on Windows .git is hidden, and Go 1.22 cannot overwrite it.
	if err := os.Remove(at("wt/.git")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(at("wt/.git"), []byte("gitdir: ../main/.git/worktrees/wt\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, err := MainCheckout(at("wt")); err != nil || got != at("main") {
		t.Errorf("relative wt = %q %v", got, err)
	}

	if err := os.Rename(at("main"), at("moved")); err != nil {
		t.Fatal(err)
	}
	if got, err := MainCheckout(at("wt")); err == nil || got != "" {
		t.Errorf("broken link = %q %v, want an error", got, err)
	}
}
