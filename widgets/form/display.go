package form

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"ofam.dev/ochazuke/core"
)

func display(s core.ParamSpec, v any) any {
	if KindFor(s) == KindPair {
		if s.Repeatable {
			return normalizePairs(v)
		}
		return normalizePair(v)
	}
	if s.Repeatable {
		return normalizeRepeatable(s, v)
	}
	k := KindFor(s)
	if k == KindBool {
		switch t := v.(type) {
		case bool:
			return t
		case string:
			return t == "true"
		}
		return false
	}
	return displayScalar(s, v)
}

func displayScalar(s core.ParamSpec, v any) string {
	k := KindFor(s)
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case time.Duration:
		return t.String()
	case []string:
		return strings.Join(t, ", ")
	case []any:
		parts := make([]string, len(t))
		for i, e := range t {
			parts[i] = fmt.Sprint(e)
		}
		return strings.Join(parts, ", ")
	case core.Ref:
		if t.Kind == "" {
			return t.ID
		}
		return t.Kind + ":" + t.ID
	case map[string]any:
		b, _ := json.Marshal(t)
		return string(b)
	case float64:
		return strconv.FormatFloat(t, 'g', -1, 64)
	}
	if k == KindJSON {
		b, _ := json.Marshal(v)
		return string(b)
	}
	return fmt.Sprint(v)
}
