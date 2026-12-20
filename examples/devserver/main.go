// Command devserver is a small Inertia backend for trying the React pages without a Laravel app.
//
// It speaks the Inertia protocol with the standard library only, keeps the demo users in memory,
// and uses the same panel types a Laravel Go handler would. It is a playground, not a framework:
// one in-memory "session" is shared by every visitor.
//
//	cd react && npm install && npm run playground:build
//	cd go && go run ./examples/devserver
//	open http://localhost:8080/admin/users
//
// With hot reload, run `npm run playground` in react/ too, start this with -vite,
// and open http://localhost:5173/admin/users instead (Vite proxies /admin to this server).
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"html"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	panel "github.com/alfianm/inertia-panel-go"
	"github.com/alfianm/inertia-panel-go/examples/users"
)

const version = "devserver-1"

var (
	addr    = flag.String("addr", "127.0.0.1:8080", "listen address")
	useVite = flag.Bool("vite", false, "load scripts from the Vite dev server (open the app through Vite on :5173)")
	dist    = flag.String("dist", "../inertia-panel/react/playground/dist", "built playground (npm run playground:build)")
)

// ---------- Inertia protocol ----------

type component interface{ Component() string }

type inertiaPage struct {
	Component string         `json:"component"`
	Props     map[string]any `json:"props"`
	URL       string         `json:"url"`
	Version   string         `json:"version"`
	// Flash is Inertia 3's one-time flash data. The panel shows flash["toast"] as a toast,
	// which is what inertia.Flash(r, "toast", ...) produces in Laravel Go.
	Flash map[string]any `json:"flash"`
}

// session stands in for Laravel's session: validation errors and a flash message
// survive exactly one redirect.
type session struct {
	mu     sync.Mutex
	errors map[string]string
	flash  *panel.Flash
}

func (s *session) put(errors map[string]string, flash *panel.Flash) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.errors, s.flash = errors, flash
}

func (s *session) take() (map[string]string, *panel.Flash) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, f := s.errors, s.flash
	s.errors, s.flash = nil, nil
	return e, f
}

type app struct {
	mu      sync.Mutex
	users   []users.User
	nextID  int
	session session
}

