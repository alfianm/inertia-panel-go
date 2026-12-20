package panel

import "encoding/json"

// Panel is the shared prop "panel": brand, sidebar and account menu.
// Share it from your Inertia middleware.
type Panel struct {
	Brand    Brand `json:"brand"`
	DarkMode bool  `json:"darkMode,omitempty"` // show the light/dark switch
	// PrimaryColor is the accent of buttons, links and the active page, such as "#1f3f73".
	// The panel darkens or lightens it where needed to keep text readable in both themes.
	PrimaryColor string `json:"primaryColor,omitempty"`
	// Locale is the language of the panel's own texts. React ships "en" (the default) and "id".
	Locale string `json:"locale,omitempty"`
	// Strings replaces single texts by key, such as {"table.search": "Telusuri"}.
	Strings map[string]string `json:"strings,omitempty"`
	// Timezone is the IANA zone for timestamps shown with FormatDatetime, such as "Asia/Jakarta".
	Timezone   string     `json:"timezone,omitempty"`
	Navigation []NavGroup `json:"navigation"`
	UserMenu   []MenuItem `json:"userMenu,omitempty"`
}

// MarshalJSON sends a missing Navigation as empty, never null.
func (p Panel) MarshalJSON() ([]byte, error) {
	type alias Panel
	if p.Navigation == nil {
		p.Navigation = []NavGroup{}
	}
	return json.Marshal(alias(p))
}

type Brand struct {
	Name string `json:"name"`
	Logo string `json:"logo,omitempty"`
}

// NavGroup is a sidebar group. An empty Group shows the items without a heading.
type NavGroup struct {
	Group string    `json:"group,omitempty"`
	Items []NavItem `json:"items"`
}

// MarshalJSON sends a missing Items as empty, never null.
func (g NavGroup) MarshalJSON() ([]byte, error) {
	type alias NavGroup
	if g.Items == nil {
		g.Items = []NavItem{}
	}
	return json.Marshal(alias(g))
}

type NavItem struct {
	Label  string `json:"label"`
	URL    string `json:"url"`
	Icon   string `json:"icon,omitempty"`
	Badge  string `json:"badge,omitempty"`
	Active bool   `json:"active,omitempty"` // set on the item for the current page
}

type MenuItem struct {
	Label  string `json:"label"`
	URL    string `json:"url"`
	Icon   string `json:"icon,omitempty"`
	Method Method `json:"method,omitempty"`
	Color  Color  `json:"color,omitempty"`
}

type FlashType string

const (
	FlashSuccess FlashType = "success"
	FlashInfo    FlashType = "info"
	FlashWarning FlashType = "warning"
	FlashDanger  FlashType = "danger"
)

// Flash is the shared prop "flash": a one-time notification shown as a toast.
type Flash struct {
	Type  FlashType `json:"type"`
	Title string    `json:"title"`
	Body  string    `json:"body,omitempty"`
}
