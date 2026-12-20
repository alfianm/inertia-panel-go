package panel_test

// contract/schema.json is made from the Rust types. This test reads the Go types' JSON fields by
// reflection and checks them against it: the same field names, required where the schema says so
// (no omitempty), and values of the same kind. Enum values ("danger") can't be read by reflection;
// the fixtures keep those.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	panel "github.com/alfianm/inertia-panel-go"
)

var anyType = reflect.TypeOf((*any)(nil)).Elem()

// schemaTypes pairs each definition in the schema with its Go type. Span and DashboardWidget are
// one of several shapes, held in an `any`; Row is a record.
var schemaTypes = map[string]reflect.Type{
	"Action":          reflect.TypeOf(panel.Action{}),
	"Align":           reflect.TypeOf(panel.Align("")),
	"AttentionEntry":  reflect.TypeOf(panel.AttentionEntry{}),
	"AttentionItem":   reflect.TypeOf(panel.AttentionItem{}),
	"AttentionWidget": reflect.TypeOf(panel.AttentionWidget{}),
	"Brand":           reflect.TypeOf(panel.Brand{}),
	"Breadcrumb":      reflect.TypeOf(panel.Breadcrumb{}),
	"ChartType":       reflect.TypeOf(panel.ChartType("")),
	"ChartWidget":     reflect.TypeOf(panel.ChartWidget{}),
	"Color":           reflect.TypeOf(panel.Color("")),
	"Column":          reflect.TypeOf(panel.Column{}),
	"ColumnType":      reflect.TypeOf(panel.ColumnType("")),
	"DashboardPage":   reflect.TypeOf(panel.DashboardPage{}),
	"DashboardWidget": anyType,
	"Dataset":         reflect.TypeOf(panel.Dataset{}),
	"DateStyle":       reflect.TypeOf(panel.DateStyle("")),
	"Direction":       reflect.TypeOf(panel.Direction("")),
	"EmptyState":      reflect.TypeOf(panel.EmptyState{}),
	"Entry":           reflect.TypeOf(panel.Entry{}),
	"EntryType":       reflect.TypeOf(panel.EntryType("")),
	"Field":           reflect.TypeOf(panel.Field{}),
	"FieldType":       reflect.TypeOf(panel.FieldType("")),
	"Filter":          reflect.TypeOf(panel.Filter{}),
	"Flash":           reflect.TypeOf(panel.Flash{}),
	"FlashType":       reflect.TypeOf(panel.FlashType("")),
	"Form":            reflect.TypeOf(panel.Form{}),
	"FormPage":        reflect.TypeOf(panel.FormPage{}),
	"Format":          reflect.TypeOf(panel.Format{}),
	"FormatType":      reflect.TypeOf(panel.FormatType("")),
	"IndexPage":       reflect.TypeOf(panel.IndexPage{}),
	"InfoSection":     reflect.TypeOf(panel.InfoSection{}),
	"Infolist":        reflect.TypeOf(panel.Infolist{}),
	"LoginPage":       reflect.TypeOf(panel.LoginPage{}),
	"MenuItem":        reflect.TypeOf(panel.MenuItem{}),
	"Method":          reflect.TypeOf(panel.Method("")),
	"Modal":           reflect.TypeOf(panel.Modal{}),
	"NavGroup":        reflect.TypeOf(panel.NavGroup{}),
	"NavItem":         reflect.TypeOf(panel.NavItem{}),
	"PageInfo":        reflect.TypeOf(panel.PageInfo{}),
	"PageMeta":        reflect.TypeOf(panel.PageMeta{}),
	"Panel":           reflect.TypeOf(panel.Panel{}),
	"Query":           reflect.TypeOf(panel.Query{}),
	"Records":         reflect.TypeOf(panel.Records{}),
	"Resource":        reflect.TypeOf(panel.Resource{}),
	"ResourceUrls":    reflect.TypeOf(panel.ResourceURLs{}),
	"Row":             reflect.TypeOf(map[string]any{}),
	"Section":         reflect.TypeOf(panel.Section{}),
	"SelectOption":    reflect.TypeOf(panel.Option{}),
	"Span":            anyType,
	"Table":           reflect.TypeOf(panel.Table{}),
	"TableWidget":     reflect.TypeOf(panel.TableWidget{}),
	"ViewPage":        reflect.TypeOf(panel.ViewPage{}),
	"Widget":          reflect.TypeOf(panel.Widget{}),
}

// addedByMarshal lists fields a MarshalJSON method writes that the struct itself doesn't have.
// The fixtures check their values.
var addedByMarshal = map[string][]string{
	"ChartWidget":     {"type"},
	"TableWidget":     {"type"},
	"AttentionWidget": {"type"},
}

type schemaNode = map[string]any

type goField struct {
	typ      reflect.Type
	optional bool
}

// jsonFields reads a struct's fields the way encoding/json writes them: tag names, omitempty,
// embedded structs flattened, "-" and unexported fields left out.
func jsonFields(t reflect.Type) map[string]goField {
	out := map[string]goField{}
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		tag := f.Tag.Get("json")
		if tag == "-" {
			continue
		}
		name, opts, _ := strings.Cut(tag, ",")
		if f.Anonymous && name == "" && f.Type.Kind() == reflect.Struct {
			for k, v := range jsonFields(f.Type) {
				out[k] = v
			}
			continue
		}
		if !f.IsExported() {
			continue
		}
		if name == "" {
			name = f.Name
		}
		out[name] = goField{f.Type, strings.Contains(","+opts+",", ",omitempty,")}
	}
	return out
}

