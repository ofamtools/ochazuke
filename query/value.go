package query

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// AnyField is the field name a Getter may answer with an item's whole
// searchable text. The text clause asks it first and, when it is empty,
// matches against every declared field.
const AnyField = "*"

// DateLayout is how a time value shows as text (and groups: by day).
const DateLayout = "2006-01-02"

// Value is one field's value: its text form(s) for matching and grouping,
// plus a typed number or time for comparing and sorting. An empty or
// missing value has no texts, so the "empty" operator works on any field.
type Value struct {
	Texts  []string
	Num    float64
	HasNum bool
	Time   time.Time
}

// IsEmpty reports whether the value has no text.
func (v Value) IsEmpty() bool { return len(v.Texts) == 0 }

// First returns the first text, or "".
func (v Value) First() string {
	if len(v.Texts) == 0 {
		return ""
	}
	return v.Texts[0]
}

// Getter answers a field's value for one item.
type Getter func(field string) Value

// FieldProvider is what a component offers a query: the fields its items
// carry, how many items it has, and a getter per item.
type FieldProvider interface {
	QueryFields() []FieldDef
	QueryLen() int
	QueryItem(i int) Getter
}

// Items is a FieldProvider over fields and a slice of getters.
type Items struct {
	Defs    []FieldDef
	Getters []Getter
}

// QueryFields returns the declared fields.
func (it Items) QueryFields() []FieldDef { return it.Defs }

// QueryLen returns the number of items.
func (it Items) QueryLen() int { return len(it.Getters) }

// QueryItem returns item i's getter.
func (it Items) QueryItem(i int) Getter { return it.Getters[i] }

// MapGetter answers fields from a map of plain values (a table row's
// cells, a tree node's or picker item's fields) through Of.
func MapGetter(m map[string]any) Getter {
	return func(field string) Value { return Of(m[field]) }
}

// Text returns a Value of the non-blank texts.
func Text(texts ...string) Value {
	var v Value
	for _, t := range texts {
		if t = strings.TrimSpace(t); t != "" {
			v.Texts = append(v.Texts, t)
		}
	}
	if len(v.Texts) == 1 {
		if n, err := strconv.ParseFloat(v.Texts[0], 64); err == nil {
			v.Num, v.HasNum = n, true
		}
	}
	return v
}

// Number returns a numeric Value.
func Number(n float64) Value {
	return Value{Texts: []string{strconv.FormatFloat(n, 'f', -1, 64)}, Num: n, HasNum: true}
}

// TimeValue returns a time Value; its text is the day (DateLayout). A zero
// time is empty.
func TimeValue(t time.Time) Value {
	if t.IsZero() {
		return Value{}
	}
	return Value{Texts: []string{t.Format(DateLayout)}, Time: t}
}

// Of converts a plain value: strings, string and any slices (each element
// one text), bools, numbers, time.Time and Stringers. nil is empty.
func Of(x any) Value {
	switch v := x.(type) {
	case nil:
		return Value{}
	case Value:
		return v
	case string:
		return Text(v)
	case []string:
		return Text(v...)
	case []any:
		return listOf(v)
	case bool:
		return Text(strconv.FormatBool(v))
	case time.Time:
		return TimeValue(v)
	case fmt.Stringer:
		return Text(v.String())
	}
	return numberOrText(x)
}

func listOf(xs []any) Value {
	var out Value
	for _, x := range xs {
		out.Texts = append(out.Texts, Of(x).Texts...)
	}
	return out
}

func numberOrText(x any) Value {
	switch v := x.(type) {
	case int:
		return Number(float64(v))
	case int64:
		return Number(float64(v))
	case float64:
		return Number(v)
	case float32:
		return Number(float64(v))
	}
	return Text(fmt.Sprint(x))
}
