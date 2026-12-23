package integrations

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEmbeddedFilesExistAndAreMarked(t *testing.T) {
	for _, in := range Registry {
		for _, f := range in.Files {
			data, err := files.ReadFile(f.Src)
			if err != nil {
				t.Fatalf("%s: %v", f.Src, err)
			}
			if !strings.Contains(string(data), Marker) {
				t.Errorf("%s lacks the marker", f.Src)
			}
			if strings.Contains(string(data), "CLAUDE_SKILL_DIR") {
				t.Errorf("%s references skill-dir scripts", f.Src)
			}
		}
	}
	// Every embedded file is registered.
	fs.WalkDir(files, ".", func(p string, d fs.DirEntry, err error) error {
		if d.IsDir() {
			return nil
		}
		found := false
		for _, in := range Registry {
			found = found || in.Block.Src == p
			for _, f := range in.Files {
				found = found || f.Src == p
			}
		}
		if !found {
			t.Errorf("embedded %s is not in Registry", p)
		}
		return nil
	})
}

func TestInstallUninstall(t *testing.T) {
	home := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	t.Setenv("XDG_CONFIG_HOME", "")
	in, _ := Get("claude")
	base := filepath.Join(home, ".claude")
	os.MkdirAll(filepath.Join(base, "skills", "pickup"), 0o755)
	os.WriteFile(filepath.Join(base, "CLAUDE.md"), []byte("# Mine\r\nkeep me\r\n"), 0o644)
	foreign := filepath.Join(base, "skills", "pickup", "SKILL.md")
	os.WriteFile(foreign, []byte("someone else's skill"), 0o644)

	written, _, err := in.Install(home, false)
	if err == nil || !strings.Contains(err.Error(), "--force") {
		t.Errorf("foreign file overwritten: %v", err)
	}
	if len(written) != 2 {
		t.Errorf("written = %v", written)
	}
	if data, _ := os.ReadFile(foreign); string(data) != "someone else's skill" {
		t.Error("foreign file changed")
	}
	if !in.Installed(home) {
		t.Error("not installed")
	}
	// Reinstall replaces the block instead of appending a second one.
	in.Install(home, true)
	md, _ := os.ReadFile(filepath.Join(base, "CLAUDE.md"))
	if strings.Count(string(md), blockBegin) != 1 || !strings.HasPrefix(string(md), "# Mine\nkeep me\n\n") {
		t.Errorf("CLAUDE.md = %q", md)
	}
	removed, err := in.Uninstall(home)
	if err != nil || len(removed) != 3 {
		t.Errorf("removed = %v %v", removed, err)
	}
	md, _ = os.ReadFile(filepath.Join(base, "CLAUDE.md"))
	if string(md) != "# Mine\nkeep me\n" {
		t.Errorf("CLAUDE.md after uninstall = %q", md)
	}
	if _, err := os.Stat(filepath.Join(base, "skills", "handoff")); err == nil {
		t.Error("empty skill dir left behind")
	}
	if in.Installed(home) {
		t.Error("still installed")
	}
}

func TestOpencodeXDG(t *testing.T) {
	x := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", x)
	in, _ := Get("opencode")
	if _, _, err := in.Install("/nonexistent-home", false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(x, "opencode", "commands", "pickup.md")); err != nil {
		t.Error(err)
	}
	if _, err := Get("vim"); err == nil {
		t.Error("unknown integration accepted")
	}
}

func TestPiAgentDir(t *testing.T) {
	x := t.TempDir()
	t.Setenv("PI_CODING_AGENT_DIR", x)
	in, _ := Get("pi")
	written, _, err := in.Install("/nonexistent-home", false)
	if err != nil || len(written) != 3 {
		t.Fatalf("written = %v, %v", written, err)
	}
	if _, err := os.Stat(filepath.Join(x, "prompts", "handoff.md")); err != nil {
		t.Error(err)
	}
	md, _ := os.ReadFile(filepath.Join(x, "AGENTS.md"))
	if !strings.Contains(string(md), "/handoff") {
		t.Errorf("AGENTS.md = %q", md)
	}
	removed, err := in.Uninstall("/nonexistent-home")
	if err != nil || len(removed) != 3 {
		t.Errorf("removed = %v, %v", removed, err)
	}
}

// The /tips skill of baton up to 0.2.7 goes away on install and uninstall.
func TestObsoleteRemoved(t *testing.T) {
	home := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	in, _ := Get("claude")
	skill := filepath.Join(home, ".claude", "skills", "tips", "SKILL.md")
	put := func(text string) {
		os.MkdirAll(filepath.Dir(skill), 0o755)
		if err := os.WriteFile(skill, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	put("<!-- " + Marker + " -->\n")
	_, removed, err := in.Install(home, false)
	if err != nil || len(removed) != 1 || removed[0] != skill {
		t.Errorf("removed = %v, %v", removed, err)
	}
	if _, err := os.Stat(filepath.Dir(skill)); err == nil {
		t.Error("tips skill left behind")
	}
	put("<!-- " + Marker + " -->\n")
	in.Uninstall(home)
	if _, err := os.Stat(skill); err == nil {
		t.Error("tips skill left after uninstall")
	}
	// A foreign skill of that name is kept.
	put("mine")
	in.Install(home, true)
	in.Uninstall(home)
	if data, _ := os.ReadFile(skill); string(data) != "mine" {
		t.Error("foreign tips skill removed")
	}
}
