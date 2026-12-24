package dashboard

import (
	"encoding/json"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/v-kravchenko/baton/internal/agent"
	"github.com/v-kravchenko/baton/internal/config"
	"github.com/v-kravchenko/baton/internal/docs"
	"github.com/v-kravchenko/baton/internal/gitinfo"
	"github.com/v-kravchenko/baton/internal/store"
)

type taskJSON struct {
	Task     string    `json:"task"`
	Title    string    `json:"title"`
	Created  time.Time `json:"created"`
	Branch   string    `json:"branch,omitempty"`
	Commit   string    `json:"commit,omitempty"`
	From     string    `json:"from,omitempty"`
	Archived bool      `json:"archived"`
	By       string    `json:"by,omitempty"`
}

func taskOf(h *store.Handoff) taskJSON {
	return taskJSON{Task: h.Task, Title: h.Title, Created: h.Created, Branch: h.Branch, Commit: h.Commit, From: h.From, Archived: h.Archived,
		By: h.FM.Get("by")}
}

func (s *Server) paths() config.Paths {
	p, _ := config.LoadPaths(s.Dirs)
	return p
}

func (s *Server) projectParam(r *http.Request) (string, error) {
	p, err := store.TaskName(r.PathValue("p"))
	if err != nil || p == store.Global || !s.Store.Exists(p) {
		return "", errStatus(http.StatusNotFound, "no such project")
	}
	return p, nil
}

func (s *Server) taskParam(r *http.Request) (string, string, error) {
	p, err := s.projectParam(r)
	if err != nil {
		return "", "", err
	}
	t, err := store.TaskName(r.PathValue("t"))
	if err != nil {
		return "", "", errStatus(http.StatusNotFound, "no such task")
	}
	return p, t, nil
}

func (s *Server) apiProjects(w http.ResponseWriter, r *http.Request) (any, error) {
	paths := s.paths()
	type proj struct {
		Key       string     `json:"key"`
		Dir       string     `json:"dir,omitempty"`
		Repo      string     `json:"repo,omitempty"`
		Tasks     []taskJSON `json:"tasks"`
		Archived  int        `json:"archived"`
		Conflicts int        `json:"conflicts"`
		Updated   time.Time  `json:"updated"`
	}
	out := []proj{}
	for _, p := range s.Store.Projects() {
		active, _ := s.Store.Tasks(p)
		archived, _ := s.Store.Archived(p)
		pj := proj{Key: p, Dir: paths[p], Tasks: []taskJSON{}, Archived: len(archived), Conflicts: len(s.Store.Conflicts(p))}
		if pj.Dir != "" {
			pj.Repo = gitinfo.RemoteURL(pj.Dir)
		}
		for _, h := range active {
			pj.Tasks = append(pj.Tasks, taskOf(h))
			if h.Created.After(pj.Updated) {
				pj.Updated = h.Created
			}
		}
		for _, h := range archived {
			if h.Created.After(pj.Updated) {
				pj.Updated = h.Created
			}
		}
		out = append(out, pj)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Updated.After(out[j].Updated) })
	return map[string]any{"projects": out, "root": s.cfg().Root, "home": s.Dirs.Home}, nil
}

func (s *Server) apiProject(w http.ResponseWriter, r *http.Request) (any, error) {
	p, err := s.projectParam(r)
	if err != nil {
		return nil, err
	}
	active, err := s.Store.Tasks(p)
	if err != nil {
		return nil, err
	}
	archived, err := s.Store.Archived(p)
	if err != nil {
		return nil, err
	}
	ds, err := s.Docs.List(p, "")
	if err != nil {
		return nil, err
	}
	out := map[string]any{"key": p, "dir": s.paths()[p], "tasks": []taskJSON{}, "archived": []taskJSON{}, "docs": docList(ds),
		"conflicts": nonNil(s.Store.Conflicts(p))}
	var a, b []taskJSON
	for _, h := range active {
		a = append(a, taskOf(h))
	}
	for _, h := range archived {
		b = append(b, taskOf(h))
	}
	if a != nil {
		out["tasks"] = a
	}
	if b != nil {
		out["archived"] = b
	}
	return out, nil
}

