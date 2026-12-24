package gitinfo

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// MainCheckout returns the main checkout of the repository when dir is the
// root of a linked worktree. It is empty for anything else: a main checkout, a
// submodule, a subdirectory, a directory without git, and a worktree whose
// repository has no main checkout next to its .git (bare, submodule,
// --separate-git-dir). An error means that dir is a linked worktree whose
// repository is not where it was.
//
// It reads git's files instead of running git, so that a missing, slow or
// refusing git (safe.directory) does not change the answer.
func MainCheckout(dir string) (string, error) {
	link, err := os.ReadFile(filepath.Join(dir, ".git"))
	if err != nil {
		return "", nil // no .git, or a directory: not a linked worktree
	}
	gitDir, ok := strings.CutPrefix(strings.TrimRight(string(link), "\r\n"), "gitdir: ")
	if !ok {
		return "", nil
	}
	gitDir = resolve(dir, gitDir)
	// Only the git directory of a linked worktree has a commondir file.
	data, err := os.ReadFile(filepath.Join(gitDir, "commondir"))
	if err != nil {
		if filepath.Base(filepath.Dir(gitDir)) == "worktrees" {
			return "", fmt.Errorf("the repository of this git worktree is not at %s (see git worktree repair)", gitDir)
		}
		return "", nil
	}
	common := resolve(gitDir, strings.TrimRight(string(data), "\r\n"))
	if filepath.Base(common) != ".git" || isBare(common) {
		return "", nil
	}
	return filepath.Dir(common), nil
}

func resolve(base, p string) string {
	p = filepath.FromSlash(p)
	if !filepath.IsAbs(p) {
		p = filepath.Join(base, p)
	}
	return filepath.Clean(p)
}

// isBare reads core.bare; config.worktree holds it with extensions.worktreeConfig.
func isBare(gitDir string) bool {
	bare := false
	for _, name := range []string{"config", "config.worktree"} {
		data, _ := os.ReadFile(filepath.Join(gitDir, name))
		section := ""
		for _, l := range strings.Split(string(data), "\n") {
			l = strings.ToLower(strings.TrimSpace(l))
			if strings.HasPrefix(l, "[") {
				section = l
				continue
			}
			if k, v, ok := strings.Cut(l, "="); ok && section == "[core]" && strings.TrimSpace(k) == "bare" {
				bare = strings.TrimSpace(v) == "true"
			}
		}
	}
	return bare
}
