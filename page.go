package panel

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Resource names the resource a page belongs to, and its URLs.
type Resource struct {
	Name        string       `json:"name"`
	Label       string       `json:"label"`
	PluralLabel string       `json:"pluralLabel"`
	URLs        ResourceURLs `json:"urls"`
}

// ResourceURLs: "{id}" in View and Edit, and "{action}" in Actions, are replaced by the template.
type ResourceURLs struct {
	Index  string `json:"index"`
	Create string `json:"create,omitempty"`
	View   string `json:"view,omitempty"`
	Edit   string `json:"edit,omitempty"`
	// Actions is the endpoint (POST) for actions without their own URL.
	// Body: {"action": "delete", "ids": [...], "data": {...}}. One fixed URL, so it never
	// overlaps with routes such as base/{id}/suspend.
	Actions string `json:"actions,omitempty"`
}

// NewResource uses the conventional URLs under base, for example "/admin/users":
// base, base/create, base/{id}, base/{id}/edit, base/actions.
func NewResource(name, label, pluralLabel, base string) Resource {
	return Resource{
		Name: name, Label: label, PluralLabel: pluralLabel,
		URLs: ResourceURLs{
			Index:   base,
			Create:  base + "/create",
			View:    base + "/{id}",
			Edit:    base + "/{id}/edit",
			Actions: base + "/actions",
		},
	}
}

// ViewURL is the view URL of one record.
func (r Resource) ViewURL(id any) string {
	return strings.ReplaceAll(r.URLs.View, "{id}", pathSegment(fmt.Sprint(id)))
}

// EditURL is the edit URL of one record.
func (r Resource) EditURL(id any) string {
	return strings.ReplaceAll(r.URLs.Edit, "{id}", pathSegment(fmt.Sprint(id)))
}

