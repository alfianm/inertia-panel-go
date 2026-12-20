package panel

import (
	"encoding/json"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

type Direction string

const (
	Asc  Direction = "asc"
	Desc Direction = "desc"
)

// Query is the search, sort, filters and pagination of a table. The template sends it as
// ?search=&sort=&direction=&page=&perPage=&filters[role]=
type Query struct {
	Search    string            `json:"search"`
	Sort      string            `json:"sort,omitempty"`
	Direction Direction         `json:"direction"`
	Filters   map[string]string `json:"filters"`
	Page      int               `json:"page"`
	PerPage   int               `json:"perPage"`
}

// NewQuery returns the defaults: no search, ascending, page 1, 10 per page.
func NewQuery() Query {
	return Query{Direction: Asc, Filters: map[string]string{}, Page: 1, PerPage: 10}
}

func (q Query) MarshalJSON() ([]byte, error) {
	type alias Query
	if q.Filters == nil {
		q.Filters = map[string]string{}
	}
	if q.Direction == "" {
		q.Direction = Asc
	}
	return json.Marshal(alias(q))
}

// QueryFromValues reads the request's query string on top of defaults.
func QueryFromValues(v url.Values, defaults Query) Query {
	q := defaults
	q.Filters = map[string]string{}
	for k, val := range defaults.Filters {
		q.Filters[k] = val
	}
	if _, ok := v["search"]; ok {
		q.Search = strings.TrimSpace(v.Get("search"))
	}
	if s := strings.TrimSpace(v.Get("sort")); s != "" {
		q.Sort = s
	}
	if _, ok := v["direction"]; ok {
		if strings.EqualFold(strings.TrimSpace(v.Get("direction")), "desc") {
			q.Direction = Desc
		} else {
			q.Direction = Asc
		}
	}
	if _, ok := v["page"]; ok {
		n, err := strconv.Atoi(strings.TrimSpace(v.Get("page")))
		if err != nil || n < 1 {
			n = 1
		}
		q.Page = n
	}
	if p := strings.TrimSpace(v.Get("perPage")); p != "" {
		if n, err := strconv.Atoi(p); err == nil && n > 0 {
			q.PerPage = n
		}
	}
	for k, vals := range v {
		if name, ok := strings.CutPrefix(k, "filters["); ok && strings.HasSuffix(name, "]") {
			name = strings.TrimSuffix(name, "]")
			val := ""
			if len(vals) > 0 {
				val = strings.TrimSpace(vals[0])
			}
			if val == "" {
				delete(q.Filters, name)
			} else {
				q.Filters[name] = val
			}
		}
	}
	return q
}

// AllowSort keeps the sort only if it is in allowed; otherwise it uses the fallback.
// Always do this before putting the sort column into SQL.
func (q Query) AllowSort(allowed []string, fallback string, dir Direction) Query {
	if !slices.Contains(allowed, q.Sort) {
		q.Sort, q.Direction = fallback, dir
	}
	return q
}

// AllowPerPage keeps PerPage only if it is in allowed; otherwise it uses the first.
func (q Query) AllowPerPage(allowed []int) Query {
	if len(allowed) > 0 && !slices.Contains(allowed, q.PerPage) {
		q.PerPage = allowed[0]
	}
	return q
}

// AllowFilters keeps only the filters named in allowed.
func (q Query) AllowFilters(allowed []string) Query {
	kept := map[string]string{}
	for k, v := range q.Filters {
		if slices.Contains(allowed, k) {
			kept[k] = v
		}
	}
	q.Filters = kept
	return q
}

// Filter returns the chosen value of a filter, or "".
func (q Query) Filter(name string) string { return q.Filters[name] }
