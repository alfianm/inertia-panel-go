package panel_test

import (
	"testing"

	panel "github.com/alfianm/inertia-panel-go"
)

func TestRecordURLsEscapeTheKey(t *testing.T) {
	r := panel.NewResource("tags", "Tag", "Tags", "/admin/tags")
	cases := map[string]string{
		r.ViewURL(12):          "/admin/tags/12",
		r.ViewURL("KAOS/M #1"): "/admin/tags/KAOS%2FM%20%231",
		r.EditURL("a?b&c"):     "/admin/tags/a%3Fb%26c/edit",
		r.ViewURL("kopi—gayo"): "/admin/tags/kopi%E2%80%94gayo",
		r.ViewURL("a!(b)*'"):   "/admin/tags/a%21%28b%29%2A%27",
	}
	for got, want := range cases {
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}