type pickupJSON struct {
	Agent   string `json:"agent"`
	Command string `json:"command"`
}

// pickups lists a copy button per agent.<name> line; none with built-in agents.
func (s *Server) pickups(p, t string) []pickupJSON {
	out := []pickupJSON{}
	if s.cfg().BuiltinAgents {
		return out
	}
	for _, a := range s.cfg().Agents {
		cmd := []string{"baton", "pickup", p, "@" + t}
		if a.Name != s.cfg().DefaultAgent {
			cmd = append(cmd, "--agent", a.Name)
		}
		out = append(out, pickupJSON{Agent: a.Name, Command: agent.Quote(cmd)})
	}
	return out
}

func (s *Server) apiTask(w http.ResponseWriter, r *http.Request) (any, error) {
	p, t, err := s.taskParam(r)
	if err != nil {
		return nil, err
	}
	h, err := s.Store.Get(p, t)
	if err != nil {
		return nil, err
	}
	hist, err := s.Store.History(p, t)
	if err != nil {
		return nil, err
	}
	hj := []taskJSON{}
	for _, x := range hist {
		hj = append(hj, taskOf(x))
	}
	ds, err := s.Docs.List(p, t)
	if err != nil {
		return nil, err
	}
	out := map[string]any{"project": p, "handoff": taskOf(h), "docs": docList(ds), "body": h.Body, "version": h.Version, "history": hj, "forks": nonNil(s.Store.Forks(p, t)), "pickup": s.pickups(p, t),
		"obsidian": s.cfg().ObsidianURL(h.Path)}
	if dir := s.paths()[p]; dir != "" {
		if st, err := os.Stat(dir); err == nil && st.IsDir() {
			stale := gitinfo.Stale(dir, h.Branch, h.Commit)
			out["staleness"] = stale
			out["staleness_lines"] = stale.Lines()
		}
	}
	return out, nil
}

// version returns the current handoff (n = 0) or history entry n (1 = newest).
func (s *Server) version(p, t string, n int) (*store.Handoff, error) {
	if n == 0 {
		return s.Store.Get(p, t)
	}
	hist, err := s.Store.History(p, t)
	if err != nil {
		return nil, err
	}
	if n < 0 || n > len(hist) {
		return nil, errStatus(http.StatusNotFound, "no such history entry")
	}
	return hist[n-1], nil
}

func (s *Server) apiHistory(w http.ResponseWriter, r *http.Request) (any, error) {
	p, t, err := s.taskParam(r)
	if err != nil {
		return nil, err
	}
	n, err := strconv.Atoi(r.PathValue("n"))
	if err != nil {
		return nil, errStatus(http.StatusNotFound, "no such history entry")
	}
	h, err := s.version(p, t, n)
	if err != nil {
		return nil, err
	}
	return map[string]any{"handoff": taskOf(h), "body": h.Body}, nil
}

func (s *Server) apiDiff(w http.ResponseWriter, r *http.Request) (any, error) {
	p, t, err := s.taskParam(r)
	if err != nil {
		return nil, err
	}
	from, err1 := strconv.Atoi(r.URL.Query().Get("from"))
	to := 0
	var err2 error
	if v := r.URL.Query().Get("to"); v != "" {
		to, err2 = strconv.Atoi(v)
	}
	if err1 != nil || err2 != nil {
		return nil, errStatus(http.StatusBadRequest, "from and to must be history numbers (0 = current)")
	}
	a, err := s.version(p, t, from)
	if err != nil {
		return nil, err
	}
	b, err := s.version(p, t, to)
	if err != nil {
		return nil, err
	}
	return map[string]any{"from": taskOf(a), "to": taskOf(b), "lines": Diff(a.Body, b.Body)}, nil
}

