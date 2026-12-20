# Memasang di Laravel Go

Panduan ini mengikuti dokumentasi resmi Laravel Go (beta, Desember 2026): handler `func(r *web.Request) *web.Response`, `inertia.RenderPage`, `inertia.Middleware{Share: ...}`, `inertia.Flash`, `r.Validate[T]()`, `web.Back()`. Laravel Go butuh Go 1.27.

> **Belum dites di aplikasi Laravel Go sungguhan.** Modul `panel` sudah dites (JSON-nya sama persis dengan fixture) dan dipakai oleh server demo di `examples/devserver`, tapi kode penghubung di bawah ditulis dari dokumentasi. Bagian yang paling mungkin perlu disesuaikan ditandai **(cek)**.

## 1. Pasang modul

```bash
go get github.com/alfianm/inertia-panel-go
```

Kalau sedang mengubah modulnya sendiri, arahkan ke clone lokal dengan `replace`:

```bash
go mod edit -replace=github.com/alfianm/inertia-panel-go=../inertia-panel-go
```

Modul ini hanya memakai standard library.

## 2. Pasang halaman React

Sama dengan Laravel Rust, termasuk alasannya memakai tarball: lihat [laravel-rust.md bagian 2](https://github.com/alfianm/inertia-panel-rust/blob/main/docs/laravel-rust.md#2-pasang-halaman-react).

```bash
cd ../inertia-panel/react && npm install && npm run build && npm pack
cd -
npm install ../inertia-panel/react/inertia-panel-0.1.0.tgz
```

Kalau entry Inertia aplikasimu tidak punya `resolve` (halaman dicari otomatis oleh plugin `@inertiajs/vite`), menambahkan `resolve` mematikan pencarian otomatis itu, jadi `./pages` harus di-glob sendiri:

```tsx
// resources/js/app.tsx
import 'inertia-panel/style.css'
import { createInertiaApp, type ResolvedComponent } from '@inertiajs/react'
import { resolvePanelPage } from 'inertia-panel'

createInertiaApp({
  resolve: async (name) => {
    const panelPage = resolvePanelPage(name)
    if (panelPage) return panelPage

    const pages = import.meta.glob<{ default: ResolvedComponent }>('./pages/**/*.tsx')
    const page = pages[`./pages/${name}.tsx`]
    if (!page) throw new Error(`Page not found: ${name}`)
    return (await page()).default
  },
  // ...opsi lain tetap seperti semula
})
```

## 3. Shared props

```go
// bootstrap/app.go
m.Web.Append(inertia.Middleware{Share: share, ErrorPage: "Error"})
```

```go
// bootstrap/share.go
package bootstrap

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/admin"
)

func share(r *web.Request) (inertia.Props, error) {
	var user any
	// if u := ...; u != nil { user = map[string]any{"id": u.ID, "name": u.Name, "email": u.Email} } // (cek) user yang login

	return inertia.Props{
		"panel": admin.Panel(r.URL.Path),
		"auth":  map[string]any{"user": user},
	}, nil
}
```

```go
// admin/panel.go
package admin

import (
	"strings"

	panel "github.com/alfianm/inertia-panel-go"
)

// Panel adalah sidebar dan menu user. path dipakai untuk menandai menu aktif.
func Panel(path string) panel.Panel {
	item := func(label, url, icon string) panel.NavItem {
		return panel.NavItem{Label: label, URL: url, Icon: icon, Active: strings.HasPrefix(path, url)}
	}
	return panel.Panel{
		Brand:        panel.Brand{Name: "Admin"},
		Locale:       "id", // teks bawaan panel dalam bahasa Indonesia
		DarkMode:     true,
		PrimaryColor: "#1f3f73", // aksen tombol dan link; panel menyesuaikan kontrasnya sendiri
		Navigation: []panel.NavGroup{
			{Group: "Kelola", Items: []panel.NavItem{item("Users", "/admin/users", "users")}},
		},
		UserMenu: []panel.MenuItem{
			{Label: "Keluar", URL: "/logout", Icon: "logout", Method: panel.MethodPost, Color: panel.Danger},
		},
	}
}
```

## 4. Skema resource Users

Contoh lengkap ada di `examples/users/users.go`. Versi ringkas:

```go
// admin/users.go
package admin

import panel "github.com/alfianm/inertia-panel-go"

var Users = panel.NewResource("users", "User", "Users", "/admin/users")

func UsersTable() panel.Table {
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

func UserForm(op panel.Operation, method panel.Method, action, cancelURL string) panel.Form {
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
```

## 5. Handler

```go
// handlers/admin/users/users.go
package users

import (
	"encoding/json"
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"      // (cek) path impor validation
	"go.laravel.com/validation/rule" // (cek) path impor rule
	"go.laravel.com/web"

	panel "github.com/alfianm/inertia-panel-go"

	"app/admin"
)

// Index: GET /admin/users
func Index(r *web.Request) *web.Response {
	defaults := panel.NewQuery()
	defaults.Sort, defaults.Direction, defaults.PerPage = "created_at", panel.Desc, 10

	q := panel.QueryFromValues(r.URL.Query(), defaults).
		AllowSort([]string{"name", "role", "created_at"}, "created_at", panel.Desc).
		AllowPerPage([]int{10, 25, 50}).
		AllowFilters([]string{"role"})

	// Query database kamu: WHERE (q.Search, q.Filter("role")), ORDER BY (q.Sort, q.Direction),
	// LIMIT q.PerPage OFFSET (q.Page-1)*q.PerPage. Hasilnya: baris di halaman ini + total.
	var rows []map[string]any // {"id": ..., "name": ..., "email": ..., "role": ..., "created_at": time.Time (dikirim sebagai ISO)}
	var total int

	page := panel.NewIndexPage(
		admin.Users,
		panel.PageMeta{
			Title:         "Users",
			Breadcrumbs:   []panel.Breadcrumb{panel.Current("Users")},
			HeaderActions: []panel.Action{{Name: "create", Label: "User baru", Icon: "plus", URL: "/admin/users/create"}},
		},
		admin.UsersTable(),
		q,
		panel.Records{Data: rows, Meta: panel.NewPageInfo(total, q.Page, q.PerPage)},
	)
	return inertia.RenderPage(page)
}

// Create: GET /admin/users/create
func Create(r *web.Request) *web.Response {
	return inertia.RenderPage(panel.FormPage{
		Operation: panel.Create,
		Resource:  admin.Users,
		Page:      panel.PageMeta{Title: "User baru", Breadcrumbs: []panel.Breadcrumb{panel.Crumb("Users", "/admin/users"), panel.Current("Baru")}},
		Form:      admin.UserForm(panel.Create, panel.MethodPost, "/admin/users", "/admin/users"),
		Values:    map[string]any{"name": "", "email": "", "password": "", "role": ""},
	})
}

type StoreUser struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

func (f *StoreUser) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required),
		rule.Field(&f.Email, rule.Required),
		rule.Field(&f.Password, rule.Required),
		rule.Field(&f.Role, rule.Required, rule.In("Admin", "Editor", "Viewer")),
	)
}

// Store: POST /admin/users. Gagal validasi → redirect balik, error masuk ke props "errors".
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreUser]()
	if err != nil {
		return web.Fail(err)
	}
	var id int64 // simpan user dari form, misalnya dengan model.Create(r, &user)
	_ = form

	inertia.Flash(r, "toast", panel.Flash{Type: panel.FlashSuccess, Title: "User dibuat"})
	return web.RedirectRoute("admin.users.show", "user", id)
}

// Action: POST /admin/users/actions, body {"action", "ids", "data"} untuk action tanpa url.
func Action(r *web.Request) *web.Response {
	var in struct {
		Action string         `json:"action"`
		IDs    []int64        `json:"ids"`
		Data   map[string]any `json:"data"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return web.Fail(err)
	}
	switch in.Action {
	case "delete":
		// hapus in.IDs ...
		inertia.Flash(r, "toast", panel.Flash{Type: panel.FlashSuccess, Title: fmt.Sprintf("%d user dihapus", len(in.IDs))})
	}
	return web.Back()
}
```

`Show`, `Edit`, `Update` (PUT), dan `Destroy` (DELETE) mengikuti pola yang sama: `panel.ViewPage{...}` atau `panel.FormPage{Operation: panel.Edit, ...}` lalu `inertia.RenderPage`, `r.Validate[UpdateUser]()`, `web.RedirectRoute`/`web.Back`. Id dari route: `r.PathInt("user")`.

## 6. Route

```go
// routes/web.go
package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/admin/users"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Prefix("/admin").Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/users", users.Index)
		route.Get("/users/create", users.Create)
		route.Post("/users", users.Store)
		route.Post("/users/actions", users.Action)
		route.Get("/users/{user}", users.Show).Name("admin.users.show")
		route.Get("/users/{user}/edit", users.Edit)
		route.Put("/users/{user}", users.Update)
		route.Delete("/users/{user}", users.Destroy)
	})
}
```

## 7. Dashboard, select dengan pencarian, dan upload

Bagian ini belum dicoba di Laravel Go sungguhan; bentuk JSON-nya sama dengan yang dites di `contract/fixtures` dan dipakai server demo.

- **Dashboard**: render `panel.DashboardPage{Page: panel.PageMeta{Title: "Dashboard"}, Widgets: []any{...}}` dari handler `GET /admin`. Isi `Widgets` dengan `panel.Widget` (statistik), `panel.ChartWidget` (`Chart: panel.ChartBar` atau `panel.ChartLine`, `Labels`, `Datasets`), `panel.TableWidget` (`Columns`, `Rows`, `RecordURL`), dan `panel.AttentionWidget` (lihat di bawah). Contoh lengkapnya `users.DashboardPage` di `examples/users`.
- **Perlu dilihat**: di Go, angkanya dihitung sendiri oleh aplikasi. Modul ini hanya menyediakan bentuk JSON-nya; tidak ada penanda di `Filter` seperti di Rust.
  - Di index, isi `Table.Attention` dengan `panel.Counted(panel.AttentionItem{Filter: "status", Value: "Suspended", Label: "Suspended", Count: n, Color: panel.Danger})`. Hitung `n` atas semua record, bukan hanya hasil pencarian. `panel.Counted` membuang item dengan `Count` 0.
  - Pencarian, urutan, filter, dan pindah halaman dikirim React sebagai reload parsial dengan header `X-Inertia-Partial-Except: table.attention`. Kalau header itu ada, hitungan boleh dilewati, karena browser menyimpan chip yang sudah ada.
  - Tandai baris yang dihitung dengan `row["_tone"] = panel.Danger`.
  - Di Dasbor, tambahkan `panel.AttentionWidget{Heading: "Perlu dilihat", Items: panel.AttentionEntries("Users", "/admin/users", items)}`. `AttentionEntries` membuat link ke daftar yang sudah difilter lewat `panel.FilteredURL`, yang meng-encode nama filter dan nilainya. `Items` kosong tampil sebagai "Semua aman"; jangan kirim kartunya kalau user tidak boleh membuka satu pun resource yang bertanda.

  Contohnya ada di `examples/users`, dan bentuk JSON-nya di [contract.md](https://github.com/alfianm/inertia-panel/blob/main/docs/contract.md#index-table-query-records).
- **Select dengan pencarian**: isi `OptionsURL` pada field select, misalnya `"/admin/users/options?field=manager_id"`. Handler-nya menjawab JSON `[]panel.Option` untuk `?search=` (opsi yang cocok) dan `?value=` (opsi dari nilai tersimpan). Contohnya rute `GET /admin/users/options` di `examples/devserver`.
- **Upload**: field `FieldFile` di form ubah diisi URL file yang tersimpan. Form tidak mengirim field itu kalau file tidak diganti, dan mengirim `remove_<nama>: true` kalau file dihapus. Detailnya di [contract.md](https://github.com/alfianm/inertia-panel/blob/main/docs/contract.md#file).

## Mencoba tanpa Laravel Go

`examples/devserver` adalah backend Inertia kecil (standard library saja) yang memakai modul ini. Dari situ terlihat protokol lengkapnya: halaman HTML pertama, respons JSON untuk header `X-Inertia`, redirect 303, error validasi, dan flash `toast`. Cara menjalankannya ada di README repo ini.
