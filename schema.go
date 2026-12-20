package panel

import (
	"encoding/json"
	"fmt"
	"strings"
)

// ---------- Actions ----------

// Action is a button: in the page header, on a table row, or for selected rows.
//
//   - With URL and no Method (or MethodGet) it opens that page. "{id}" is replaced on table rows.
//   - With URL and another Method it sends the modal form data there.
//   - Without URL the template posts {"ids": [...], "data": {...}} to Resource.URLs.Actions.
//   - With RequiresConfirmation or a Modal, the template asks first.
//   - With Download, URL answers with a file: the template opens URL?ids=1,2 as a plain browser
//     request.
//
// Label defaults to LabelFromName(Name).
type Action struct {
	Name                 string `json:"name"`
	Label                string `json:"label"`
	Color                Color  `json:"color,omitempty"`
	Icon                 string `json:"icon,omitempty"`
	URL                  string `json:"url,omitempty"`
	Method               Method `json:"method,omitempty"`
	RequiresConfirmation bool   `json:"requiresConfirmation,omitempty"`
	Modal                *Modal `json:"modal,omitempty"`
	// Download: URL answers with a file; the template opens URL?ids=1,2 as a plain browser request.
	Download bool `json:"download,omitempty"`
}

func (a Action) MarshalJSON() ([]byte, error) {
	type alias Action
	if a.Label == "" {
		a.Label = LabelFromName(a.Name)
	}
	return json.Marshal(alias(a))
}

// Modal is the dialog an action opens before it runs. Form values arrive as "data".
type Modal struct {
	Heading     string `json:"heading"`
	Description string `json:"description,omitempty"`
	Form        *Form  `json:"form,omitempty"`
	SubmitLabel string `json:"submitLabel,omitempty"`
	SubmitColor Color  `json:"submitColor,omitempty"`
	// Values the form starts with, by field name, such as each field's default.
	Values map[string]any `json:"values,omitempty"`
}

// ---------- Table ----------

// Table is the list on admin/resources/index.
type Table struct {
	Heading           string      `json:"heading,omitempty"`
	Searchable        bool        `json:"searchable,omitempty"`
	SearchPlaceholder string      `json:"searchPlaceholder,omitempty"`
	Columns           []Column    `json:"columns"`
	Filters           []Filter    `json:"filters,omitempty"`
	RecordActions     []Action    `json:"recordActions,omitempty"`
	BulkActions       []Action    `json:"bulkActions,omitempty"`
	PerPageOptions    []int       `json:"perPageOptions,omitempty"`
	EmptyState        *EmptyState `json:"emptyState,omitempty"`
	// RecordURL is opened when the first column is clicked. "{id}" is replaced per row.
	RecordURL string `json:"recordUrl,omitempty"`
	// Attention is the "Needs a look" row: how many records sit under each filter option
	// worth a look. The app counts them itself.
	Attention []AttentionItem `json:"attention,omitempty"`
}

// MarshalJSON sends a missing Columns as empty, never null.
func (t Table) MarshalJSON() ([]byte, error) {
	type alias Table
	if t.Columns == nil {
		t.Columns = []Column{}
	}
	return json.Marshal(alias(t))
}

// AttentionItem is one chip in the "Needs a look" row: a filter option and how many records
// match it. Clicking it applies filters[Filter]=Value.
type AttentionItem struct {
	Filter string `json:"filter"`
	Value  string `json:"value"`
	Label  string `json:"label"`
	Count  int    `json:"count"`
	Color  Color  `json:"color"`
}

// Counted keeps the items that count at least one record, in order: an option nothing matches
// gets no chip.
func Counted(items ...AttentionItem) []AttentionItem {
	var counted []AttentionItem
	for _, item := range items {
		if item.Count > 0 {
			counted = append(counted, item)
		}
	}
	return counted
}

// FilteredURL is the list at base with one filter applied, such as
// "/admin/products?filters[stok]=habis". The filter name and value are percent-encoded.
func FilteredURL(base, filter, value string) string {
	return base + "?filters[" + encode(filter) + "]=" + encode(value)
}