// save writes a handoff edited in the dashboard: the title follows the first
// heading. Branch and commit of an existing handoff stay as they were: it may
// come from another worktree or machine than the project directory here. A new
// task takes them from that directory.
func (s *Server) save(p, t string, in store.SaveInput) (any, error) {
	if strings.TrimSpace(in.Body) == "" {
		return nil, errStatus(http.StatusBadRequest, "the handoff is empty")
	}
	in.By = "dashboard"
	if in.Title == "" {
		in.Title = store.FirstHeading(in.Body)
	}
	if in.Branch != "" || in.Commit != "" {
		// a restored version keeps its own
	} else if prev, err := s.Store.Get(p, t); err == nil {
		in.Branch, in.Commit = prev.Branch, prev.Commit
	} else if dir := s.paths()[p]; dir != "" {
		if info, ok := gitinfo.Read(dir); ok {
			in.Branch, in.Commit = info.Branch, info.Commit
		}
	}
	res, err := s.Store.Save(p, t, in)
	if err != nil {
		return nil, err
	}
	warns := store.SizeWarnings(in.Body)
	if len(res.Missing) > 0 {
		warns = append(warns, "missing sections: "+strings.Join(res.Missing, ", "))
	}
	return map[string]any{"handoff": taskOf(res.Handoff), "version": res.Handoff.Version, "warnings": nonNil(warns)}, nil
}

type saveJSON struct {
	Task    string `json:"task"`
	From    string `json:"from"`
	Body    string `json:"body"`
	Version string `json:"version"`
}

func decodeSave(r *http.Request) (saveJSON, error) {
	var in saveJSON
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return in, errStatus(http.StatusBadRequest, "bad request")
	}
	return in, nil
}

// apiSlug suggests a free task name for a title ("" when it has no letters).
func (s *Server) apiSlug(w http.ResponseWriter, r *http.Request) (any, error) {
	p, err := s.projectParam(r)
	if err != nil {
		return nil, err
	}
	words := store.Words(r.URL.Query().Get("title"))
	if words == "" {
		return map[string]string{"task": ""}, nil
	}
	base, err := store.TaskName(words)
	if err != nil {
		base = words + "-task" // a Windows device name such as "con"
	}
	name := base
	for i := 2; ; i++ {
		if _, err := s.Store.Get(p, name); err != nil {
			break
		}
		name = base + "-" + strconv.Itoa(i)
	}
	return map[string]string{"task": name}, nil
}

func (s *Server) apiTemplate(w http.ResponseWriter, r *http.Request) (any, error) {
	return map[string]any{"body": store.Template, "max_chars": store.MaxChars, "max_line": store.MaxLine}, nil
}

// apiCreate starts a task, a fork when "from" names its parent.
func (s *Server) apiCreate(w http.ResponseWriter, r *http.Request) (any, error) {
	p, err := s.projectParam(r)
	if err != nil {
		return nil, err
	}
	in, err := decodeSave(r)
	if err != nil {
		return nil, err
	}
	t, err := store.TaskName(in.Task)
	if err != nil {
		return nil, err
	}
	from := ""
	if in.From != "" {
		if from, err = store.TaskName(in.From); err != nil {
			return nil, err
		}
		if _, err := s.Store.Get(p, from); err != nil {
			return nil, errStatus(http.StatusBadRequest, "no parent task @"+from)
		}
	}
	return s.save(p, t, store.SaveInput{Body: in.Body, From: from, New: true})
}

func (s *Server) apiSave(w http.ResponseWriter, r *http.Request) (any, error) {
	p, t, err := s.taskParam(r)
	if err != nil {
		return nil, err
	}
	in, err := decodeSave(r)
	if err != nil {
		return nil, err
	}
	if in.Version == "" {
		return nil, errStatus(http.StatusBadRequest, "version is required")
	}
	return s.save(p, t, store.SaveInput{Body: in.Body, Expect: in.Version})
}

