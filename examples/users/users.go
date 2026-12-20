// Package users is the Users resource used by the examples, the tests and the JSON fixtures.
// In a real app the rows come from your database; everything else stays the same.
package users

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	panel "github.com/alfianm/inertia-panel-go"
)

type User struct {
	ID         int
	Name       string
	Email      string
	Role       string
	Status     string
	Verified   bool
	LastActive string
	JoinedAt   string
	Bio        string
	Skills     []string
	Signins    int
	Edits      int
}

func DemoUsers() []User {
	return []User{
		{1, "Rina Wulandari", "rina@contoh.id", "Admin", "Active", true, "2 minutes ago", "2025-02-11", "Runs the support team and the weekly reports.", []string{"Customer support", "Reporting"}, 86, 1204},
		{2, "Budi Santoso", "budi@contoh.id", "Editor", "Active", true, "1 hour ago", "2025-04-03", "", []string{"Copywriting"}, 64, 860},
		{3, "Maya Putri", "maya@contoh.id", "Viewer", "Invited", false, "Never", "2026-12-02", "", []string{}, 0, 0},
		{4, "Andi Pratama", "andi@contoh.id", "Editor", "Suspended", false, "12 Nov 2026", "2026-01-15", "", []string{"Data entry"}, 12, 145},
		{5, "Sari Lestari", "sari@contoh.id", "Viewer", "Active", true, "Yesterday", "2026-06-02", "", []string{}, 41, 310},
		{6, "Dimas Ramadhan", "dimas@contoh.id", "Admin", "Active", true, "Today, 08:12", "2024-11-28", "Owns billing and roles.", []string{"Billing", "Security"}, 93, 1530},
		{7, "Laras Anggraini", "laras@contoh.id", "Viewer", "Active", true, "3 days ago", "2026-11-30", "", []string{}, 22, 96},
		{8, "Yoga Saputra", "yoga@contoh.id", "Editor", "Active", true, "Today, 10:40", "2025-08-19", "", []string{"Job postings"}, 57, 702},
		{9, "Fitri Handayani", "fitri@contoh.id", "Viewer", "Invited", false, "Never", "2026-12-01", "", []string{}, 0, 0},
		{10, "Hendra Wijaya", "hendra@contoh.id", "Admin", "Active", true, "5 hours ago", "2025-01-09", "", []string{"Logistics"}, 70, 1108},
	}
}

func Resource() panel.Resource {
	return panel.NewResource("users", "User", "Users", "/admin/users")
}

func FmtDate(iso string) string {
	months := []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}
	p := strings.Split(iso, "-")
	if len(p) != 3 {
		return iso
	}
	m, _ := strconv.Atoi(p[1])
	d, _ := strconv.Atoi(p[2])
	m = max(1, min(12, m))
	return fmt.Sprintf("%d %s %s", d, months[m-1], p[0])
}

func Thousands(n int) string {
	s := strconv.Itoa(n)
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(c)
	}
	return b.String()
}

func roleOptions() []panel.Option {
	return []panel.Option{
		{Value: "Admin", Label: "Admin", Description: "Everything, including billing and roles"},
		{Value: "Editor", Label: "Editor", Description: "Creates and edits records"},
		{Value: "Viewer", Label: "Viewer", Description: "Read-only access"},
	}
}

func deleteModal(heading string) *panel.Modal {
	return &panel.Modal{Heading: heading, Description: "They lose access right away. Records they created stay.", SubmitLabel: "Delete", SubmitColor: panel.Danger}
}

func DefaultQuery() panel.Query {
	q := panel.NewQuery()
	q.Sort, q.Direction, q.PerPage = "joined", panel.Desc, 5
	return q
}

var roleColors = map[string]panel.Color{"Admin": panel.Primary, "Editor": panel.Info, "Viewer": panel.Gray}
var statusColors = map[string]panel.Color{"Active": panel.Success, "Invited": panel.Warning, "Suspended": panel.Danger}

