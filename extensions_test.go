package panel_test

// Custom component types, value formats and the panel's language. The Rust crate has the same test
// (tests/extensions.rs), so both backends send these the same way.

import (
	"testing"

	panel "github.com/alfianm/inertia-panel-go"
)

func TestCustomTypesCarryTheirNameAndExtraSettings(t *testing.T) {
	field := panel.Field{Name: "price", Label: "Harga", Type: "money", Required: true, Extra: map[string]any{"currency": "IDR", "decimals": 0}}
	same(t, "field", asJSON(t, field), map[string]any{
		"name": "price", "label": "Harga", "type": "money", "required": true,
		"extra": map[string]any{"currency": "IDR", "decimals": float64(0)},
	})

	column := panel.Column{Name: "price", Type: "money", Sortable: true, Extra: map[string]any{"currency": "IDR"}}
	same(t, "column", asJSON(t, column), map[string]any{
		"name": "price", "label": "Price", "type": "money", "sortable": true, "extra": map[string]any{"currency": "IDR"},
	})

	entry := panel.Entry{Name: "stock", Type: "progress", Extra: map[string]any{"max": 100}}
	same(t, "entry", asJSON(t, entry), map[string]any{
		"name": "stock", "label": "Stock", "type": "progress", "extra": map[string]any{"max": float64(100)},
	})

	if _, ok := asJSON(t, panel.Column{Name: "name"}).(map[string]any)["extra"]; ok {
		t.Fatal("a column without Extra should leave it out")
	}
}

func TestPanelSendsItsLocaleAndTextOverrides(t *testing.T) {
	p := asJSON(t, panel.Panel{Brand: panel.Brand{Name: "Toko"}, Locale: "id", Strings: map[string]string{"table.search": "Telusuri"}}).(map[string]any)
	if p["locale"] != "id" {
		t.Fatalf("locale = %v", p["locale"])
	}
	same(t, "strings", p["strings"], map[string]any{"table.search": "Telusuri"})

	plain := asJSON(t, panel.Panel{Brand: panel.Brand{Name: "Toko"}}).(map[string]any)
	if _, ok := plain["locale"]; ok {
		t.Fatal("locale should be left out when empty")
	}
	if _, ok := plain["strings"]; ok {
		t.Fatal("strings should be left out when empty")
	}
}

func TestFormatsTellTheBrowserHowToWriteValues(t *testing.T) {
	column := asJSON(t, panel.Column{Name: "created_at", Label: "Dibuat", Sortable: true, Format: &panel.Format{Type: panel.FormatDate}}).(map[string]any)
	same(t, "column format", column["format"], map[string]any{"type": "date"})

	entry := asJSON(t, panel.Entry{Name: "updated_at", Format: &panel.Format{Type: panel.FormatDatetime, Style: panel.DateLong}}).(map[string]any)
	same(t, "entry format", entry["format"], map[string]any{"type": "datetime", "style": "long"})

	widget := panel.Widget{Label: "Pendapatan", Value: "2500000", Format: &panel.Format{Type: panel.FormatMoney, Currency: "IDR", Decimals: panel.Decimals(0)}}
	same(t, "widget", asJSON(t, widget), map[string]any{
		"type": "stat", "label": "Pendapatan", "value": "2500000",
		"format": map[string]any{"type": "money", "currency": "IDR", "decimals": float64(0)},
	})

	p := asJSON(t, panel.Panel{Brand: panel.Brand{Name: "Toko"}, Timezone: "Asia/Jakarta"}).(map[string]any)
	if p["timezone"] != "Asia/Jakarta" {
		t.Fatalf("timezone = %v", p["timezone"])
	}
}

func TestColorsAndFallbacksUseTheContractNames(t *testing.T) {
	stock := panel.Column{Name: "stock", Label: "Stok", Colors: map[string]panel.Color{"0": panel.Danger}, Description: "stock_note"}
	same(t, "stock column", asJSON(t, stock), map[string]any{
		"name": "stock", "label": "Stok", "type": "text", "colors": map[string]any{"0": "danger"}, "description": "stock_note",
	})

	photo := panel.Column{Name: "image", Label: "Foto", Type: panel.ColumnImage, FallbackColor: "swatch"}
	same(t, "image column", asJSON(t, photo), map[string]any{"name": "image", "label": "Foto", "type": "image", "fallbackColor": "swatch"})

	entry := panel.Entry{Name: "image", Label: "Foto produk", Type: panel.EntryImage, Placeholder: "Belum ada foto", FallbackColor: "swatch"}
	same(t, "image entry", asJSON(t, entry), map[string]any{
		"name": "image", "label": "Foto produk", "type": "image", "placeholder": "Belum ada foto", "fallbackColor": "swatch",
	})

	p := asJSON(t, panel.Panel{Brand: panel.Brand{Name: "Toko"}, PrimaryColor: "#1f3f73"}).(map[string]any)
	if p["primaryColor"] != "#1f3f73" {
		t.Fatalf("primaryColor = %v", p["primaryColor"])
	}
}

func TestAttentionUsesTheContractNames(t *testing.T) {
	item := panel.AttentionItem{Filter: "stok", Value: "habis", Label: "Habis", Count: 1, Color: panel.Danger}
	table := asJSON(t, panel.Table{Attention: []panel.AttentionItem{item}}).(map[string]any)
	same(t, "table attention", table["attention"], []any{map[string]any{
		"filter": "stok", "value": "habis", "label": "Habis", "count": float64(1), "color": "danger",
	}})
	if _, ok := asJSON(t, panel.Table{}).(map[string]any)["attention"]; ok {
		t.Fatal("a table without attention items should leave it out")
	}

	same(t, "empty widget", asJSON(t, panel.AttentionWidget{Heading: "Perlu dilihat"}), map[string]any{
		"type": "attention", "heading": "Perlu dilihat", "items": []any{},
	})

	entry := panel.AttentionEntry{Resource: "Produk", URL: "/admin/products?filters[stok]=habis", AttentionItem: item}
	same(t, "widget", asJSON(t, panel.AttentionWidget{Heading: "Perlu dilihat", Items: []panel.AttentionEntry{entry}}), map[string]any{
		"type": "attention", "heading": "Perlu dilihat", "items": []any{map[string]any{
			"resource": "Produk", "url": "/admin/products?filters[stok]=habis",
			"filter": "stok", "value": "habis", "label": "Habis", "count": float64(1), "color": "danger",
		}},
	})
}

func TestAttentionHelpersDropEmptyCountsAndEncodeTheLink(t *testing.T) {
	low := panel.AttentionItem{Filter: "stok", Value: "menipis", Label: "Stok 5 atau kurang", Count: 2, Color: panel.Warning}
	none := panel.AttentionItem{Filter: "stok", Value: "habis", Label: "Habis", Count: 0, Color: panel.Danger}
	same(t, "counted", panel.Counted(none, low), []panel.AttentionItem{low})
	if got := panel.Counted(none); len(got) != 0 {
		t.Fatalf("nothing counted should give no items, got %v", got)
	}
	same(t, "url", panel.FilteredURL("/admin/products", "stok", "a b&c"), "/admin/products?filters[stok]=a%20b%26c")
	same(t, "entries", panel.AttentionEntries("Produk", "/admin/products", []panel.AttentionItem{low}), []panel.AttentionEntry{{
		Resource: "Produk", URL: "/admin/products?filters[stok]=menipis", AttentionItem: low,
	}})
}
