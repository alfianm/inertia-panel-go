// Package panel builds the props for the Inertia Panel admin pages from Go.
//
// The React package renders four page components:
//
//	admin/resources/index   IndexPage
//	admin/resources/create  FormPage (Operation: Create)
//	admin/resources/edit    FormPage (Operation: Edit)
//	admin/resources/view    ViewPage
//
// Every page type has a Component() method and JSON tags, so it can be passed to an
// Inertia adapter that renders typed pages. With Laravel Go:
//
//	func Index(r *web.Request) *web.Response {
//	    page := users.IndexPage(r) // returns panel.IndexPage
//	    return inertia.RenderPage(page)
//	}
//
// The package only uses the standard library and has no dependency on a web framework.
package panel

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Color names the template knows. Each maps to a soft background and a strong text tone.
type Color string

const (
	Primary Color = "primary"
	Gray    Color = "gray"
	Info    Color = "info"
	Success Color = "success"
	Warning Color = "warning"
	Danger  Color = "danger"
)

// Method is the HTTP method of an action or a form.
type Method string

const (
	MethodGet    Method = "get"
	MethodPost   Method = "post"
	MethodPut    Method = "put"
	MethodPatch  Method = "patch"
	MethodDelete Method = "delete"
)

// Align is the horizontal alignment of a column or an infolist section.
type Align string

const (
	AlignStart  Align = "start"
	AlignCenter Align = "center"
	AlignEnd    Align = "end"
)

// Full makes a section, field or entry span the whole row. Use a plain int for a number of columns.
const Full = "full"

// Option is one choice in a select, radio, checkbox list or filter.
type Option struct {
	Value       string `json:"value"`
	Label       string `json:"label"`
	Description string `json:"description,omitempty"`
}

// Options turns plain values into options whose label is the value.
func Options(values ...string) []Option {
	out := make([]Option, 0, len(values))
	for _, v := range values {
		out = append(out, Option{Value: v, Label: v})
	}
	return out
}

// LabelFromName is the default label for a name: "created_at" becomes "Created at".
// The Rust crate uses the same rule, so both backends produce the same JSON.
func LabelFromName(name string) string {
	s := strings.TrimSpace(strings.Map(func(r rune) rune {
		if r == '_' || r == '-' || r == '.' {
			return ' '
		}
		return r
	}, name))
	if s == "" {
		return ""
	}
	r, size := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + s[size:]
}

// Format says how the browser writes a raw value, in the panel's locale. Send dates as ISO
// strings ("2026-12-05", or a timestamp such as "2026-12-05T08:30:00Z") and numbers as numbers,
// so sorting and filtering keep working on the real column.
type Format struct {
	Type     FormatType `json:"type"`
	Style    DateStyle  `json:"style,omitempty"`    // dates: short, medium (default) or long
	Currency string     `json:"currency,omitempty"` // money: ISO 4217 code such as "IDR"
	Decimals *int       `json:"decimals,omitempty"` // fixed digits after the decimal point; see Decimals
}

type FormatType string

const (
	FormatDate     FormatType = "date"     // a calendar date; a timestamp shows its date in the panel's time zone
	FormatDatetime FormatType = "datetime" // date and time, in the panel's time zone
	FormatNumber   FormatType = "number"   // 1.234.567,5
	FormatMoney    FormatType = "money"    // needs Currency
	FormatPercent  FormatType = "percent"  // 0.25 becomes 25%
)

type DateStyle string

const (
	DateShort  DateStyle = "short"
	DateMedium DateStyle = "medium"
	DateLong   DateStyle = "long"
)

// Decimals is a helper for Format.Decimals, which needs a pointer so that 0 can be sent:
// &panel.Format{Type: panel.FormatMoney, Currency: "IDR", Decimals: panel.Decimals(0)}.
func Decimals(n int) *int {
	return &n
}