func Table() panel.Table {
	return panel.Table{
		Heading:           "All users",
		Searchable:        true,
		SearchPlaceholder: "Search name or email",
		Columns: []panel.Column{
			{Name: "name", Label: "User", Description: "email", Avatar: true, Sortable: true},
			{Name: "role", Type: panel.ColumnBadge, Sortable: true, Colors: roleColors},
			{Name: "status", Type: panel.ColumnBadge, Colors: statusColors},
			{Name: "verified", Label: "Email verified", Type: panel.ColumnBoolean, Toggleable: true},
			{Name: "last_active", Label: "Last active", Toggleable: true},
			{Name: "joined", Sortable: true, Toggleable: true},
		},
		Filters: []panel.Filter{
			{Name: "role", Options: panel.Options("Admin", "Editor", "Viewer")},
			{Name: "status", Options: panel.Options("Active", "Invited", "Suspended")},
		},
		RecordActions: []panel.Action{
			{Name: "view", URL: "/admin/users/{id}"},
			{Name: "edit", Color: panel.Gray, URL: "/admin/users/{id}/edit"},
			{Name: "delete", Color: panel.Danger, RequiresConfirmation: true, Modal: deleteModal("Delete this user?")},
		},
		BulkActions: []panel.Action{
			{Name: "export", Icon: "download", URL: "/admin/users/actions/export/download", Download: true},
			{Name: "delete", Label: "Delete selected", Color: panel.Danger, RequiresConfirmation: true, Modal: deleteModal("Delete the selected users?")},
		},
		PerPageOptions: []int{5, 10, 25},
		EmptyState:     &panel.EmptyState{Heading: "No users match", Description: "Try another name, or clear the filters."},
		RecordURL:      "/admin/users/{id}",
	}
}

// IndexPage is GET /admin/users.
func IndexPage(all []User, query panel.Query) panel.IndexPage {
	q := query.
		AllowSort([]string{"name", "role", "joined"}, "joined", panel.Desc).
		AllowPerPage([]int{5, 10, 25}).
		AllowFilters([]string{"role", "status"})

	// In a real handler this is a database query with WHERE, ORDER BY, LIMIT and OFFSET.
	needle := strings.ToLower(q.Search)
	rows := []User{}
	for _, u := range all {
		if needle != "" && !strings.Contains(strings.ToLower(u.Name), needle) && !strings.Contains(u.Email, needle) {
			continue
		}
		if r := q.Filter("role"); r != "" && u.Role != r {
			continue
		}
		if s := q.Filter("status"); s != "" && u.Status != s {
			continue
		}
		rows = append(rows, u)
	}
	key := func(u User) string {
		switch q.Sort {
		case "name":
			return u.Name
		case "role":
			return u.Role
		}
		return u.JoinedAt
	}
	sort.SliceStable(rows, func(i, j int) bool { return key(rows[i]) < key(rows[j]) })
	if q.Direction == panel.Desc {
		for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
			rows[i], rows[j] = rows[j], rows[i]
		}
	}
	data := make([]map[string]any, 0, len(rows))
	for _, u := range rows {
		row := map[string]any{
			"id": u.ID, "name": u.Name, "email": u.Email, "role": u.Role, "status": u.Status,
			"verified": u.Verified, "last_active": u.LastActive, "joined": FmtDate(u.JoinedAt),
		}
		// A red line beside the rows the "Needs a look" chip counts.
		if u.Status == "Suspended" {
			row["_tone"] = panel.Danger
		}
		data = append(data, row)
	}
	records := panel.RecordsFromRows(data, q.Page, q.PerPage)

	count := func(s string) int {
		n := 0
		for _, u := range all {
			if u.Status == s {
				n++
			}
		}
		return n
	}
	page := panel.PageMeta{
		Title:       "Users",
		Subtitle:    "Everyone who can sign in to this panel",
		Breadcrumbs: []panel.Breadcrumb{panel.Current("Users")},
		HeaderActions: []panel.Action{
			{Name: "invite", Label: "Invite users", Color: panel.Gray, Icon: "mail", Modal: &panel.Modal{
				Heading:     "Invite people",
				Description: "Each person gets an email with a link to set a password.",
				Form: panel.FormFields(
					panel.Field{Name: "emails", Label: "Email addresses", Type: panel.FieldTags, Required: true, Placeholder: "name@company.com, then Enter"},
					panel.Field{Name: "role", Type: panel.FieldSelect, Required: true, Options: roleOptions()},
				),
				SubmitLabel: "Send invites",
			}},
			{Name: "create", Label: "New user", Color: panel.Primary, Icon: "plus", URL: "/admin/users/create"},
		},
	}
	// Counted over all users, not only the ones the search and filters left.
	table := Table()
	table.Attention = panel.Counted(suspendedItem(count("Suspended")))
	p := panel.NewIndexPage(Resource(), page, table, q, records)
	p.Widgets = []panel.Widget{
		{Label: "Total users", Value: strconv.Itoa(len(all)), Description: "Can sign in or are invited", Color: panel.Primary, Icon: "users"},
		{Label: "Active", Value: strconv.Itoa(count("Active")), Description: "Signed in at least once", Color: panel.Success, Icon: "activity"},
		{Label: "Invited", Value: strconv.Itoa(count("Invited")), Description: "Waiting to accept", Color: panel.Warning, Icon: "mail"},
		{Label: "Suspended", Value: strconv.Itoa(count("Suspended")), Description: "Can’t sign in until reactivated", Color: panel.Danger, Icon: "ban"},
	}
	return p
}