// apiRevert saves history entry n as the new handoff; the current one goes
// to history like on any save.
func (s *Server) apiRevert(w http.ResponseWriter, r *http.Request) (any, error) {
	p, t, err := s.taskParam(r)
	if err != nil {
		return nil, err
	}
	n, err := strconv.Atoi(r.PathValue("n"))
	if err != nil || n < 1 {
		return nil, errStatus(http.StatusNotFound, "no such history entry")
	}
	in, err := decodeSave(r)
	if err != nil {
		return nil, err
	}
	h, err := s.version(p, t, n)
	if err != nil {
		return nil, err
	}
	return s.save(p, t, store.SaveInput{Body: h.Body, Title: h.Title, Branch: h.Branch, Commit: h.Commit, Expect: in.Version})
}

// apiCheck ticks a "[ ]" item of the current handoff in place.
func (s *Server) apiCheck(w http.ResponseWriter, r *http.Request) (any, error) {
	p, t, err := s.taskParam(r)
	if err != nil {
		return nil, err
	}
	var in struct {
		Line    int    `json:"line"`
		Checked bool   `json:"checked"`
		Version string `json:"version"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return nil, errStatus(http.StatusBadRequest, "bad request")
	}
	h, err := s.Store.Check(p, t, in.Line, in.Checked, in.Version)
	if err != nil {
		return nil, err
	}
	return map[string]any{"handoff": taskOf(h), "version": h.Version, "body": h.Body}, nil
}

func (s *Server) apiDone(w http.ResponseWriter, r *http.Request) (any, error) {
	p, t, err := s.taskParam(r)
	if err != nil {
		return nil, err
	}
	h, err := s.Store.Done(p, t)
	if err != nil {
		return nil, err
	}
	return taskOf(h), nil
}

func (s *Server) apiRestore(w http.ResponseWriter, r *http.Request) (any, error) {
	p, t, err := s.taskParam(r)
	if err != nil {
		return nil, err
	}
	h, err := s.Store.Restore(p, t)
	if err != nil {
		return nil, err
	}
	return taskOf(h), nil
}

func (s *Server) apiRename(w http.ResponseWriter, r *http.Request) (any, error) {
	p, t, err := s.taskParam(r)
	if err != nil {
		return nil, err
	}
	var in struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return nil, errStatus(http.StatusBadRequest, "bad request")
	}
	n, err := store.TaskName(in.Name)
	if err != nil {
		return nil, err
	}
	forks, err := s.Store.Rename(p, t, n)
	if err != nil {
		return nil, err
	}
	return map[string]any{"task": n, "forks_updated": forks}, nil
}

func (s *Server) apiSearch(w http.ResponseWriter, r *http.Request) (any, error) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	type hit struct {
		Project string   `json:"project"`
		Task    taskJSON `json:"task"`
		Snippet string   `json:"snippet,omitempty"`
	}
	out := map[string]any{"tasks": []hit{}, "docs": []docJSON{}}
	if q == "" {
		return out, nil
	}
	words := store.Tokens(q)
	var hits []hit
	for _, p := range s.Store.Projects() {
		for _, list := range [][]*store.Handoff{must(s.Store.Tasks(p)), must(s.Store.Archived(p))} {
			for _, h := range list {
				text := strings.ToLower(p + " " + h.Task + " " + h.Title + "\n" + h.Body)
				all := true
				for _, w := range words {
					all = all && strings.Contains(text, w)
				}
				if all {
					hits = append(hits, hit{Project: p, Task: taskOf(h), Snippet: snippet(h.Body, words)})
				}
			}
		}
	}
	if hits != nil {
		out["tasks"] = hits
	}
	var dj []docJSON
	for _, p := range s.Store.Projects() {
		ds, _ := s.Docs.List(p, "")
		for _, d := range ds {
			text := strings.ToLower(d.ID + " " + d.Title + "\n" + d.Body)
			all := true
			for _, w := range words {
				all = all && strings.Contains(text, w)
			}
			if all {
				dj = append(dj, docOf(d, false))
			}
		}
	}
	if dj != nil {
		out["docs"] = dj
	}
	return out, nil
}

func must(hs []*store.Handoff, _ error) []*store.Handoff { return hs }

func snippet(body string, words []string) string {
	for _, l := range strings.Split(body, "\n") {
		ll := strings.ToLower(l)
		for _, w := range words {
			if strings.Contains(ll, w) {
				l = strings.TrimSpace(l)
				if r := []rune(l); len(r) > 160 {
					l = string(r[:160]) + "…"
				}
				return l
			}
		}
	}
	return ""
}

// nonNil keeps empty lists as [] in JSON instead of null.
func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

type docJSON struct {
	ID      string `json:"id"`
	Project string `json:"project"`
	Task    string `json:"task"`
	Title   string `json:"title"`
	Updated string `json:"updated"`
	Body    string `json:"body,omitempty"`
}

func docOf(d *docs.Doc, body bool) docJSON {
	j := docJSON{ID: d.ID, Project: d.Project, Task: d.Task, Title: d.Title,
		Updated: d.Updated.Format(time.RFC3339)}
	if body {
		j.Body = d.Body
	}
	return j
}

func docList(ds []*docs.Doc) []docJSON {
	out := []docJSON{}
	for _, d := range ds {
		out = append(out, docOf(d, false))
	}
	return out
}

func (s *Server) docParam(r *http.Request) (*docs.Doc, error) {
	p, t, err := s.taskParam(r)
	if err != nil {
		return nil, err
	}
	d, err := s.Docs.Get(p, t, r.PathValue("id"))
	if err != nil {
		return nil, errStatus(http.StatusNotFound, "no such doc")
	}
	return d, nil
}

func (s *Server) apiDoc(w http.ResponseWriter, r *http.Request) (any, error) {
	d, err := s.docParam(r)
	if err != nil {
		return nil, err
	}
	return map[string]any{"doc": docOf(d, true), "version": d.Version, "obsidian": s.cfg().ObsidianURL(d.Path)}, nil
}

type docEditJSON struct {
	Title   string `json:"title"`
	Body    string `json:"body"`
	Version string `json:"version"`
}

func decodeDoc(r *http.Request) (docEditJSON, error) {
	var in docEditJSON
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return in, errStatus(http.StatusBadRequest, "bad request")
	}
	return in, nil
}

// apiDocNew writes a doc of a task.
func (s *Server) apiDocNew(w http.ResponseWriter, r *http.Request) (any, error) {
	p, t, err := s.taskParam(r)
	if err != nil {
		return nil, err
	}
	in, err := decodeDoc(r)
	if err != nil {
		return nil, err
	}
	body := in.Body
	// A body starting with "---" would be read as frontmatter: keep it text.
	if strings.HasPrefix(strings.TrimSpace(body), "---") {
		body = "\n" + body
	}
	d, warns, err := s.Docs.New(docs.NewInput{Project: p, Task: t, Title: in.Title, Body: body})
	if err != nil {
		return nil, err
	}
	return map[string]any{"doc": docOf(d, false), "warnings": nonNil(warns)}, nil
}

// apiDocEdit saves a doc; a file changed since version is a conflict.
func (s *Server) apiDocEdit(w http.ResponseWriter, r *http.Request) (any, error) {
	d, err := s.docParam(r)
	if err != nil {
		return nil, err
	}
	in, err := decodeDoc(r)
	if err != nil {
		return nil, err
	}
	if in.Version == "" {
		return nil, errStatus(http.StatusBadRequest, "version is required")
	}
	nd, warns, err := s.Docs.Edit(d, docs.EditInput{Title: in.Title, Body: in.Body, Expect: in.Version})
	if err != nil {
		return nil, err
	}
	return map[string]any{"doc": docOf(nd, false), "warnings": nonNil(warns)}, nil
}

func (s *Server) apiDocDelete(w http.ResponseWriter, r *http.Request) (any, error) {
	d, err := s.docParam(r)
	if err != nil {
		return nil, err
	}
	if err := s.Docs.Delete(d); err != nil {
		return nil, err
	}
	return map[string]bool{"ok": true}, nil
}
