package gui

import (
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

func TestUserKeyPrecedence(t *testing.T) {
	contextKinds := map[string]types.ContextKind{
		"":              types.GLOBAL_CONTEXT,
		"files":         types.SIDE_CONTEXT,
		"commits":       types.SIDE_CONTEXT,
		"main":          types.MAIN_CONTEXT,
		"extras":        types.EXTRAS_CONTEXT,
		"commitMessage": types.PERSISTENT_POPUP,
		"confirmation":  types.TEMPORARY_POPUP,
		"menu":          types.TEMPORARY_POPUP,
	}

	// A key with a "*" suffix is one that the user assigned, and a key with a "+"
	// suffix is a default key that a config file sets
	type binding struct {
		viewName string
		keys     []string
	}

	scenarios := []struct {
		name         string
		bindings     []binding
		expectedKeys [][]string
	}{
		{
			name:         "A user key takes the key of a binding of the same view",
			bindings:     []binding{{"files", []string{"a", "b"}}, {"files", []string{"a*"}}},
			expectedKeys: [][]string{{"b"}, {"a*"}},
		},
		{
			name:         "A global user key takes the key of a global binding",
			bindings:     []binding{{"", []string{"a"}}, {"", []string{"a*"}}},
			expectedKeys: [][]string{{}, {"a*"}},
		},
		{
			name: "A global user key takes the key of side panels, main views and the command log",
			bindings: []binding{
				{"files", []string{"a"}},
				{"main", []string{"a"}},
				{"extras", []string{"a"}},
				{"", []string{"a*"}},
			},
			expectedKeys: [][]string{{}, {}, {}, {"a*"}},
		},
		{
			name:         "A global user key doesn't take a key of a view that a config file sets",
			bindings:     []binding{{"files", []string{"a+"}}, {"", []string{"a*"}}},
			expectedKeys: [][]string{{"a+"}, {"a*"}},
		},
		{
			name:         "A user key takes a key of the same view even if a config file sets it",
			bindings:     []binding{{"files", []string{"a+"}}, {"files", []string{"a*"}}},
			expectedKeys: [][]string{{}, {"a*"}},
		},
		{
			name:         "A global user key takes a global key even if a config file sets it",
			bindings:     []binding{{"", []string{"a+"}}, {"", []string{"a*"}}},
			expectedKeys: [][]string{{}, {"a*"}},
		},
		{
			name: "A global user key doesn't take the key of popups",
			bindings: []binding{
				{"commitMessage", []string{"a"}},
				{"confirmation", []string{"a"}},
				{"", []string{"a*"}},
			},
			expectedKeys: [][]string{{"a"}, {"a"}, {"a*"}},
		},
		{
			name:         "A user key takes the key of a binding of the same popup",
			bindings:     []binding{{"confirmation", []string{"a"}}, {"confirmation", []string{"a*"}}},
			expectedKeys: [][]string{{}, {"a*"}},
		},
		{
			name: "Menus keep their keys",
			bindings: []binding{
				{"menu", []string{"a", "b"}},
				{"menu", []string{"a*"}},
				{"", []string{"b*"}},
			},
			expectedKeys: [][]string{{"a", "b"}, {"a*"}, {"b*"}},
		},
		{
			name:         "A user key of a view doesn't take the key of a global binding",
			bindings:     []binding{{"", []string{"a"}}, {"files", []string{"a*"}}},
			expectedKeys: [][]string{{"a"}, {"a*"}},
		},
		{
			name:         "A user key of a view doesn't take the key of another view",
			bindings:     []binding{{"commits", []string{"a"}}, {"files", []string{"a*"}}},
			expectedKeys: [][]string{{"a"}, {"a*"}},
		},
		{
			name: "A global user key doesn't take the key of a view that has no context",
			bindings: []binding{
				{"unknown", []string{"a"}},
				{"", []string{"a*"}},
			},
			expectedKeys: [][]string{{"a"}, {"a*"}},
		},
		{
			name:         "Bindings that have the same key by default keep it",
			bindings:     []binding{{"files", []string{"a"}}, {"files", []string{"a"}}},
			expectedKeys: [][]string{{"a"}, {"a"}},
		},
		{
			name:         "Bindings that the user assigned the same key to keep it",
			bindings:     []binding{{"files", []string{"a*"}}, {"files", []string{"a*"}}},
			expectedKeys: [][]string{{"a*"}, {"a*"}},
		},
		{
			name: "A binding with user keys can lose its default keys",
			bindings: []binding{
				{"files", []string{"a", "b*"}},
				{"files", []string{"a*", "b"}},
			},
			expectedKeys: [][]string{{"b*"}, {"a*"}},
		},
	}

	toBindingKey := func(label string) types.BindingKey {
		return types.BindingKey{
			Key:               gocui.NewKeyRune([]rune(label)[0]),
			IsUserAssigned:    strings.HasSuffix(label, "*"),
			IsSetInConfigFile: strings.HasSuffix(label, "+"),
		}
	}
	toLabel := func(key types.BindingKey, _ int) string {
		if key.IsUserAssigned {
			return key.Str() + "*"
		}
		if key.IsSetInConfigFile {
			return key.Str() + "+"
		}
		return key.Str()
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			bindings := lo.Map(s.bindings, func(b binding, _ int) *types.Binding {
				return &types.Binding{
					ViewName: b.viewName,
					Keys: lo.Map(b.keys, func(label string, _ int) types.BindingKey {
						return toBindingKey(label)
					}),
				}
			})

			precedence := newUserKeyPrecedence(bindings, contextKinds, "menu")
			precedence.removeKeysTakenByUser(bindings)

			assert.Equal(t, s.expectedKeys, lo.Map(bindings, func(b *types.Binding, _ int) []string {
				return lo.Map(b.Keys, toLabel)
			}))
		})
	}
}