// suspendedItem is the "Needs a look" item for suspended users. panel.Counted drops it when n is 0.
func suspendedItem(n int) panel.AttentionItem {
	return panel.AttentionItem{Filter: "status", Value: "Suspended", Label: "Suspended", Count: n, Color: panel.Danger}
}

func Form(op panel.Operation, cancelURL string, method panel.Method, action string) panel.Form {
	password := panel.Field{Name: "password", Type: panel.FieldPassword, Required: true, HelperText: "At least 8 characters"}
	submit := "Create user"
	if op == panel.Edit {
		password = panel.Field{Name: "password", Label: "New password", Type: panel.FieldPassword, HelperText: "Leave empty to keep the current password"}
		submit = "Save changes"
	}
	access := []panel.Field{
		{Name: "role", Type: panel.FieldSelect, Required: true, Options: roleOptions()},
		{Name: "status", Type: panel.FieldRadio, Options: panel.Options("Active", "Suspended")},
		{Name: "manager_id", Label: "Manager", Type: panel.FieldSelect, OptionsURL: "/admin/users/options?field=manager_id"},
	}
	if op == panel.Create {
		access = append(access, panel.Field{Name: "welcome", Label: "Send welcome email", Type: panel.FieldToggle, HelperText: "They get a link to set a password"})
	}
	return panel.Form{
		Columns: 3,
		Sections: []panel.Section{
			{Heading: "Account", Description: "Who this is and how they sign in", Columns: 2, ColumnSpan: 2, Fields: []panel.Field{
				{Name: "name", Label: "Full name", Required: true},
				{Name: "email", Type: panel.FieldEmail, Required: true},
				password,
				{Name: "phone", Type: panel.FieldTel, Placeholder: "0812 3456 7890"},
			}},
			{Heading: "Access", Columns: 1, ColumnSpan: 1, Fields: access},
			{Heading: "Profile", Description: "Shown on their profile page", Columns: 2, ColumnSpan: 2, Fields: []panel.Field{
				{Name: "bio", Type: panel.FieldTextarea, Rows: 3, MaxLength: 200, ColumnSpan: panel.Full},
				{Name: "skills", Type: panel.FieldTags, Placeholder: "Type, then press Enter"},
				{Name: "timezone", Label: "Time zone", Type: panel.FieldSelect, Options: panel.Options("Asia/Jakarta", "Asia/Makassar", "Asia/Jayapura")},
			}},
			{Heading: "Photo", Columns: 1, ColumnSpan: 1, Fields: []panel.Field{
				{Name: "avatar", Type: panel.FieldFile, Accept: "image/png, image/jpeg", HelperText: "PNG or JPG, up to 2 MB"},
				{Name: "documents", Type: panel.FieldFile, Multiple: true, Accept: "application/pdf", MaxFiles: 5, MaxSize: 5120},
			}},
		},
		Action:      action,
		Method:      method,
		SubmitLabel: submit,
		CancelLabel: "Cancel",
		CancelURL:   cancelURL,
	}
}

func deleteAction(r panel.Resource, u User) panel.Action {
	return panel.Action{Name: "delete", Color: panel.Danger, Icon: "trash", URL: r.ViewURL(u.ID), Method: panel.MethodDelete, RequiresConfirmation: true, Modal: deleteModal("Delete this user?")}
}

