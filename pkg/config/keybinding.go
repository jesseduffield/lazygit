package config

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/karimkhaleel/jsonschema"
	"github.com/samber/lo"
	"gopkg.in/yaml.v3"
)

// Keybinding represents the value of a single keybinding entry in the user's
// config. It can have several keys to allow alternates, but for backward
// compatibility (and because most bindings only have one key) it can be
// written in YAML/JSON as either a single scalar string or as a sequence of
// strings.
type Keybinding struct {
	Keys []string

	// The keys that the keybinding has in the default config. Decoding a config
	// file doesn't change them, so the keys in Keys that aren't among these are
	// the ones that the user assigned.
	defaultKeys []string

	// True if a config file sets the keybinding, even if it sets it to its
	// default keys
	isSetInConfigFile bool
}

func NewKeybinding(keys ...string) Keybinding {
	return Keybinding{Keys: keys}
}

// For the keybindings of the default config
func defaultKeybinding(keys ...string) Keybinding {
	return Keybinding{Keys: keys, defaultKeys: slices.Clone(keys)}
}

// IsUserAssigned reports whether the user's config assigned the given key to
// the keybinding, as opposed to it being one of the keybinding's default keys.
// A keybinding that has no default keys, such as that of a custom command, has
// only user-assigned keys.
func (k Keybinding) IsUserAssigned(key gocui.Key) bool {
	return !lo.SomeBy(k.defaultKeys, func(label string) bool {
		defaultKey, ok := KeyFromLabel(label)
		return ok && defaultKey.Equals(key)
	})
}

// IsSetInConfigFile reports whether a config file sets the keybinding. This is
// also true if it sets it to its default keys.
func (k Keybinding) IsSetInConfigFile() bool {
	return k.isSetInConfigFile
}

func (k *Keybinding) UnmarshalYAML(node *yaml.Node) error {
	var ss []string
	switch node.Kind {
	case yaml.ScalarNode:
		var s string
		if err := node.Decode(&s); err != nil {
			return err
		}
		ss = []string{s}
	case yaml.SequenceNode:
		if err := node.Decode(&ss); err != nil {
			return err
		}
	default:
		return fmt.Errorf("expected a string or a sequence of strings for keybinding, got %v", node.Tag)
	}
	// Drop empty and <disabled> entries so clients never have to special-case
	// them: an empty Keybinding means "no key bound", a non-empty one is
	// guaranteed to contain only real keys.
	k.Keys = lo.Filter(ss, func(s string, _ int) bool {
		return s != "" && s != "<disabled>"
	})
	k.isSetInConfigFile = true
	return nil
}

func (k Keybinding) MarshalYAML() (any, error) {
	if len(k.Keys) == 1 {
		return k.Keys[0], nil
	}
	// Render multi-key bindings in flow style (`[a, b]`) rather than the default
	// block style, which is more compact and reads better in the generated docs.
	node := &yaml.Node{
		Kind:  yaml.SequenceNode,
		Style: yaml.FlowStyle,
	}
	for _, s := range k.Keys {
		node.Content = append(node.Content, &yaml.Node{
			Kind:  yaml.ScalarNode,
			Value: s,
		})
	}
	return node, nil
}

func (k Keybinding) MarshalJSON() ([]byte, error) {
	if len(k.Keys) == 1 {
		return json.Marshal(k.Keys[0])
	}
	return json.Marshal(k.Keys)
}

// String renders the keybinding as a human-readable label, joining
// alternates with " or " for use in help text.
func (k Keybinding) String() string {
	return strings.Join(k.Keys, " or ")
}

// JSONSchema lets the schema generator describe this type as a union of a
// string and an array of strings instead of just an array.
func (Keybinding) JSONSchema() *jsonschema.Schema {
	return &jsonschema.Schema{
		OneOf: []*jsonschema.Schema{
			{Type: "string"},
			{Type: "array", Items: &jsonschema.Schema{Type: "string"}},
		},
	}
}
