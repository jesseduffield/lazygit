package presentation

import "github.com/jesseduffield/lazygit/pkg/gui/presentation/icons"

// handPickedIcon returns what the rows of the refs that the user picked for the
// commits panel to show have in front of them
func handPickedIcon() string {
	if icons.IsIconEnabled() {
		// Many terminals draw the icon across two cells, so that it would
		// touch the next column
		return icons.HAND_PICKED_ICON + " "
	}
	return "◉"
}
