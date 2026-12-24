package components

import (
	"fmt"
	"strings"
	"time"

	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	integrationTypes "github.com/jesseduffield/lazygit/pkg/integration/types"
)

type TestDriver struct {
	gui        integrationTypes.GuiDriver
	keys       config.KeybindingConfig
	inputDelay int
	mouseX     int
	mouseY     int
	*assertionHelper
	shell *Shell
}

func NewTestDriver(gui integrationTypes.GuiDriver, shell *Shell, keys config.KeybindingConfig, inputDelay int) *TestDriver {
	return &TestDriver{
		gui:             gui,
		keys:            keys,
		inputDelay:      inputDelay,
		assertionHelper: newAssertionHelper(gui),
		shell:           shell,
	}
}

// key is something like 'w' or '<space>'. It's best not to pass a direct value,
// but instead to go through the default user config to get a more meaningful key name
func (self *TestDriver) press(keyStr string) {
	self.SetCaption(fmt.Sprintf("Pressing %s", keyStr))
	self.gui.PressKey(keyStr)
	self.Wait(self.inputDelay)
}

// for use when typing or navigating, because in demos we want that to happen
// faster
func (self *TestDriver) pressFast(keyStr string) {
	self.SetCaption("")
	self.gui.PressKey(keyStr)
	self.Wait(self.inputDelay / 5)
}

// presses the keys in immediate succession, without waiting for lazygit to
// become idle in between, to simulate a user typing faster than lazygit
// processes the input
func (self *TestDriver) pressRapidly(keyStrs []string) {
	self.SetCaption(fmt.Sprintf("Pressing %s", strings.Join(keyStrs, ", ")))
	self.gui.PressKeysRapidly(keyStrs...)
	self.Wait(self.inputDelay)
}

func (self *TestDriver) click(x, y int) {
	self.SetCaption(fmt.Sprintf("Clicking %d, %d", x, y))
	self.gui.Click(x, y)
	self.Wait(self.inputDelay)
}

func (self *TestDriver) doubleClick(x, y int) {
	self.SetCaption(fmt.Sprintf("Double-clicking %d, %d", x, y))
	self.gui.DoubleClick(x, y)
	self.Wait(self.inputDelay)
}

func (self *TestDriver) clickWithModifier(x, y int, modifier gocui.Modifier, what string) {
	self.SetCaption(fmt.Sprintf("%s-clicking %d, %d", what, x, y))
	self.gui.ClickWithModifier(x, y, modifier)
	self.Wait(self.inputDelay)
}

func (self *TestDriver) clickAndHold(x, y int) {
	self.SetCaption(fmt.Sprintf("Clicking and holding %d, %d", x, y))
	self.mouseX, self.mouseY = x, y
	self.gui.ClickAndHold(x, y)
	self.Wait(self.inputDelay)
}

func (self *TestDriver) mouseMove(x, y int) {
	self.SetCaption(fmt.Sprintf("Moving mouse to %d, %d", x, y))
	self.mouseX, self.mouseY = x, y
	self.gui.MouseMove(x, y)
	self.Wait(self.inputDelay)
}

func (self *TestDriver) repeatMouseMove() {
	self.mouseMove(self.mouseX, self.mouseY)
}

func (self *TestDriver) scrollWheelDown(x, y int) {
	self.SetCaption(fmt.Sprintf("Scrolling down at %d, %d", x, y))
	self.gui.ScrollWheelDown(x, y)
	self.Wait(self.inputDelay)
}

func (self *TestDriver) scrollWheelLeft(x, y int) {
	self.SetCaption(fmt.Sprintf("Scrolling left at %d, %d", x, y))
	self.gui.ScrollWheelLeft(x, y)
	self.Wait(self.inputDelay)
}

func (self *TestDriver) scrollWheelRight(x, y int) {
	self.SetCaption(fmt.Sprintf("Scrolling right at %d, %d", x, y))
	self.gui.ScrollWheelRight(x, y)
	self.Wait(self.inputDelay)
}

func (self *TestDriver) hover(x, y int) {
	self.SetCaption(fmt.Sprintf("Hovering at %d, %d", x, y))
	self.mouseX, self.mouseY = x, y
	self.gui.Hover(x, y)
	self.Wait(self.inputDelay)
}

func (self *TestDriver) mouseRelease() {
	self.SetCaption(fmt.Sprintf("Releasing mouse at %d, %d", self.mouseX, self.mouseY))
	self.gui.MouseRelease(self.mouseX, self.mouseY)
	self.Wait(self.inputDelay)
}

// Should only be used in specific cases where you're doing something weird!
// E.g. invoking a global keybinding from within a popup.
// You probably shouldn't use this function, and should instead go through a view like t.Views().Commit().Focus().Press(...)
func (self *TestDriver) GlobalPress(key config.Keybinding) {
	self.press(key.Keys[0])
}

// Presses the key and waits until lazygit has handled it, but not until it is
// idle. Use it to press a key while lazygit is still busy with a git command
// that an earlier key started, for example one that the test holds until it
// lets it go on; call WaitUntilIdle after that. Unlike pressing a key through a
// view, this doesn't check which view is focused, because that can't be done
// while lazygit is busy.
func (self *TestDriver) PressWithoutWaitingForIdle(key config.Keybinding) {
	self.gui.PressKeyWithoutWaitingForIdle(key.Keys[0])
}

