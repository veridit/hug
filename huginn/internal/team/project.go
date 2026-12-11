package team

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// A project's own team files (a4zj2d: team features work in any project): a
// folder .hug/team in the repository holds common.md (every member), ROLE.md
// (a role's text, optionally with front matter model: and thinking:) and
// members.json (NAME -> role, model, thinking, harness, note). Per file the
// repository's beats DATA/team, which beats hug's built-in text.

// ProjectDir is the first .hug/team folder found walking up from dir, "" when
// there is none.
func ProjectDir(dir string) string {
	d, err := filepath.Abs(dir)
	if err != nil {
		return ""
	}
	for {
		p := filepath.Join(d, ".hug", "team")
		if fi, err := os.Stat(p); err == nil && fi.IsDir() {
			return p
		}
		up := filepath.Dir(d)
		if up == d {
			return ""
		}
		d = up
	}
}

// Member is one entry of members.json.
type Member struct {
	Role     string `json:"role"`
	Model    string `json:"model,omitempty"`
	Thinking string `json:"thinking,omitempty"`
	Harness  string `json:"harness,omitempty"` // "" or "pig": hug team starts it; anything else runs outside pig
	Note     string `json:"note,omitempty"`
}

// members reads the project's members.json: nil when the project has none.
func (c Config) members() (map[string]Member, error) {
	dir := ProjectDir(c.Cwd)
	if dir == "" {
		return nil, nil
	}
	p := filepath.Join(dir, "members.json")
	b, err := os.ReadFile(p)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, refuse("cannot read "+p+": "+err.Error(), "chmod u+r "+p)
	}
	var m map[string]Member
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, refuse(p+" is not valid: "+err.Error(), "fix the JSON in "+p+`: {"NAME": {"role": "ROLE"}}`)
	}
	return m, nil
}

// frontMatter splits a role text into its front matter values (model,
// thinking) and the text without them. A text that does not start with a ---
// line is returned as it is.
func frontMatter(s string) (model, thinking, text string) {
	rest, ok := strings.CutPrefix(strings.ReplaceAll(s, "\r\n", "\n"), "---\n")
	if !ok {
		return "", "", s
	}
	head, body, ok := strings.Cut(rest, "\n---\n")
	if !ok {
		if h, ok2 := strings.CutSuffix(rest, "\n---"); ok2 {
			head, body, ok = h, "", true
		}
	}
	if !ok {
		return "", "", s
	}
	for _, line := range strings.Split(head, "\n") {
		k, v, found := strings.Cut(line, ":")
		if !found {
			continue
		}
		v = strings.Trim(strings.TrimSpace(v), `"'`)
		switch strings.TrimSpace(k) {
		case "model":
			model = v
		case "thinking":
			thinking = v
		}
	}
	return model, thinking, strings.TrimLeft(body, "\n")
}

// hasRole: hug has a built-in text for it, or the project or DATA has ROLE.md.
func (c Config) hasRole(role string) bool {
	if role == "" || strings.ContainsAny(role, `/\`) || strings.HasPrefix(role, ".") {
		return false
	}
	if defaultText(role) != "" {
		return true
	}
	for _, d := range c.teamDirs() {
		if _, err := os.Stat(filepath.Join(d, role+".md")); err == nil {
			return true
		}
	}
	return false
}

// teamDirs are the folders a text is looked up in, first wins.
func (c Config) teamDirs() []string {
	var ds []string
	if p := ProjectDir(c.Cwd); p != "" {
		ds = append(ds, p)
	}
	return append(ds, filepath.Join(c.DataDir, "team"))
}

// projectCommon reports whether the project itself has a common.md.
func (c Config) projectCommon() bool {
	p := ProjectDir(c.Cwd)
	if p == "" {
		return false
	}
	_, err := os.Stat(filepath.Join(p, "common.md"))
	return err == nil
}

// resolve turns the argument of hug team fork|run into a role. A role is
// itself; a name in the project's members.json is that member: its role, and
// its model and thinking unless a flag gave them. The returned Config carries
// the name, model and thinking the member starts with; the role's front
// matter fills what is still empty.
func (c Config) resolve(arg string) (Config, string, error) {
	role := arg
	if !c.hasRole(arg) {
		ms, err := c.members()
		if err != nil {
			return c, "", err
		}
		m, ok := ms[arg]
		if !ok {
			if len(ms) > 0 {
				names := make([]string, 0, len(ms))
				for n := range ms {
					names = append(names, n)
				}
				sort.Strings(names)
				return c, "", refuse("unknown role or member "+arg, "members in .hug/team/members.json: "+strings.Join(names, ", "))
			}
			return c, "", refuse("unknown role "+arg, "hug team fork "+strings.Join(Roles, "|")+" --name NAME")
		}
		if m.Harness != "" && m.Harness != "pig" {
			return c, "", refuse(arg+" runs in "+m.Harness+", not pig", "start it in its own harness ("+m.Harness+"); hug team starts pig sessions only")
		}
		if !c.hasRole(m.Role) {
			return c, "", refuse("member "+arg+" has role "+m.Role+", which has no text", "add "+m.Role+".md to .hug/team")
		}
		role, c.Name = m.Role, arg
		if c.Model == "" {
			c.Model = m.Model
		}
		if c.Thinking == "" {
			c.Thinking = m.Thinking
		}
	}
	_, rt, _, err := c.rawTexts(role)
	if err != nil {
		return c, "", err
	}
	fm, ft, _ := frontMatter(rt)
	if c.Model == "" {
		c.Model = fm
	}
	if c.Thinking == "" {
		c.Thinking = ft
	}
	return c, role, nil
}

// projectName names the project that holds the team folder dir: the folder's
// own name, or, for a linked worktree (its .git is a file naming the
// repository's .git/worktrees/X), the repository's folder name, so every
// worktree of a project is one project.
func projectName(dir string) string {
	if dir == "" {
		return ""
	}
	root := filepath.Dir(filepath.Dir(dir))
	if b, err := os.ReadFile(filepath.Join(root, ".git")); err == nil {
		if gd, ok := strings.CutPrefix(strings.TrimSpace(string(b)), "gitdir:"); ok {
			gd = filepath.ToSlash(strings.TrimSpace(gd))
			if i := strings.Index(gd, "/.git/worktrees/"); i > 0 {
				return filepath.Base(filepath.FromSlash(gd[:i]))
			}
		}
	}
	return filepath.Base(root)
}