// CreatePage is GET /admin/users/create.
func CreatePage() panel.FormPage {
	return panel.FormPage{
		Operation: panel.Create,
		Resource:  Resource(),
		Page: panel.PageMeta{Title: "Create user", Subtitle: "They can sign in once you save",
			Breadcrumbs: []panel.Breadcrumb{panel.Crumb("Users", "/admin/users"), panel.Current("Create")}},
		Form: Form(panel.Create, "/admin/users", panel.MethodPost, "/admin/users"),
		Values: map[string]any{
			"name": "", "email": "", "password": "", "phone": "", "role": "", "status": "Active", "manager_id": nil,
			"welcome": true, "bio": "", "skills": []string{}, "timezone": "Asia/Jakarta", "documents": []string{},
		},
	}
}

// DashboardPage is GET /admin.
func DashboardPage(all []User) panel.DashboardPage {
	active, suspended := 0, 0
	for _, u := range all {
		switch u.Status {
		case "Active":
			active++
		case "Suspended":
			suspended++
		}
	}
	byJoin := append([]User(nil), all...)
	sort.SliceStable(byJoin, func(i, j int) bool { return byJoin[i].JoinedAt > byJoin[j].JoinedAt })
	newest := []map[string]any{}
	for _, u := range byJoin[:3] {
		newest = append(newest, map[string]any{
			"id": u.ID, "avatar": fmt.Sprintf("/storage/avatars/%d.jpg", u.ID), "name": u.Name, "role": u.Role, "joined": u.JoinedAt,
		})
	}
	return panel.DashboardPage{
		Page: panel.PageMeta{Title: "Dashboard"},
		Widgets: []any{
			panel.Widget{Label: "Total users", Value: strconv.Itoa(len(all)), Icon: "users"},
			panel.Widget{Label: "Active", Value: strconv.Itoa(active), Icon: "activity"},
			panel.AttentionWidget{Heading: "Needs a look", Items: panel.AttentionEntries("Users", "/admin/users", panel.Counted(suspendedItem(suspended)))},
			panel.ChartWidget{
				Heading: "Sign-ins", Description: "This week", Chart: panel.ChartBar,
				Labels: []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"},
				Datasets: []panel.Dataset{
					{Label: "Sign-ins", Data: []float64{12, 19, 8, 15, 22, 4, 6}, Color: panel.Primary},
					{Label: "Failed", Data: []float64{1, 0, 2, 0, 3, 0, 0}, Color: panel.Danger},
				},
			},
			panel.ChartWidget{
				Heading: "Revenue", Chart: panel.ChartLine,
				Labels:   []string{"Jul", "Aug", "Sep", "Oct", "Nov", "Dec"},
				Datasets: []panel.Dataset{{Label: "Revenue", Data: []float64{1_250_000.5, 980_000, 1_430_000, 1_610_000, 1_520_000, 1_890_000}}},
				Format:   &panel.Format{Type: panel.FormatMoney, Currency: "IDR", Decimals: panel.Decimals(0)},
			},
			panel.TableWidget{
				Heading: "Newest users",
				Columns: []panel.Column{
					{Name: "avatar", Label: "Photo", Type: panel.ColumnImage},
					{Name: "name"},
					{Name: "role", Type: panel.ColumnBadge, Colors: map[string]panel.Color{"Admin": panel.Primary}},
					{Name: "joined", Format: &panel.Format{Type: panel.FormatDate}},
				},
				Rows:       newest,
				RecordURL:  "/admin/users/{id}",
				EmptyText:  "No users yet",
				Actions:    []panel.Action{{Name: "all", Label: "All users", Color: panel.Gray, URL: "/admin/users"}},
				ColumnSpan: panel.Full,
			},
		},
	}
}

// LoginPage is GET /admin/login.
func LoginPage() panel.LoginPage {
	return panel.LoginPage{
		Heading:     "Sign in",
		Description: "Use your admin account.",
		Form: panel.Form{
			Sections: []panel.Section{{Fields: []panel.Field{
				{Name: "email", Label: "Email", Type: panel.FieldEmail, Required: true},
				{Name: "password", Label: "Password", Type: panel.FieldPassword, Required: true},
				{Name: "remember", Label: "Remember me", Type: panel.FieldToggle},
			}}},
			Action:      "/admin/login",
			Method:      panel.MethodPost,
			SubmitLabel: "Sign in",
		},
		Values: map[string]any{"email": "", "password": "", "remember": false},
	}
}