// fits says why Go type t can't hold what schema s describes, or "" when it can.
func fits(t reflect.Type, s any, defs schemaNode) string {
	node, ok := s.(schemaNode)
	if !ok || len(node) == 0 || (len(node) == 1 && node["description"] != nil) {
		return "" // true or {}: anything
	}
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if ref, ok := node["$ref"].(string); ok {
		name := strings.TrimPrefix(ref, "#/$defs/")
		if want := schemaTypes[name]; t != want {
			return fmt.Sprintf("bertipe %s, sedangkan %s di skema adalah %v", t, name, want)
		}
		return ""
	}
	if anyOf, ok := node["anyOf"].([]any); ok {
		if t == anyType {
			return ""
		}
		var why []string
		for _, branch := range anyOf {
			w := fits(t, branch, defs)
			if w == "" {
				return ""
			}
			why = append(why, w)
		}
		return strings.Join(why, "; ")
	}
	if t == anyType {
		return fmt.Sprintf("bertipe any, skema: %v", node["type"])
	}
	kinds := map[string][]reflect.Kind{
		"string":  {reflect.String},
		"boolean": {reflect.Bool},
		"integer": {reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64, reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64},
		"number":  {reflect.Int, reflect.Int64, reflect.Uint, reflect.Uint64, reflect.Float32, reflect.Float64},
		"array":   {reflect.Slice, reflect.Array},
		"object":  {reflect.Map, reflect.Struct},
	}
	typ, _ := node["type"].(string)
	if typ == "" {
		return ""
	}
	for _, k := range kinds[typ] {
		if t.Kind() == k {
			switch typ {
			case "array":
				return fits(t.Elem(), node["items"], defs)
			case "object":
				if t.Kind() == reflect.Map {
					return fits(t.Elem(), node["additionalProperties"], defs)
				}
			}
			return ""
		}
	}
	return fmt.Sprintf("bertipe %s, skema: %s", t, typ)
}

func TestStructsMatchSchema(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("testdata", "contract", "schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	var schema struct {
		Defs schemaNode `json:"$defs"`
	}
	if err := json.Unmarshal(b, &schema); err != nil {
		t.Fatal(err)
	}

	var problems []string
	report := func(format string, args ...any) { problems = append(problems, fmt.Sprintf(format, args...)) }

	for name, def := range schema.Defs {
		goType, ok := schemaTypes[name]
		if !ok {
			report("%s: ada di skema, tidak ada di schemaTypes; tambahkan tipe Go-nya", name)
			continue
		}
		node := def.(schemaNode)
		if goType.Kind() != reflect.Struct {
			if why := fits(goType, node, schema.Defs); why != "" {
				report("%s: %s", name, why)
			}
			continue
		}
		props, _ := node["properties"].(schemaNode)
		required := map[string]bool{}
		for _, r := range node["required"].([]any) {
			required[r.(string)] = true
		}
		fields := jsonFields(goType)
		for _, extra := range addedByMarshal[name] {
			fields[extra] = goField{reflect.TypeOf(""), false}
		}
		for key, prop := range props {
			f, ok := fields[key]
			if !ok {
				report("%s: field %q ada di skema, tidak ada di %v", name, key, goType)
				continue
			}
			if required[key] && f.optional {
				report("%s: field %q wajib di skema, omitempty di Go", name, key)
			}
			if !required[key] && !f.optional {
				report("%s: field %q opsional di skema, tanpa omitempty di Go", name, key)
			}
			if why := fits(f.typ, prop, schema.Defs); why != "" {
				report("%s: field %q %s", name, key, why)
			}
		}
		for key := range fields {
			if _, ok := props[key]; !ok {
				report("%s: field %q ada di %v, tidak ada di skema", name, key, goType)
			}
		}
	}
	for name := range schemaTypes {
		if _, ok := schema.Defs[name]; !ok {
			report("%s: ada di schemaTypes, tidak ada di skema", name)
		}
	}
	sort.Strings(problems)
	if len(problems) > 0 {
		t.Fatalf("struct Go tidak cocok dengan contract/schema.json:\n%s", strings.Join(problems, "\n"))
	}
}

// A struct built without its lists (panel.Panel{Brand: ...}) must still send them as [] or {}:
// React reads a required field without checking for null.
func TestZeroValuesSendRequiredFields(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("testdata", "contract", "schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	var schema struct {
		Defs map[string]schemaNode `json:"$defs"`
	}
	if err := json.Unmarshal(b, &schema); err != nil {
		t.Fatal(err)
	}
	var problems []string
	for name, goType := range schemaTypes {
		if goType.Kind() != reflect.Struct {
			continue
		}
		out, err := json.Marshal(reflect.Zero(goType).Interface())
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		var sent map[string]any
		if err := json.Unmarshal(out, &sent); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		required, _ := schema.Defs[name]["required"].([]any)
		for _, key := range required {
			if v, ok := sent[key.(string)]; !ok || v == nil {
				problems = append(problems, fmt.Sprintf("%s: field %q terkirim %v pada nilai nol, padahal wajib", name, key, v))
			}
		}
	}
	sort.Strings(problems)
	if len(problems) > 0 {
		t.Fatalf("isi nilai bawaan di MarshalJSON:\n%s", strings.Join(problems, "\n"))
	}
}