func (a *app) render(w http.ResponseWriter, r *http.Request, page component) {
	if r.Header.Get("X-Inertia") == "true" && r.Method == http.MethodGet && r.Header.Get("X-Inertia-Version") != version {
		w.Header().Set("X-Inertia-Location", r.URL.RequestURI())
		w.WriteHeader(http.StatusConflict)
		return
	}

	b, err := json.Marshal(page)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	props := map[string]any{}
	_ = json.Unmarshal(b, &props)

	a.mu.Lock()
	count := len(a.users)
	a.mu.Unlock()
	for k, v := range users.Shared(count) {
		if _, ok := props[k]; !ok {
			props[k] = v
		}
	}
	errors, flash := a.session.take()
	if errors == nil {
		errors = map[string]string{}
	}
	props["errors"] = errors
	flashData := map[string]any{}
	if flash != nil {
		flashData["toast"] = flash
	}

	p := inertiaPage{Component: page.Component(), Props: props, URL: r.URL.RequestURI(), Version: version, Flash: flashData}
	w.Header().Set("Vary", "X-Inertia")
	if r.Header.Get("X-Inertia") == "true" {
		w.Header().Set("X-Inertia", "true")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(p)
		return
	}
	data, _ := json.Marshal(p) // Marshal escapes <, > and &, so this is safe inside <script>.
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Panel</title>
<link rel="preconnect" href="https://fonts.googleapis.com">
<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Public+Sans:wght@400;500;600&display=swap">
%s
</head>
<body style="margin:0">
<script data-page="app" type="application/json">%s</script>
<div id="app"></div>
</body>
</html>`, assetTags(), data)
}

// redirect answers a form or action. 303 makes the browser follow with GET, which Inertia
// requires after PUT, PATCH and DELETE.
func (a *app) redirect(w http.ResponseWriter, r *http.Request, to string, errors map[string]string, flash *panel.Flash) {
	a.session.put(errors, flash)
	http.Redirect(w, r, to, http.StatusSeeOther)
}

func back(r *http.Request, fallback string) string {
	if ref := r.Referer(); ref != "" {
		if i := strings.Index(ref, "/admin"); i >= 0 {
			return ref[i:]
		}
	}
	return fallback
}

func assetTags() string {
	if *useVite {
		return `<script type="module">
import RefreshRuntime from '/@react-refresh'
RefreshRuntime.injectIntoGlobalHook(window)
window.$RefreshReg$ = () => {}
window.$RefreshSig$ = () => (type) => type
window.__vite_plugin_react_preamble_installed__ = true
</script>
<script type="module" src="/@vite/client"></script>
<script type="module" src="/playground/main.tsx"></script>`
	}
	raw, err := os.ReadFile(filepath.Join(*dist, ".vite", "manifest.json"))
	if err != nil {
		return `<p style="font:16px system-ui;padding:24px">Build the playground first: <code>cd react &amp;&amp; npm run playground:build</code>, or start with <code>-vite</code>.</p>`
	}
	var manifest map[string]struct {
		File string   `json:"file"`
		CSS  []string `json:"css"`
	}
	_ = json.Unmarshal(raw, &manifest)
	entry := manifest["playground/main.tsx"]
	tags := fmt.Sprintf(`<script type="module" src="/%s"></script>`, html.EscapeString(entry.File))
	for _, css := range entry.CSS {
		tags += fmt.Sprintf(`<link rel="stylesheet" href="/%s">`, html.EscapeString(css))
	}
	return tags
}

// ---------- Request data ----------

// input reads a JSON body, or a multipart body when the form had a file in it.
func input(r *http.Request) map[string]any {
	out := map[string]any{}
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		if err := r.ParseMultipartForm(4 << 20); err == nil {
			for k, v := range r.MultipartForm.Value {
				if i := strings.Index(k, "["); i > 0 { // skills[0], skills[]
					key := k[:i]
					list, _ := out[key].([]any)
					for _, s := range v {
						list = append(list, s)
					}
					out[key] = list
					continue
				}
				if len(v) > 0 {
					out[k] = v[0]
				}
			}
		}
		return out
	}
	_ = json.NewDecoder(r.Body).Decode(&out)
	return out
}

func str(m map[string]any, key string) string {
	switch v := m[key].(type) {
	case string:
		return strings.TrimSpace(v)
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(v)
	}
	return ""
}

func strs(m map[string]any, key string) []string {
	out := []string{}
	list, _ := m[key].([]any)
	for _, v := range list {
		if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
			out = append(out, strings.TrimSpace(s))
		}
	}
	return out
}

func ids(m map[string]any) []int {
	out := []int{}
	list, _ := m["ids"].([]any)
	for _, v := range list {
		switch n := v.(type) {
		case float64:
			out = append(out, int(n))
		case string:
			if i, err := strconv.Atoi(n); err == nil {
				out = append(out, i)
			}
		}
	}
	return out
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

// ---------- Users ----------

func (a *app) find(id string) (users.User, int, bool) {
	n, err := strconv.Atoi(id)
	if err != nil {
		return users.User{}, -1, false
	}
	for i, u := range a.users {
		if u.ID == n {
			return u, i, true
		}
	}
	return users.User{}, -1, false
}

var roles = []string{"Admin", "Editor", "Viewer"}

func (a *app) validate(data map[string]any, creating bool, selfID int) map[string]string {
	errs := map[string]string{}
	if str(data, "name") == "" {
		errs["name"] = "Enter a name."
	}
	email := strings.ToLower(str(data, "email"))
	switch {
	case email == "":
		errs["email"] = "Enter an email address."
	case !strings.Contains(email, "@") || !strings.Contains(email, "."):
		errs["email"] = "Enter an email address like name@company.com."
	default:
		for _, u := range a.users {
			if u.ID != selfID && strings.EqualFold(u.Email, email) {
				errs["email"] = "Someone already uses this email."
			}
		}
	}
	pw := str(data, "password")
	if creating && pw == "" {
		errs["password"] = "Enter a password."
	} else if pw != "" && len(pw) < 8 {
		errs["password"] = "Use at least 8 characters."
	}
	if !slices.Contains(roles, str(data, "role")) {
		errs["role"] = "Choose a role."
	}
	if len(str(data, "bio")) > 200 {
		errs["bio"] = "Keep the bio under 200 characters."
	}
	return errs
}

func (a *app) routes() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /admin/users", func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		all := slices.Clone(a.users)
		a.mu.Unlock()
		q := panel.QueryFromValues(r.URL.Query(), users.DefaultQuery())
		a.render(w, r, users.IndexPage(all, q))
	})

	mux.HandleFunc("GET /admin/users/create", func(w http.ResponseWriter, r *http.Request) {
		a.render(w, r, users.CreatePage())
	})

	mux.HandleFunc("POST /admin/users", func(w http.ResponseWriter, r *http.Request) {
		data := input(r)
		a.mu.Lock()
		errs := a.validate(data, true, 0)
		if len(errs) > 0 {
			a.mu.Unlock()
			a.redirect(w, r, "/admin/users/create", errs, nil)
			return
		}
		status := "Invited"
		if str(data, "status") == "Suspended" {
			status = "Suspended"
		}
		u := users.User{
			ID: a.nextID, Name: str(data, "name"), Email: strings.ToLower(str(data, "email")), Role: str(data, "role"),
			Status: status, LastActive: "Never", JoinedAt: time.Now().Format("2006-01-02"),
			Bio: str(data, "bio"), Skills: strs(data, "skills"),
		}
		a.nextID++
		a.users = append(a.users, u)
		a.mu.Unlock()
		a.redirect(w, r, fmt.Sprintf("/admin/users/%d", u.ID), nil, &panel.Flash{Type: panel.FlashSuccess, Title: "User created", Body: u.Name + " can sign in once they accept the invite."})
	})

	mux.HandleFunc("GET /admin/users/{id}", func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		u, _, ok := a.find(r.PathValue("id"))
		a.mu.Unlock()
		if !ok {
			a.redirect(w, r, "/admin/users", nil, &panel.Flash{Type: panel.FlashWarning, Title: "That user no longer exists"})
			return
		}
		a.render(w, r, users.ViewPage(u))
	})

	mux.HandleFunc("GET /admin/users/{id}/edit", func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		u, _, ok := a.find(r.PathValue("id"))
		a.mu.Unlock()
		if !ok {
			a.redirect(w, r, "/admin/users", nil, &panel.Flash{Type: panel.FlashWarning, Title: "That user no longer exists"})
			return
		}
		a.render(w, r, users.EditPage(u))
	})

	mux.HandleFunc("PUT /admin/users/{id}", func(w http.ResponseWriter, r *http.Request) {
		data := input(r)
		a.mu.Lock()
		u, i, ok := a.find(r.PathValue("id"))
		if !ok {
			a.mu.Unlock()
			a.redirect(w, r, "/admin/users", nil, &panel.Flash{Type: panel.FlashWarning, Title: "That user no longer exists"})
			return
		}
		if errs := a.validate(data, false, u.ID); len(errs) > 0 {
			a.mu.Unlock()
			a.redirect(w, r, fmt.Sprintf("/admin/users/%d/edit", u.ID), errs, nil)
			return
		}
		u.Name, u.Email, u.Role = str(data, "name"), strings.ToLower(str(data, "email")), str(data, "role")
		u.Bio, u.Skills = str(data, "bio"), strs(data, "skills")
		if s := str(data, "status"); s == "Suspended" || (s == "Active" && u.Status == "Suspended") {
			u.Status = s
		}
		a.users[i] = u
		a.mu.Unlock()
		a.redirect(w, r, fmt.Sprintf("/admin/users/%d", u.ID), nil, &panel.Flash{Type: panel.FlashSuccess, Title: "Changes saved"})
	})

	mux.HandleFunc("DELETE /admin/users/{id}", func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		u, i, ok := a.find(r.PathValue("id"))
		if ok {
			a.users = slices.Delete(a.users, i, i+1)
		}
		a.mu.Unlock()
		a.redirect(w, r, "/admin/users", nil, &panel.Flash{Type: panel.FlashSuccess, Title: "User deleted", Body: u.Name + " can no longer sign in."})
	})

	setStatus := func(status, title string, needsReason bool) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			data := input(r)
			a.mu.Lock()
			u, i, ok := a.find(r.PathValue("id"))
			if !ok {
				a.mu.Unlock()
				a.redirect(w, r, "/admin/users", nil, nil)
				return
			}
			if needsReason && str(data, "reason") == "" {
				a.mu.Unlock()
				a.redirect(w, r, back(r, fmt.Sprintf("/admin/users/%d", u.ID)), map[string]string{"reason": "Choose a reason."}, nil)
				return
			}
			a.users[i].Status = status
			a.mu.Unlock()
			a.redirect(w, r, fmt.Sprintf("/admin/users/%d", u.ID), nil, &panel.Flash{Type: panel.FlashSuccess, Title: fmt.Sprintf(title, u.Name)})
		}
	}
	mux.HandleFunc("POST /admin/users/{id}/suspend", setStatus("Suspended", "%s is suspended", true))
	mux.HandleFunc("POST /admin/users/{id}/reactivate", setStatus("Active", "%s can sign in again", false))

	// Actions without their own URL post { action, ids, data } here.
	mux.HandleFunc("POST /admin/users/actions", func(w http.ResponseWriter, r *http.Request) {
		body := input(r)
		data, _ := body["data"].(map[string]any)
		if data == nil {
			data = map[string]any{}
		}
		selected := ids(body)
		to := back(r, "/admin/users")

		switch str(body, "action") {
		case "delete":
			a.mu.Lock()
			before := len(a.users)
			a.users = slices.DeleteFunc(a.users, func(u users.User) bool { return slices.Contains(selected, u.ID) })
			n := before - len(a.users)
			a.mu.Unlock()
			if strings.Contains(to, "/admin/users/") {
				to = "/admin/users"
			}
			a.redirect(w, r, to, nil, &panel.Flash{Type: panel.FlashSuccess, Title: plural(n, "user", "users") + " deleted"})

		case "export":
			a.redirect(w, r, to, nil, &panel.Flash{Type: panel.FlashInfo, Title: "Export started", Body: "The CSV of " + plural(len(selected), "user", "users") + " will be emailed to you."})

		case "invite":
			emails := strs(data, "emails")
			errs := map[string]string{}
			if len(emails) == 0 {
				errs["emails"] = "Add at least one email address."
			}
			for _, e := range emails {
				if !strings.Contains(e, "@") {
					errs["emails"] = fmt.Sprintf("%q is not an email address.", e)
				}
			}
			if !slices.Contains(roles, str(data, "role")) {
				errs["role"] = "Choose a role."
			}
			if len(errs) > 0 {
				a.redirect(w, r, to, errs, nil)
				return
			}
			a.mu.Lock()
			for _, e := range emails {
				name := strings.Split(e, "@")[0]
				name = strings.ToUpper(name[:1]) + name[1:]
				a.users = append(a.users, users.User{ID: a.nextID, Name: name, Email: strings.ToLower(e), Role: str(data, "role"), Status: "Invited", LastActive: "Never", JoinedAt: time.Now().Format("2006-01-02"), Skills: []string{}})
				a.nextID++
			}
			a.mu.Unlock()
			a.redirect(w, r, to, nil, &panel.Flash{Type: panel.FlashSuccess, Title: plural(len(emails), "invite", "invites") + " sent"})

		default:
			http.NotFound(w, r)
		}
	})

	mux.HandleFunc("POST /logout", func(w http.ResponseWriter, r *http.Request) {
		a.redirect(w, r, "/admin/users", nil, &panel.Flash{Type: panel.FlashInfo, Title: "Signing out is not part of this demo"})
	})

	// The dashboard: the "eCommerce" link of the sidebar.
	mux.HandleFunc("GET /admin", func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		all := slices.Clone(a.users)
		a.mu.Unlock()
		a.render(w, r, users.DashboardPage(all))
	})

	// Options of the searchable "Manager" select: admins whose name contains ?search, or the
	// one whose id is ?value.
	mux.HandleFunc("GET /admin/users/options", func(w http.ResponseWriter, r *http.Request) {
		search, value := strings.ToLower(r.URL.Query().Get("search")), r.URL.Query().Get("value")
		options := []panel.Option{}
		a.mu.Lock()
		for _, u := range a.users {
			id := strconv.Itoa(u.ID)
			match := value == id || (value == "" && u.Role == "Admin" && strings.Contains(strings.ToLower(u.Name), search))
			if match && r.URL.Query().Get("field") == "manager_id" {
				options = append(options, panel.Option{Value: id, Label: u.Name})
			}
		}
		a.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(options)
	})

	// The dashboard's photos: a colored square with the user's initials.
	mux.HandleFunc("GET /storage/avatars/{file}", func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		u, _, ok := a.find(strings.TrimSuffix(r.PathValue("file"), ".jpg"))
		a.mu.Unlock()
		if !ok {
			http.NotFound(w, r)
			return
		}
		initials := ""
		for _, word := range strings.Fields(u.Name) {
			if len(initials) < 2 {
				initials += strings.ToUpper(word[:1])
			}
		}
		hues := []int{221, 152, 199, 32, 262}
		w.Header().Set("Content-Type", "image/svg+xml")
		fmt.Fprintf(w, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 40 40"><rect width="40" height="40" fill="hsl(%d 70%% 88%%)"/><text x="20" y="25" font-family="sans-serif" font-size="14" text-anchor="middle" fill="hsl(%d 60%% 30%%)">%s</text></svg>`,
			hues[u.ID%len(hues)], hues[u.ID%len(hues)], initials)
	})

	// Other menu entries are not part of this demo.
	mux.HandleFunc("GET /admin/", func(w http.ResponseWriter, r *http.Request) {
		a.redirect(w, r, "/admin/users", nil, &panel.Flash{Type: panel.FlashInfo, Title: "Only Users is in this demo", Body: r.URL.Path + " is a page you add in your app."})
	})
	// No icon, without a 404 in the browser console.
	mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/admin/users", http.StatusFound)
	})
	if !*useVite {
		mux.Handle("GET /assets/", http.FileServer(http.Dir(*dist)))
	}
	return mux
}

func main() {
	flag.Parse()
	all := users.DemoUsers()
	sort.Slice(all, func(i, j int) bool { return all[i].ID < all[j].ID })
	a := &app{users: all, nextID: all[len(all)-1].ID + 1}

	log.Printf("Inertia demo backend on http://%s/admin/users", *addr)
	if *useVite {
		log.Printf("Open it through Vite instead: http://localhost:5173/admin/users")
	}
	log.Fatal(http.ListenAndServe(*addr, logRequests(a.routes())))
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		kind := "html"
		if r.Header.Get("X-Inertia") == "true" {
			kind = "inertia"
		}
		if !strings.HasPrefix(r.URL.Path, "/assets/") {
			log.Printf("%s %s (%s)", r.Method, r.URL.RequestURI(), kind)
		}
		next.ServeHTTP(w, r)
	})
}