// EditPage is GET /admin/users/{id}/edit.
func EditPage(u User) panel.FormPage {
	r := Resource()
	status := "Active"
	if u.Status == "Suspended" {
		status = "Suspended"
	}
	view := r.ViewURL(u.ID)
	return panel.FormPage{
		Operation: panel.Edit,
		Resource:  r,
		Page: panel.PageMeta{
			Title:       "Edit " + u.Name,
			Subtitle:    u.Email,
			Breadcrumbs: []panel.Breadcrumb{panel.Crumb("Users", "/admin/users"), panel.Crumb(u.Name, view), panel.Current("Edit")},
			HeaderActions: []panel.Action{
				{Name: "view", Color: panel.Gray, Icon: "eye", URL: view},
				deleteAction(r, u),
			},
		},
		Form: Form(panel.Edit, view, panel.MethodPut, view),
		Values: map[string]any{
			"name": u.Name, "email": u.Email, "password": "", "phone": "", "role": u.Role, "status": status, "manager_id": 6,
			"bio": u.Bio, "skills": u.Skills, "timezone": "Asia/Jakarta",
			"documents": []string{fmt.Sprintf("/storage/users/%d/contract.pdf", u.ID)},
		},
	}
}

// ViewPage is GET /admin/users/{id}.
func ViewPage(u User) panel.ViewPage {
	r := Resource()
	var statusAction panel.Action
	if u.Status == "Suspended" {
		statusAction = panel.Action{Name: "reactivate", Color: panel.Success, Icon: "check", URL: fmt.Sprintf("/admin/users/%d/reactivate", u.ID), Method: panel.MethodPost, RequiresConfirmation: true,
			Modal: &panel.Modal{Heading: "Reactivate " + u.Name + "?", Description: "They can sign in again right away.", SubmitLabel: "Reactivate"}}
	} else {
		statusAction = panel.Action{Name: "suspend", Color: panel.Warning, Icon: "ban", URL: fmt.Sprintf("/admin/users/%d/suspend", u.ID), Method: panel.MethodPost,
			Modal: &panel.Modal{
				Heading:     "Suspend " + u.Name + "?",
				Description: "They are signed out and can’t sign in until you reactivate them.",
				Form:        panel.FormFields(panel.Field{Name: "reason", Type: panel.FieldSelect, Required: true, Options: panel.Options("Policy violation", "Requested by the user", "Unpaid invoice")}),
				SubmitLabel: "Suspend",
				SubmitColor: panel.Warning,
			}}
	}
	page := panel.PageMeta{
		Title:       u.Name,
		Subtitle:    u.Email,
		Breadcrumbs: []panel.Breadcrumb{panel.Crumb("Users", "/admin/users"), panel.Current(u.Name)},
		HeaderActions: []panel.Action{
			{Name: "edit", Color: panel.Primary, Icon: "pencil", URL: r.EditURL(u.ID)},
			statusAction,
			deleteAction(r, u),
		},
	}
	infolist := panel.Infolist{
		Columns: 3,
		Sections: []panel.InfoSection{
			{Columns: 2, ColumnSpan: 1, Align: panel.AlignCenter, Entries: []panel.Entry{
				{Name: "name", Type: panel.EntryAvatar, ColumnSpan: panel.Full},
				{Name: "name", HiddenLabel: true, Size: "lg", ColumnSpan: panel.Full},
				{Name: "role", Type: panel.EntryBadge, HiddenLabel: true, ColumnSpan: panel.Full, Colors: roleColors},
				{Name: "signins", Label: "Sign-ins, 30 days", Type: panel.EntryStat, Color: panel.Primary, Icon: "login"},
				{Name: "edits", Label: "Records edited", Type: panel.EntryStat, Color: panel.Info, Icon: "pencil"},
			}},
			{Heading: "Details", Columns: 2, ColumnSpan: 2, Entries: []panel.Entry{
				{Name: "email"},
				{Name: "phone", Placeholder: "Not added"},
				{Name: "status", Type: panel.EntryBadge, Colors: statusColors},
				{Name: "verified", Label: "Email", Type: panel.EntryBoolean, TrueLabel: "Verified", FalseLabel: "Not verified"},
				{Name: "timezone", Label: "Time zone"},
				{Name: "joined"},
				{Name: "skills", Type: panel.EntryTags, ColumnSpan: panel.Full},
				{Name: "bio", Placeholder: "No bio yet", ColumnSpan: panel.Full},
			}},
			{Heading: "Access", Description: "What the " + u.Role + " role allows", Columns: 1, ColumnSpan: 1, Entries: []panel.Entry{
				{Name: "access", Type: panel.EntryKeyValue, HiddenLabel: true, KeyLabel: "Area", ValueLabel: "Access",
					Colors: map[string]panel.Color{"Full access": panel.Success, "Can edit": panel.Primary, "View only": panel.Info, "No access": panel.Gray}},
			}},
			{Heading: "Recent activity", Columns: 1, ColumnSpan: 2, Entries: []panel.Entry{
				{Name: "activity", Type: panel.EntryRepeatable, HiddenLabel: true},
			}},
		},
	}

	levels := map[string][]string{
		"Admin":  {"Full access", "Full access", "Full access", "Full access"},
		"Editor": {"View only", "View only", "Can edit", "No access"},
	}[u.Role]
	if levels == nil {
		levels = []string{"View only", "No access", "View only", "No access"}
	}
	access := []map[string]any{}
	for i, k := range []string{"Dashboards", "Users", "Invoices", "Settings"} {
		access = append(access, map[string]any{"key": k, "value": levels[i]})
	}
	activity := []map[string]any{
		{"title": "Published a job posting", "description": "Junior Web Developer", "meta": "Today, 10:24", "color": "primary"},
		{"title": "Edited an invoice", "description": "INV-0412 for PT Contoh Teknologi", "meta": "Yesterday, 16:05", "color": "info"},
		{"title": "Signed in", "description": "Chrome on Windows, Jakarta", "meta": "28 Nov, 08:58", "color": "success"},
	}
	if u.Status == "Invited" {
		activity = []map[string]any{{"title": "Invitation sent", "description": "By Rina Wulandari, expires in 7 days", "meta": FmtDate(u.JoinedAt), "color": "warning"}}
	}
	record := map[string]any{
		"id": u.ID, "name": u.Name, "email": u.Email, "phone": "", "role": u.Role, "status": u.Status,
		"verified": u.Verified, "timezone": "Asia/Jakarta", "joined": FmtDate(u.JoinedAt), "skills": u.Skills,
		"bio": u.Bio, "signins": strconv.Itoa(u.Signins), "edits": Thousands(u.Edits), "access": access, "activity": activity,
	}
	return panel.ViewPage{Resource: r, Page: page, Infolist: infolist, Record: record}
}

