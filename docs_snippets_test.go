package panel_test

// Compiles the schema code shown in docs/laravel-go.md, so the guide stays in step with the module.

import (
	"net/url"
	"strings"
	"testing"

	panel "github.com/alfianm/inertia-panel-go"
)

func guidePanel(path string) panel.Panel {
	item := func(label, url, icon string) panel.NavItem {
		return panel.NavItem{Label: label, URL: url, Icon: icon, Active: strings.HasPrefix(path, url)}
	}
	return panel.Panel{
		Brand:    panel.Brand{Name: "Admin"},
		Locale:   "id", // teks bawaan panel dalam bahasa Indonesia
		DarkMode: true,
		Navigation: []panel.NavGroup{
			{Group: "Kelola", Items: []panel.NavItem{item("Users", "/admin/users", "users")}},
		},
		UserMenu: []panel.MenuItem{
			{Label: "Keluar", URL: "/logout", Icon: "logout", Method: panel.MethodPost, Color: panel.Danger},
		},
	}
}

var guideUsers = panel.NewResource("users", "User", "Users", "/admin/users")

func guideUsersTable() panel.Table {
	return panel.Table{
		Heading:           "Semua user",
		Searchable:        true,
		SearchPlaceholder: "Cari nama atau email",
		Columns: []panel.Column{
			{Name: "name", Label: "User", Description: "email", Avatar: true, Sortable: true},
			{Name: "role", Type: panel.ColumnBadge, Sortable: true, Colors: map[string]panel.Color{"Admin": panel.Primary, "Editor": panel.Info}},
			{Name: "created_at", Label: "Bergabung", Sortable: true, Toggleable: true, Format: &panel.Format{Type: panel.FormatDate}},
		},
		Filters: []panel.Filter{{Name: "role", Options: panel.Options("Admin", "Editor", "Viewer")}},
		RecordActions: []panel.Action{
			{Name: "view", URL: "/admin/users/{id}"},
			{Name: "edit", Color: panel.Gray, URL: "/admin/users/{id}/edit"},
		},
		BulkActions: []panel.Action{
			{Name: "delete", Label: "Hapus terpilih", Color: panel.Danger, RequiresConfirmation: true,
				Modal: &panel.Modal{Heading: "Hapus user terpilih?", SubmitLabel: "Hapus", SubmitColor: panel.Danger}},
		},
		PerPageOptions: []int{10, 25, 50},
		RecordURL:      "/admin/users/{id}",
	}
}

func guideUserForm(op panel.Operation, method panel.Method, action, cancelURL string) panel.Form {
	password := panel.Field{Name: "password", Type: panel.FieldPassword, Required: true}
	if op == panel.Edit {
		password = panel.Field{Name: "password", Label: "Password baru", Type: panel.FieldPassword, HelperText: "Kosongkan kalau tidak diganti"}
	}
	return panel.Form{
		Columns: 3,
		Sections: []panel.Section{
			{Heading: "Akun", Columns: 2, ColumnSpan: 2, Fields: []panel.Field{
				{Name: "name", Label: "Nama", Required: true},
				{Name: "email", Type: panel.FieldEmail, Required: true},
				password,
			}},
			{Heading: "Akses", ColumnSpan: 1, Fields: []panel.Field{
				{Name: "role", Type: panel.FieldSelect, Required: true, Options: panel.Options("Admin", "Editor", "Viewer")},
			}},
		},
		Action: action, Method: method, CancelLabel: "Batal", CancelURL: cancelURL,
	}
}

func TestGuideSnippets(t *testing.T) {
	defaults := panel.NewQuery()
	defaults.Sort, defaults.Direction, defaults.PerPage = "created_at", panel.Desc, 10
	values, _ := url.ParseQuery("search=ri&sort=name&direction=asc&filters%5Brole%5D=Admin&perPage=25")
	q := panel.QueryFromValues(values, defaults).
		AllowSort([]string{"name", "role", "created_at"}, "created_at", panel.Desc).
		AllowPerPage([]int{10, 25, 50}).
		AllowFilters([]string{"role"})
	if q.Search != "ri" || q.Sort != "name" || q.PerPage != 25 || q.Filter("role") != "Admin" {
		t.Fatalf("query: %+v", q)
	}

	rows := []map[string]any{{"id": 1, "name": "Rina", "email": "rina@contoh.id", "role": "Admin", "created_at": "2025-02-11T03:00:00Z"}}
	page := panel.NewIndexPage(
		guideUsers,
		panel.PageMeta{
			Title:         "Users",
			Breadcrumbs:   []panel.Breadcrumb{panel.Current("Users")},
			HeaderActions: []panel.Action{{Name: "create", Label: "User baru", Icon: "plus", URL: "/admin/users/create"}},
		},
		guideUsersTable(),
		q,
		panel.Records{Data: rows, Meta: panel.NewPageInfo(1, q.Page, q.PerPage)},
	)
	v := asJSON(t, page).(map[string]any)
	if v["resource"].(map[string]any)["urls"].(map[string]any)["actions"] != "/admin/users/actions" {
		t.Fatalf("actions url: %v", v["resource"])
	}

	create := panel.FormPage{
		Operation: panel.Create,
		Resource:  guideUsers,
		Page:      panel.PageMeta{Title: "User baru", Breadcrumbs: []panel.Breadcrumb{panel.Crumb("Users", "/admin/users"), panel.Current("Baru")}},
		Form:      guideUserForm(panel.Create, panel.MethodPost, "/admin/users", "/admin/users"),
		Values:    map[string]any{"name": "", "email": "", "password": "", "role": ""},
	}
	if create.Component() != "admin/resources/create" {
		t.Fatal(create.Component())
	}

	shared := asJSON(t, guidePanel("/admin/users/1")).(map[string]any)
	item := shared["navigation"].([]any)[0].(map[string]any)["items"].([]any)[0].(map[string]any)
	if item["active"] != true {
		t.Fatalf("active: %v", item)
	}
	if shared["locale"] != "id" {
		t.Fatalf("locale: %v", shared["locale"])
	}
}