// pathSegment escapes a key as one segment of a URL, as the Rust crate's encode_uri_component does:
// letters, digits and -_.~ stay, every other byte is %XX. So "KAOS/M" stays one segment: "KAOS%2FM".
func pathSegment(key string) string {
	var b strings.Builder
	for _, c := range []byte(key) {
		if ('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z') || ('0' <= c && c <= '9') || strings.IndexByte("-_.~", c) >= 0 {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

type Breadcrumb struct {
	Label string `json:"label"`
	URL   string `json:"url,omitempty"`
}

// Crumb is a breadcrumb that links somewhere. Current is the last one, without a link.
func Crumb(label, url string) Breadcrumb { return Breadcrumb{Label: label, URL: url} }
func Current(label string) Breadcrumb    { return Breadcrumb{Label: label} }

// PageMeta is the title, breadcrumbs and header buttons of a page. Serialized as "page".
type PageMeta struct {
	Title         string       `json:"title"`
	Subtitle      string       `json:"subtitle,omitempty"`
	Breadcrumbs   []Breadcrumb `json:"breadcrumbs,omitempty"`
	HeaderActions []Action     `json:"headerActions,omitempty"`
}

// Widget is a stat card shown above the table. Type defaults to "stat".
type Widget struct {
	Type        string  `json:"type"`
	Label       string  `json:"label"`
	Value       string  `json:"value"`
	Description string  `json:"description,omitempty"`
	Color       Color   `json:"color,omitempty"`
	Icon        string  `json:"icon,omitempty"`
	Format      *Format `json:"format,omitempty"`
}

func (w Widget) MarshalJSON() ([]byte, error) {
	type alias Widget
	if w.Type == "" {
		w.Type = "stat"
	}
	return json.Marshal(alias(w))
}

// ChartWidget is a bar or line chart on the dashboard: one or more series over the same labels.
type ChartWidget struct {
	Heading     string    `json:"heading"`
	Description string    `json:"description,omitempty"`
	Chart       ChartType `json:"chart"`
	Labels      []string  `json:"labels"`
	Datasets    []Dataset `json:"datasets"`
	// Format says how values are written on the axis and in the tooltips.
	Format *Format `json:"format,omitempty"`
	// ColumnSpan is Full for the whole width; by default a chart takes half of it on wide screens.
	ColumnSpan any `json:"columnSpan,omitempty"`
}

type ChartType string

const (
	ChartBar  ChartType = "bar"
	ChartLine ChartType = "line"
)

// Dataset is one series of a chart, with a value for each label.
type Dataset struct {
	Label string    `json:"label"`
	Data  []float64 `json:"data"`
	Color Color     `json:"color,omitempty"`
}

// MarshalJSON sends a missing Data as empty, never null.
func (d Dataset) MarshalJSON() ([]byte, error) {
	type alias Dataset
	if d.Data == nil {
		d.Data = []float64{}
	}
	return json.Marshal(alias(d))
}

func (w ChartWidget) MarshalJSON() ([]byte, error) {
	type alias ChartWidget
	if w.Labels == nil {
		w.Labels = []string{}
	}
	if w.Datasets == nil {
		w.Datasets = []Dataset{}
	}
	return json.Marshal(struct {
		Type string `json:"type"`
		alias
	}{"chart", alias(w)})
}

// TableWidget is a short list of records on the dashboard, such as the latest orders.
type TableWidget struct {
	Heading     string           `json:"heading"`
	Description string           `json:"description,omitempty"`
	Columns     []Column         `json:"columns"`
	Rows        []map[string]any `json:"rows"`
	// RecordURL is the page opened from a row; "{id}" is replaced per row.
	RecordURL string `json:"recordUrl,omitempty"`
	// EmptyText is shown instead of the table when there are no rows.
	EmptyText string `json:"emptyText,omitempty"`
	// Actions are buttons beside the heading, such as a link to the full list.
	Actions    []Action `json:"actions,omitempty"`
	ColumnSpan any      `json:"columnSpan,omitempty"`
}

func (w TableWidget) MarshalJSON() ([]byte, error) {
	type alias TableWidget
	if w.Columns == nil {
		w.Columns = []Column{}
	}
	if w.Rows == nil {
		w.Rows = []map[string]any{}
	}
	return json.Marshal(struct {
		Type string `json:"type"`
		alias
	}{"table", alias(w)})
}

// AttentionEntry is one line of the dashboard's "Needs a look" card: an attention item, the
// resource's plural label and its list with the filter applied.
type AttentionEntry struct {
	Resource string `json:"resource"`
	URL      string `json:"url"`
	AttentionItem
}

// AttentionEntries turns a resource's attention items into lines of the dashboard's card, each
// linking to the resource's list at base with the item's filter applied.
func AttentionEntries(resource, base string, items []AttentionItem) []AttentionEntry {
	entries := make([]AttentionEntry, 0, len(items))
	for _, item := range items {
		entries = append(entries, AttentionEntry{Resource: resource, URL: FilteredURL(base, item.Filter, item.Value), AttentionItem: item})
	}
	return entries
}

// AttentionWidget is "Needs a look" on the dashboard: the attention items of every resource in
// one card. No items shows "All clear". Stats next to it share its row.
type AttentionWidget struct {
	Heading string           `json:"heading"`
	Items   []AttentionEntry `json:"items"`
}

func (w AttentionWidget) MarshalJSON() ([]byte, error) {
	type alias AttentionWidget
	if w.Items == nil {
		w.Items = []AttentionEntry{}
	}
	return json.Marshal(struct {
		Type string `json:"type"`
		alias
	}{"attention", alias(w)})
}

// DashboardPage holds the props for admin/dashboard, the panel's home page: its title, then the
// widgets: Widget (a stat), ChartWidget, TableWidget or AttentionWidget. Stats next to each other
// share a row.
type DashboardPage struct {
	Page    PageMeta `json:"page"`
	Widgets []any    `json:"widgets,omitempty"`
}

func (DashboardPage) Component() string { return "admin/dashboard" }

// PageInfo holds the pagination numbers in "records.meta".
type PageInfo struct {
	Total    int `json:"total"`
	From     int `json:"from"`
	To       int `json:"to"`
	Page     int `json:"page"`
	LastPage int `json:"lastPage"`
	PerPage  int `json:"perPage"`
}

// NewPageInfo works out From, To and LastPage. A page past the end is clamped to the last one.
func NewPageInfo(total, page, perPage int) PageInfo {
	if perPage < 1 {
		perPage = 1
	}
	last := (total + perPage - 1) / perPage
	if last < 1 {
		last = 1
	}
	if page < 1 {
		page = 1
	}
	if page > last {
		page = last
	}
	from := 0
	if total > 0 {
		from = (page-1)*perPage + 1
	}
	to := page * perPage
	if to > total {
		to = total
	}
	return PageInfo{Total: total, From: from, To: to, Page: page, LastPage: last, PerPage: perPage}
}

// Offset for a database query (OFFSET).
func (p PageInfo) Offset() int { return (p.Page - 1) * p.PerPage }

// Records holds the rows of the current page plus pagination numbers.
type Records struct {
	Data []map[string]any `json:"data"`
	Meta PageInfo         `json:"meta"`
}

func (r Records) MarshalJSON() ([]byte, error) {
	type alias Records
	if r.Data == nil {
		r.Data = []map[string]any{}
	}
	return json.Marshal(alias(r))
}

// RecordsFromRows paginates rows that are already in memory, filtered and sorted.
func RecordsFromRows(rows []map[string]any, page, perPage int) Records {
	meta := NewPageInfo(len(rows), page, perPage)
	start := meta.Offset()
	end := start + meta.PerPage
	if start > len(rows) {
		start = len(rows)
	}
	if end > len(rows) {
		end = len(rows)
	}
	return Records{Data: rows[start:end], Meta: meta}
}

// IndexPage holds the props for admin/resources/index.
type IndexPage struct {
	Resource Resource `json:"resource"`
	Page     PageMeta `json:"page"`
	Widgets  []Widget `json:"widgets,omitempty"`
	Table    Table    `json:"table"`
	Query    Query    `json:"query"`
	Records  Records  `json:"records"`
}

// NewIndexPage copies the final page and page size from records into the query.
func NewIndexPage(resource Resource, page PageMeta, table Table, query Query, records Records) IndexPage {
	query.Page = records.Meta.Page
	query.PerPage = records.Meta.PerPage
	return IndexPage{Resource: resource, Page: page, Table: table, Query: query, Records: records}
}

func (IndexPage) Component() string { return "admin/resources/index" }

type Operation int

const (
	Create Operation = iota
	Edit
)

// FormPage holds the props for admin/resources/create and admin/resources/edit.
// Validation errors travel separately, in Inertia's shared "errors" prop.
type FormPage struct {
	Operation Operation      `json:"-"`
	Resource  Resource       `json:"resource"`
	Page      PageMeta       `json:"page"`
	Form      Form           `json:"form"`
	Values    map[string]any `json:"values"`
}

func (p FormPage) Component() string {
	if p.Operation == Edit {
		return "admin/resources/edit"
	}
	return "admin/resources/create"
}

func (p FormPage) MarshalJSON() ([]byte, error) {
	type alias FormPage
	if p.Values == nil {
		p.Values = map[string]any{}
	}
	return json.Marshal(alias(p))
}

// ViewPage holds the props for admin/resources/view.
type ViewPage struct {
	Resource Resource       `json:"resource"`
	Page     PageMeta       `json:"page"`
	Infolist Infolist       `json:"infolist"`
	Record   map[string]any `json:"record"`
}

// MarshalJSON sends a missing Record as empty, never null.
func (p ViewPage) MarshalJSON() ([]byte, error) {
	type alias ViewPage
	if p.Record == nil {
		p.Record = map[string]any{}
	}
	return json.Marshal(alias(p))
}

func (ViewPage) Component() string { return "admin/resources/view" }

// LoginPage holds the props for admin/auth/login: a form in a card under the panel's brand,
// without the sidebar. The brand comes from the shared "panel" prop, and errors from "errors".
type LoginPage struct {
	Heading     string         `json:"heading"`
	Description string         `json:"description,omitempty"`
	Form        Form           `json:"form"`
	Values      map[string]any `json:"values"`
}

func (LoginPage) Component() string { return "admin/auth/login" }

func (p LoginPage) MarshalJSON() ([]byte, error) {
	type alias LoginPage
	if p.Values == nil {
		p.Values = map[string]any{}
	}
	return json.Marshal(alias(p))
}
