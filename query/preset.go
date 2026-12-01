package query

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

// Preset is a named, saved Spec. Scope says where it applies: a field-set
// name ("noun:task") or a component path ("page/component"); "" applies
// everywhere. At most one preset per scope is the Default.
type Preset struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Scope     string    `json:"scope,omitempty"`
	Default   bool      `json:"default,omitempty"`
	Spec      Spec      `json:"spec"`
	UpdatedAt time.Time `json:"updatedAt,omitzero"`
}

// Errors of a PresetStore.
var (
	ErrPresetNotFound = errors.New("query: preset not found")
	ErrPresetName     = errors.New("query: preset name is required")
)

// PresetStore is a file-backed preset list for apps without a store of
// their own: every change is written atomically to its JSON file. With an
// empty path it keeps presets in memory only.
type PresetStore struct {
	mu      sync.Mutex
	path    string
	presets []Preset
}

// NewPresetStore loads presets from path (when it is set and exists).
func NewPresetStore(path string) (*PresetStore, error) {
	s := &PresetStore{path: strings.TrimSpace(path)}
	if s.path == "" {
		return s, nil
	}
	b, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) || (err == nil && len(b) == 0) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(b, &s.presets); err != nil {
		return nil, err
	}
	return s, nil
}

// Save creates or replaces the preset with p's ID, or else with the same
// scope and name (ignoring case). Saving a Default clears the scope's
// other default.
func (s *PresetStore) Save(p Preset, now time.Time) (Preset, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p.Name, p.Scope = strings.TrimSpace(p.Name), strings.TrimSpace(p.Scope)
	if p.Name == "" {
		return Preset{}, ErrPresetName
	}
	if now.IsZero() {
		now = time.Now()
	}
	p.UpdatedAt, p.Spec = now.UTC(), p.Spec.Clone()
	if p.Default {
		s.clearDefault(p.Scope)
	}
	i := s.indexOf(p)
	if i < 0 {
		p.ID = cmpOr(p.ID, newPresetID())
		s.presets = append(s.presets, p)
	} else {
		p.ID = s.presets[i].ID
		s.presets[i] = p
	}
	return p, s.persist()
}

func (s *PresetStore) indexOf(p Preset) int {
	return slices.IndexFunc(s.presets, func(q Preset) bool {
		return (p.ID != "" && q.ID == p.ID) || (q.Scope == p.Scope && strings.EqualFold(q.Name, p.Name))
	})
}

func (s *PresetStore) clearDefault(scope string) {
	for i := range s.presets {
		if s.presets[i].Scope == scope {
			s.presets[i].Default = false
		}
	}
}

// List returns the presets that apply in scope (its own and the unscoped
// ones); an empty scope lists every preset.
func (s *PresetStore) List(scope string) []Preset {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []Preset
	for _, p := range s.presets {
		if scope == "" || p.Scope == "" || p.Scope == scope {
			out = append(out, clonePreset(p))
		}
	}
	return out
}

// Get returns the preset with id.
func (s *PresetStore) Get(id string) (Preset, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := slices.IndexFunc(s.presets, func(p Preset) bool { return p.ID == id })
	if i < 0 {
		return Preset{}, false
	}
	return clonePreset(s.presets[i]), true
}

// Default returns scope's default preset.
func (s *PresetStore) Default(scope string) (Preset, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, p := range s.presets {
		if p.Default && p.Scope == scope {
			return clonePreset(p), true
		}
	}
	return Preset{}, false
}

// SetDefault makes the preset with id its scope's default (on) or not.
func (s *PresetStore) SetDefault(id string, on bool) error {
	return s.edit(id, func(p *Preset) {
		if on {
			s.clearDefault(p.Scope)
		}
		p.Default = on
	})
}

// Rename renames the preset with id.
func (s *PresetStore) Rename(id, name string) error {
	if name = strings.TrimSpace(name); name == "" {
		return ErrPresetName
	}
	return s.edit(id, func(p *Preset) { p.Name = name })
}

// Duplicate saves a copy of the preset with id under name; the copy is
// never the default.
func (s *PresetStore) Duplicate(id, name string, now time.Time) (Preset, error) {
	p, ok := s.Get(id)
	if !ok {
		return Preset{}, ErrPresetNotFound
	}
	p.ID, p.Name, p.Default = "", name, false
	return s.Save(p, now)
}

// Delete removes the preset with id.
func (s *PresetStore) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := slices.IndexFunc(s.presets, func(p Preset) bool { return p.ID == id })
	if i < 0 {
		return ErrPresetNotFound
	}
	s.presets = slices.Delete(s.presets, i, i+1)
	return s.persist()
}

func (s *PresetStore) edit(id string, change func(*Preset)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := slices.IndexFunc(s.presets, func(p Preset) bool { return p.ID == id })
	if i < 0 {
		return ErrPresetNotFound
	}
	change(&s.presets[i])
	return s.persist()
}

func clonePreset(p Preset) Preset {
	p.Spec = p.Spec.Clone()
	return p
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func newPresetID() string {
	var b [6]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// persist writes the list atomically: a temp file renamed over the path.
func (s *PresetStore) persist() error {
	if s.path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(s.presets, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(s.path), ".presets-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	_, werr := tmp.Write(b)
	if cerr := tmp.Close(); werr == nil {
		werr = cerr
	}
	if werr != nil {
		_ = os.Remove(name)
		return werr
	}
	return os.Rename(name, s.path)
}