// encode percent-encodes everything but the unreserved characters of a URL.
func encode(text string) string {
	var b strings.Builder
	for i := 0; i < len(text); i++ {
		c := text[i]
		if 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' || c == '-' || c == '_' || c == '.' || c == '~' {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

type EmptyState struct {
	Heading     string `json:"heading"`
	Description string `json:"description,omitempty"`
}

// ColumnType is one of the constants below, or the name of a component the app registered
// in React with registerColumn, for example ColumnType("money"). FieldType (registerField)
// and EntryType (registerEntry) work the same way. A custom type's settings go in Extra.
type ColumnType string

const (
	ColumnText    ColumnType = "text"
	ColumnBadge   ColumnType = "badge"
	ColumnBoolean ColumnType = "boolean"
	ColumnToggle  ColumnType = "toggle"
	ColumnImage   ColumnType = "image" // a thumbnail of the image at the URL in the row
)

// Column is one table column. Name is the key read from each row in Records.Data.
// Label defaults to LabelFromName(Name); Type defaults to ColumnText.
type Column struct {
	Name        string     `json:"name"`
	Label       string     `json:"label"`
	Type        ColumnType `json:"type"`
	Description string     `json:"description,omitempty"` // row key shown under the value
	Avatar      bool       `json:"avatar,omitempty"`
	// FallbackColor is, for an image column, the row key of a color shown when there's no image.
	FallbackColor   string `json:"fallbackColor,omitempty"`
	Sortable        bool   `json:"sortable,omitempty"`
	Toggleable      bool   `json:"toggleable,omitempty"`
	HiddenByDefault bool   `json:"hiddenByDefault,omitempty"`
	Align           Align  `json:"align,omitempty"`
	// Colors gives each value its color: a badge's color, or a text column's text color.
	Colors map[string]Color `json:"colors,omitempty"`
	// UpdateURL is the PATCH endpoint of a toggle column; "{id}" is replaced per row.
	UpdateURL string  `json:"updateUrl,omitempty"`
	Format    *Format `json:"format,omitempty"`
	// Extra holds settings for a custom column type, such as {"currency": "IDR"}.
	Extra map[string]any `json:"extra,omitempty"`
}

func (c Column) MarshalJSON() ([]byte, error) {
	type alias Column
	if c.Label == "" {
		c.Label = LabelFromName(c.Name)
	}
	if c.Type == "" {
		c.Type = ColumnText
	}
	return json.Marshal(alias(c))
}

// Filter is a select filter. The chosen value arrives as filters[<name>] in the query string.
type Filter struct {
	Name    string   `json:"name"`
	Label   string   `json:"label"`
	Type    string   `json:"type"`
	Options []Option `json:"options"`
}

func (f Filter) MarshalJSON() ([]byte, error) {
	type alias Filter
	if f.Label == "" {
		f.Label = LabelFromName(f.Name)
	}
	if f.Type == "" {
		f.Type = "select"
	}
	if f.Options == nil {
		f.Options = []Option{}
	}
	return json.Marshal(alias(f))
}

// ---------- Form ----------

// Form is used on admin/resources/create and edit, and inside action modals.
type Form struct {
	Columns     int       `json:"columns,omitempty"`
	Sections    []Section `json:"sections"`
	Action      string    `json:"action,omitempty"` // where the form is sent; not needed in a modal
	Method      Method    `json:"method,omitempty"`
	SubmitLabel string    `json:"submitLabel,omitempty"`
	CancelLabel string    `json:"cancelLabel,omitempty"`
	CancelURL   string    `json:"cancelUrl,omitempty"`
}

// MarshalJSON sends a missing Sections as empty, never null.
func (f Form) MarshalJSON() ([]byte, error) {
	type alias Form
	if f.Sections == nil {
		f.Sections = []Section{}
	}
	return json.Marshal(alias(f))
}

// FormFields is a form with one untitled section holding the fields.
func FormFields(fields ...Field) *Form {
	return &Form{Sections: []Section{{Fields: fields}}}
}

// Section groups fields. ColumnSpan is an int or Full.
type Section struct {
	Heading     string  `json:"heading,omitempty"`
	Description string  `json:"description,omitempty"`
	Columns     int     `json:"columns,omitempty"`
	ColumnSpan  any     `json:"columnSpan,omitempty"`
	Fields      []Field `json:"fields"`
}

// MarshalJSON sends a missing Fields as empty, never null.
func (s Section) MarshalJSON() ([]byte, error) {
	type alias Section
	if s.Fields == nil {
		s.Fields = []Field{}
	}
	return json.Marshal(alias(s))
}

type FieldType string

const (
	FieldText         FieldType = "text"
	FieldEmail        FieldType = "email"
	FieldPassword     FieldType = "password"
	FieldTel          FieldType = "tel"
	FieldNumber       FieldType = "number"
	FieldDate         FieldType = "date"
	FieldSelect       FieldType = "select"
	FieldRadio        FieldType = "radio"
	FieldToggle       FieldType = "toggle"
	FieldCheckboxList FieldType = "checkboxList"
	FieldTextarea     FieldType = "textarea"
	FieldTags         FieldType = "tags"
	FieldFile         FieldType = "file"
)

// Field is one input. Name is the key in "values" and in the submitted data.
// Label defaults to LabelFromName(Name); Type defaults to FieldText. ColumnSpan is an int or Full.
type Field struct {
	Name        string    `json:"name"`
	Label       string    `json:"label"`
	Type        FieldType `json:"type"`
	Required    bool      `json:"required,omitempty"`
	Placeholder string    `json:"placeholder,omitempty"`
	HelperText  string    `json:"helperText,omitempty"`
	Options     []Option  `json:"options,omitempty"`
	// Searchable selects filter their options as the user types.
	Searchable bool `json:"searchable,omitempty"`
	// OptionsURL makes a select ask for its options instead of sending them with the form:
	// GET {url}?search=kopi answers with the matching options as [{"value", "label"}], and
	// GET {url}?value=3 with the option of the current value. It implies Searchable.
	OptionsURL string `json:"optionsUrl,omitempty"`
	ColumnSpan any    `json:"columnSpan,omitempty"`
	MaxLength  int    `json:"maxLength,omitempty"`
	Rows       int    `json:"rows,omitempty"`
	Accept     string `json:"accept,omitempty"`
	Multiple   bool   `json:"multiple,omitempty"`
	// MaxFiles: a file field with Multiple holds at most this many files.
	MaxFiles int `json:"maxFiles,omitempty"`
	// MaxSize: the largest file, in kilobytes.
	MaxSize int `json:"maxSize,omitempty"`
	// Extra holds settings for a custom field type, such as {"currency": "IDR"}.
	Extra map[string]any `json:"extra,omitempty"`
}

func (f Field) MarshalJSON() ([]byte, error) {
	type alias Field
	if f.Label == "" {
		f.Label = LabelFromName(f.Name)
	}
	if f.Type == "" {
		f.Type = FieldText
	}
	if f.OptionsURL != "" {
		f.Searchable = true
	}
	return json.Marshal(alias(f))
}

// ---------- Infolist ----------

// Infolist is the read-only record layout on admin/resources/view.
type Infolist struct {
	Columns  int           `json:"columns,omitempty"`
	Sections []InfoSection `json:"sections"`
}

// MarshalJSON sends a missing Sections as empty, never null.
func (i Infolist) MarshalJSON() ([]byte, error) {
	type alias Infolist
	if i.Sections == nil {
		i.Sections = []InfoSection{}
	}
	return json.Marshal(alias(i))
}

// InfoSection groups entries. ColumnSpan is an int or Full.
type InfoSection struct {
	Heading     string  `json:"heading,omitempty"`
	Description string  `json:"description,omitempty"`
	Columns     int     `json:"columns,omitempty"`
	ColumnSpan  any     `json:"columnSpan,omitempty"`
	Align       Align   `json:"align,omitempty"`
	Entries     []Entry `json:"entries"`
}

// MarshalJSON sends a missing Entries as empty, never null.
func (s InfoSection) MarshalJSON() ([]byte, error) {
	type alias InfoSection
	if s.Entries == nil {
		s.Entries = []Entry{}
	}
	return json.Marshal(alias(s))
}

type EntryType string

const (
	EntryText       EntryType = "text"
	EntryBadge      EntryType = "badge"
	EntryBoolean    EntryType = "boolean"
	EntryTags       EntryType = "tags"
	EntryAvatar     EntryType = "avatar"
	EntryStat       EntryType = "stat"
	EntryKeyValue   EntryType = "keyValue"   // reads [{"key", "value"}]
	EntryRepeatable EntryType = "repeatable" // reads [{"title", "description", "meta", "color"}]
	EntryImage      EntryType = "image"      // the image at the URL in the record, or a gallery of a list
	EntryFiles      EntryType = "files"      // links to the files at the URL or list of URLs
)

// Entry is one value on the view page. Name is the key read from "record".
// Label defaults to LabelFromName(Name); Type defaults to EntryText. ColumnSpan is an int or Full.
type Entry struct {
	Name        string           `json:"name"`
	Label       string           `json:"label"`
	Type        EntryType        `json:"type"`
	HiddenLabel bool             `json:"hiddenLabel,omitempty"`
	Size        string           `json:"size,omitempty"` // "lg" for a large, bold value
	Colors      map[string]Color `json:"colors,omitempty"`
	Placeholder string           `json:"placeholder,omitempty"`
	// FallbackColor is, for an image entry, the record key of a color shown above the placeholder when there's no image.
	FallbackColor string  `json:"fallbackColor,omitempty"`
	ColumnSpan    any     `json:"columnSpan,omitempty"`
	Icon          string  `json:"icon,omitempty"`
	Color         Color   `json:"color,omitempty"`
	TrueLabel     string  `json:"trueLabel,omitempty"`
	FalseLabel    string  `json:"falseLabel,omitempty"`
	KeyLabel      string  `json:"keyLabel,omitempty"`
	ValueLabel    string  `json:"valueLabel,omitempty"`
	Format        *Format `json:"format,omitempty"`
	// Extra holds settings for a custom entry type, such as {"max": 100}.
	Extra map[string]any `json:"extra,omitempty"`
}

func (e Entry) MarshalJSON() ([]byte, error) {
	type alias Entry
	if e.Label == "" {
		e.Label = LabelFromName(e.Name)
	}
	if e.Type == "" {
		e.Type = EntryText
	}
	return json.Marshal(alias(e))
}
