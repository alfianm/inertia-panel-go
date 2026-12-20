package panel_test

// The module must produce exactly the JSON in contract/fixtures. The Rust crate is tested
// against the same files, so both backends stay interchangeable for the React pages.

import (
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	panel "github.com/alfianm/inertia-panel-go"
	"github.com/alfianm/inertia-panel-go/examples/users"
)

func fixture(t *testing.T, name string) map[string]any {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "contract", "fixtures", name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var v map[string]any
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func asJSON(t *testing.T, v any) any {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var out any
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func same(t *testing.T, name string, got any, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		g, _ := json.MarshalIndent(got, "", "  ")
		w, _ := json.MarshalIndent(want, "", "  ")
		t.Fatalf("%s differs from fixture\n--- got ---\n%s\n--- want ---\n%s", name, g, w)
	}
}

type component interface{ Component() string }

func check(t *testing.T, name string, page component, wantComponent string) {
	t.Helper()
	if page.Component() != wantComponent {
		t.Fatalf("%s: component %q, want %q", name, page.Component(), wantComponent)
	}
	same(t, name, asJSON(t, page), fixture(t, name)["props"])
}

func TestPagesMatchFixtures(t *testing.T) {
	all := users.DemoUsers()
	check(t, "users-index", users.IndexPage(all, users.DefaultQuery()), "admin/resources/index")
	check(t, "users-create", users.CreatePage(), "admin/resources/create")
	check(t, "users-edit", users.EditPage(all[0]), "admin/resources/edit")
	check(t, "users-view", users.ViewPage(all[0]), "admin/resources/view")
	check(t, "users-view-suspended", users.ViewPage(all[3]), "admin/resources/view")
	check(t, "login", users.LoginPage(), "admin/auth/login")
	check(t, "dashboard", users.DashboardPage(all), "admin/dashboard")
}

func TestQueryFromValuesMatchesFixture(t *testing.T) {
	v, _ := url.ParseQuery("search=a&filters%5Brole%5D=Editor&sort=name&direction=asc&page=1&perPage=10")
	q := panel.QueryFromValues(v, users.DefaultQuery())
	if q.Sort != "name" || q.Direction != panel.Asc || q.Filter("role") != "Editor" {
		t.Fatalf("parsed query: %+v", q)
	}
	check(t, "users-index-query", users.IndexPage(users.DemoUsers(), q), "admin/resources/index")
}

func TestSharedPropsMatchFixture(t *testing.T) {
	same(t, "shared", asJSON(t, users.Shared(10)), any(fixture(t, "shared")))
}

func TestPageInfo(t *testing.T) {
	if got := panel.NewPageInfo(0, 3, 10); got != (panel.PageInfo{Total: 0, From: 0, To: 0, Page: 1, LastPage: 1, PerPage: 10}) {
		t.Fatalf("empty: %+v", got)
	}
	if got := panel.NewPageInfo(23, 3, 10); got != (panel.PageInfo{Total: 23, From: 21, To: 23, Page: 3, LastPage: 3, PerPage: 10}) {
		t.Fatalf("last page: %+v", got)
	}
	if got := panel.NewPageInfo(23, 9, 10).Page; got != 3 {
		t.Fatalf("clamp: %d", got)
	}
}

func TestQueryRejectsUnknownSortAndFilters(t *testing.T) {
	v, _ := url.ParseQuery("sort=password&filters%5Bsecret%5D=x&perPage=1000")
	q := panel.QueryFromValues(v, panel.NewQuery()).
		AllowSort([]string{"name"}, "name", panel.Asc).
		AllowFilters([]string{"role"}).
		AllowPerPage([]int{10, 25})
	want := map[string]any{"search": "", "sort": "name", "direction": "asc", "filters": map[string]any{}, "page": float64(1), "perPage": float64(10)}
	same(t, "query", asJSON(t, q), want)
}