func (self *TestDriver) WaitUntilIdle() {
	self.gui.WaitUntilIdle()
}

// asserts that the terminal's text cursor is shown, i.e. that there is a text
// field to type into
func (self *TestDriver) CursorIsVisible() *TestDriver {
	self.assertWithRetries(func() (bool, string) {
		return self.gui.CursorVisible(), "Expected the cursor to be visible"
	})

	return self
}

func (self *TestDriver) CursorIsHidden() *TestDriver {
	self.assertWithRetries(func() (bool, string) {
		return !self.gui.CursorVisible(), "Expected the cursor to be hidden"
	})

	return self
}

// FocusIn simulates the terminal window regaining focus, which causes lazygit
// to reload any config files that changed while it was in the background.
func (self *TestDriver) FocusIn() {
	self.SetCaption("Focusing window")
	self.gui.FocusIn()
	self.Wait(self.inputDelay)
}

// FocusOut simulates the terminal window losing focus.
func (self *TestDriver) FocusOut() {
	self.SetCaption("Unfocusing window")
	self.gui.FocusOut()
	self.Wait(self.inputDelay)
}

// ResizeTerminal simulates resizing the terminal window. Only a headless
// test can do this, so the test must have a Width and a Height.
func (self *TestDriver) ResizeTerminal(width, height int) {
	self.SetCaption(fmt.Sprintf("Resizing terminal to %dx%d", width, height))
	self.gui.ResizeTerminal(width, height)
	self.Wait(self.inputDelay)
}

// Change state.yml the way another lazygit instance would, e.g. to test that
// lazygit picks up the change when its window regains focus
func (self *TestDriver) UpdateAppStateFile(update func(*config.AppState)) {
	self.gui.UpdateAppStateFile(update)
}

func (self *TestDriver) paste(text string) {
	self.SetCaption(fmt.Sprintf("Pasting %q", text))
	self.gui.Paste(text)
	self.Wait(self.inputDelay)
}

func (self *TestDriver) focusInAndClick(x, y int) {
	self.SetCaption(fmt.Sprintf("Focusing window and clicking %d, %d", x, y))
	self.gui.FocusInAndClick(x, y)
	self.Wait(self.inputDelay)
}

func (self *TestDriver) typeContent(content string) {
	for _, char := range content {
		self.pressFast(string(char))
	}
}

func (self *TestDriver) Common() *Common {
	return &Common{t: self}
}

// for when you want to allow lazygit to process something before continuing
func (self *TestDriver) Wait(milliseconds int) {
	time.Sleep(time.Duration(milliseconds) * time.Millisecond)
}

func (self *TestDriver) SetCaption(caption string) {
	self.gui.SetCaption(caption)
}

func (self *TestDriver) SetCaptionPrefix(prefix string) {
	self.gui.SetCaptionPrefix(prefix)
}

func (self *TestDriver) LogUI(message string) {
	self.gui.LogUI(message)
}

func (self *TestDriver) Log(message string) {
	self.gui.LogUI(message)
}

// RefreshInBackground performs the refresh that lazygit's background routines
// perform on a timer, e.g. to pick up changes made by RunCommand. Tests use this
// rather than turning those routines on and waiting for them.
func (self *TestDriver) RefreshInBackground() {
	self.SetCaption("Refreshing in the background")
	self.gui.RefreshInBackground()
	self.Wait(self.inputDelay)
}

// allows the user to run shell commands during the test to emulate background activity
func (self *TestDriver) Shell() *Shell {
	return self.shell
}

// for making assertions on lazygit views
func (self *TestDriver) Views() *Views {
	return &Views{t: self}
}

// for interacting with popups
func (self *TestDriver) ExpectPopup() *Popup {
	return &Popup{t: self}
}

func (self *TestDriver) ExpectToast(matcher *TextMatcher) *TestDriver {
	t := self.gui.NextToast()
	if t == nil {
		self.gui.Fail("Expected toast, but didn't get one")
	} else {
		self.matchString(matcher, "Unexpected toast message",
			func() string {
				return *t
			},
		)
	}

	return self
}

func (self *TestDriver) ExpectSearch() *SearchDriver {
	self.inSearch()

	return &SearchDriver{t: self}
}

func (self *TestDriver) inSearch() {
	self.assertWithRetries(func() (bool, string) {
		currentView := self.gui.CurrentContext().GetView()
		return currentView.Name() == "search", "Expected search prompt to be focused"
	})
}

// for making assertions through git itself
func (self *TestDriver) Git() *Git {
	return &Git{assertionHelper: self.assertionHelper, shell: self.shell}
}

// for making assertions on the file system
func (self *TestDriver) FileSystem() *FileSystem {
	return &FileSystem{assertionHelper: self.assertionHelper}
}

// for when you just want to fail the test yourself.
// This runs callbacks to ensure we render the error after closing the gui.
func (self *TestDriver) Fail(message string) {
	self.assertionHelper.fail(message)
}
