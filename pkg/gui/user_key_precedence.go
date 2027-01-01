package gui

import (
	"github.com/jesseduffield/generics/set"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/samber/lo"
)

// Lets a key that the user assigned to a binding, in the keybinding config or
// with a custom command, take precedence over the same key in another binding
// that has it by default. The other binding loses the key if
//   - both bindings are for the same view, or both are global, or
//   - the user's binding is global, the other one is for a side panel, a main
//     view or the command log, and no config file sets the other one to the key.
//
// If a config file does set the other binding to the key, the user wants the key
// for both. Then the other binding keeps it, so that it wins while its view is
// focused, and the global one works everywhere else.
//
// A global binding doesn't take keys away from popups, so that confirmations,
// prompts and the commit message panel keep their keys. Menus keep all their
// keys, because they have a rule of their own for conflicting keys (see
// createMenu).
type userKeyPrecedence struct {
	// The keys that the user assigned to bindings, by the names of the views
	// that the bindings are for ("" for global bindings)
	userAssignedKeys map[string]*set.Set[gocui.Key]
	// The kinds of the contexts, by the names of their views
	contextKinds map[string]types.ContextKind
	menuViewName string
}

func newUserKeyPrecedence(
	bindings []*types.Binding, contextKinds map[string]types.ContextKind, menuViewName string,
) *userKeyPrecedence {
	userAssignedKeys := map[string]*set.Set[gocui.Key]{}
	for _, binding := range bindings {
		for _, key := range binding.Keys {
			if !key.IsUserAssigned {
				continue
			}
			if userAssignedKeys[binding.ViewName] == nil {
				userAssignedKeys[binding.ViewName] = set.New[gocui.Key]()
			}
			userAssignedKeys[binding.ViewName].Add(key.Key)
		}
	}

	return &userKeyPrecedence{
		userAssignedKeys: userAssignedKeys,
		contextKinds:     contextKinds,
		menuViewName:     menuViewName,
	}
}

func (gui *Gui) newUserKeyPrecedence(bindings []*types.Binding) *userKeyPrecedence {
	contextKinds := lo.SliceToMap(gui.State.Contexts.Flatten(), func(context types.Context) (string, types.ContextKind) {
		return context.GetViewName(), context.GetKind()
	})
	return newUserKeyPrecedence(bindings, contextKinds, gui.State.Contexts.Menu.GetViewName())
}

// Removes the keys that the bindings lose to keys that the user assigned to
// other bindings
func (self *userKeyPrecedence) removeKeysTakenByUser(bindings []*types.Binding) {
	for _, binding := range bindings {
		binding.Keys = lo.Reject(binding.Keys, func(key types.BindingKey, _ int) bool {
			return !key.IsUserAssigned && self.isTaken(binding.ViewName, key)
		})
	}
}

func (self *userKeyPrecedence) isTaken(viewName string, key types.BindingKey) bool {
	if viewName == self.menuViewName {
		return false
	}

	if self.isUserAssigned(viewName, key.Key) {
		return true
	}

	if key.IsSetInConfigFile {
		return false
	}

	kind, ok := self.contextKinds[viewName]
	if !ok {
		return false
	}
	switch kind {
	case types.SIDE_CONTEXT, types.MAIN_CONTEXT, types.EXTRAS_CONTEXT:
		return self.isUserAssigned("", key.Key)
	default:
		return false
	}
}

func (self *userKeyPrecedence) isUserAssigned(viewName string, key gocui.Key) bool {
	keys := self.userAssignedKeys[viewName]
	return keys != nil && keys.Includes(key)
}