// Panel is the shared prop "panel", normally built in your Inertia middleware.
func Panel(userCount int) panel.Panel {
	return panel.Panel{
		Brand:        panel.Brand{Name: "Panel"},
		DarkMode:     true,
		PrimaryColor: "#0f766e",
		Navigation: []panel.NavGroup{
			{Group: "Dashboards", Items: []panel.NavItem{
				{Label: "eCommerce", URL: "/admin", Icon: "home"},
				{Label: "CRM", URL: "/admin/crm", Icon: "chart"},
				{Label: "Logistics", URL: "/admin/logistics", Icon: "truck"},
				{Label: "Academy", URL: "/admin/academy", Icon: "book"},
			}},
			{Group: "Apps and pages", Items: []panel.NavItem{
				{Label: "Users", URL: "/admin/users", Icon: "users", Badge: strconv.Itoa(userCount), Active: true},
				{Label: "Roles", URL: "/admin/roles", Icon: "shield"},
				{Label: "Invoices", URL: "/admin/invoices", Icon: "receipt"},
				{Label: "Settings", URL: "/admin/settings", Icon: "settings"},
			}},
		},
		UserMenu: []panel.MenuItem{
			{Label: "My profile", URL: "/admin/profile", Icon: "user"},
			{Label: "Settings", URL: "/admin/settings", Icon: "settings"},
			{Label: "Sign out", URL: "/logout", Icon: "logout", Method: panel.MethodPost, Color: panel.Danger},
		},
	}
}

// Shared is what your Inertia middleware shares with every page.
func Shared(userCount int) map[string]any {
	return map[string]any{
		"panel":  Panel(userCount),
		"auth":   map[string]any{"user": map[string]any{"id": 1, "name": "Admin User", "email": "admin@contoh.id"}},
		"errors": map[string]any{},
	}
}
