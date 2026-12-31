// Copyright 2020 The gocui Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package gocui

import (
	"time"

	"github.com/stefanhaller/tcell/v3"
	"github.com/stefanhaller/tcell/v3/vt"
)

// We probably don't want this being a global variable for YOLO for now
var Screen tcell.Screen

// oldStyle is a representation of how a cell would be styled when we were using termbox
type oldStyle struct {
	fg         Attribute
	bg         Attribute
	outputMode OutputMode
}

var runeReplacements = map[rune]string{
	'┌': "+",
	'┐': "+",
	'└': "+",
	'┘': "+",
	'╭': "+",
	'╮': "+",
	'╰': "+",
	'╯': "+",
	'─': "-",
	'═': "-",
	'║': "|",
	'╔': "+",
	'╗': "+",
	'╚': "+",
	'╝': "+",

	// using a hyphen here actually looks weird.
	// We see these characters when in portrait mode
	'╶': " ",
	'╴': " ",

	'┴': "+",
	'┬': "+",
	'╷': "|",
	'├': "+",
	'│': "|",
	'▼': "v",
	'►': ">",
	'▲': "^",
	'◄': "<",
}

// tcellInit initializes tcell screen for use.
func (g *Gui) tcellInit(runeReplacements map[rune]string) error {
	tcell.SetEncodingFallback(tcell.EncodingFallbackASCII)

	tty, e := tcell.NewDevTty()
	if e != nil {
		return e
	}
	colorSchemeTty := newColorSchemeTty(tty)

	s, e := tcell.NewTerminfoScreenFromTty(colorSchemeTty)
	if e != nil {
		return e
	}

	if e = s.Init(); e != nil {
		return e
	}

	registerRuneFallbacks(s, runeReplacements)

	g.screen = s
	g.colorSchemeTty = colorSchemeTty
	Screen = s
	return nil
}

func registerRuneFallbacks(s tcell.Screen, additional map[rune]string) {
	for before, after := range runeReplacements {
		s.RegisterRuneFallback(before, after)
	}

	for before, after := range additional {
		s.RegisterRuneFallback(before, after)
	}
}

// tcellInitSimulation initializes tcell screen for use.
func (g *Gui) tcellInitSimulation(width int, height int) error {
	mt := vt.NewMockTerm(vt.MockOptSize{X: vt.Col(width), Y: vt.Row(height)})
	s, e := tcell.NewTerminfoScreenFromTty(mt)
	if e != nil {
		return e
	}
	if e = s.Init(); e != nil {
		return e
	}

	g.screen = s
	Screen = s
	s.Sync()
	return nil
}

// tcellSetCell sets the character cell at a given location to the given
// content (grapheme cluster) and attributes using provided OutputMode
func tcellSetCell(x, y int, ch string, fg, bg Attribute, outputMode OutputMode) {
	st := getTcellStyle(oldStyle{fg: fg, bg: bg, outputMode: outputMode})
	Screen.Put(x, y, ch, st)
}

// getTcellStyle creates tcell.Style from Attributes
func getTcellStyle(input oldStyle) tcell.Style {
	st := tcell.StyleDefault

	// extract colors and attributes
	if input.fg != ColorDefault {
		st = st.Foreground(getTcellColor(input.fg, input.outputMode))
		st = setTcellFontEffectStyle(st, input.fg)
	}
	if input.bg != ColorDefault {
		st = st.Background(getTcellColor(input.bg, input.outputMode))
		st = setTcellFontEffectStyle(st, input.bg)
	}

	return st
}

// setTcellFontEffectStyle add additional attributes to tcell.Style
func setTcellFontEffectStyle(st tcell.Style, attr Attribute) tcell.Style {
	if attr&AttrBold != 0 {
		st = st.Bold(true)
	}
	if attr&AttrUnderline != 0 {
		st = st.Underline(true)
	}
	if attr&AttrReverse != 0 {
		st = st.Reverse(true)
	}
	if attr&AttrBlink != 0 {
		st = st.Blink(true)
	}
	if attr&AttrDim != 0 {
		st = st.Dim(true)
	}
	if attr&AttrItalic != 0 {
		st = st.Italic(true)
	}
	if attr&AttrStrikeThrough != 0 {
		st = st.StrikeThrough(true)
	}
	return st
}

// gocuiEventType represents the type of event.
type gocuiEventType uint8

// GocuiEvent represents events like a keys, mouse actions, or window resize.
//
//	The 'Mod', 'Key' and 'Ch' fields are valid if 'Type' is 'eventKey'.
//	The 'MouseX' and 'MouseY' fields are valid if 'Type' is 'eventMouse'.
//	The 'When' field is valid if 'Type' is 'eventMouse'. It is the time the
//	  input was read, which can be well before the main loop handles the event.
//	The 'Width' and 'Height' fields are valid if 'Type' is 'eventResize'.
//	The 'Focused' field is valid if 'Type' is 'eventFocus'.
//	The 'Start' field is valid if 'Type' is 'eventPaste'. It is true for the
//	  beginning of a paste operation, false for the end.
//	The 'Err' field is valid if 'Type' is 'eventError'.
type GocuiEvent struct {
	Type    gocuiEventType
	Key     Key
	Width   int
	Height  int
	Err     error
	MouseX  int
	MouseY  int
	When    time.Time
	Focused bool
	Start   bool
	N       int

	// WheelMod holds the keyboard modifiers that the terminal reported with a wheel
	// event. The modifier of a wheel event's Key is ModNone, whatever modifiers are
	// held.
	WheelMod Modifier

	// task tracks the processing of this event for idle detection. Events
	// replayed by integration tests carry a task from the moment they are
	// submitted (see Gui.ReplayKeyEvent); for organic events it is nil, and
	// the main loop creates a task when it picks the event up.
	task Task
}

// Event types.
const (
	eventNone gocuiEventType = iota
	eventKey
	eventResize
	eventMouse
	eventMouseMove // only used when no button is down, otherwise it's eventMouse
	eventFocus
	eventPaste
	eventInterrupt
	eventError
	eventRaw
)

const (
	NOT_DRAGGING int = iota
	MAYBE_DRAGGING
	DRAGGING
)

var (
	lastMouseKey tcell.ButtonMask = tcell.ButtonNone
	lastMouseMod tcell.ModMask    = tcell.ModNone
	dragState                     = NOT_DRAGGING
	lastX                         = 0
	lastY                         = 0
)

// this wrapper struct has public keys so we can easily serialize/deserialize to JSON
type TcellKeyEventWrapper struct {
	Mod tcell.ModMask
	Key tcell.Key
	Ch  string

	task Task // see GocuiEvent.task
}

func NewTcellKeyEventWrapper(event *tcell.EventKey) *TcellKeyEventWrapper {
	return &TcellKeyEventWrapper{
		Mod: event.Modifiers(),
		Key: event.Key(),
		Ch:  event.Str(),
	}
}

func (wrapper TcellKeyEventWrapper) toTcellEvent() tcell.Event {
	return tcell.NewEventKey(wrapper.Key, wrapper.Ch, wrapper.Mod)
}

type TcellMouseEventWrapper struct {
	X          int
	Y          int
	ButtonMask tcell.ButtonMask
	ModMask    tcell.ModMask
	When       time.Time

	task Task // see GocuiEvent.task
}

func NewTcellMouseEventWrapper(event *tcell.EventMouse) *TcellMouseEventWrapper {
	x, y := event.Position()
	return &TcellMouseEventWrapper{
		X:          x,
		Y:          y,
		ButtonMask: event.Buttons(),
		ModMask:    event.Modifiers(),
		When:       event.When(),
	}
}

func (wrapper TcellMouseEventWrapper) toTcellEvent() tcell.Event {
	event := tcell.NewEventMouse(wrapper.X, wrapper.Y, wrapper.ButtonMask, wrapper.ModMask)
	event.SetEventTime(wrapper.When)
	return event
}

type TcellResizeEventWrapper struct {
	Width  int
	Height int

	task Task // see GocuiEvent.task
}

func NewTcellResizeEventWrapper(event *tcell.EventResize) *TcellResizeEventWrapper {
	w, h := event.Size()

	return &TcellResizeEventWrapper{
		Width:  w,
		Height: h,
	}
}

func (wrapper TcellResizeEventWrapper) toTcellEvent() tcell.Event {
	return tcell.NewEventResize(wrapper.Width, wrapper.Height)
}

type TcellFocusEventWrapper struct {
	Focused bool

	task Task // see GocuiEvent.task
}

func NewTcellFocusEventWrapper(event *tcell.EventFocus) *TcellFocusEventWrapper {
	return &TcellFocusEventWrapper{
		Focused: event.Focused,
	}
}

func (wrapper TcellFocusEventWrapper) toTcellEvent() tcell.Event {
	return tcell.NewEventFocus(wrapper.Focused)
}

type TcellPasteEventWrapper struct {
	Start bool

	task Task // see GocuiEvent.task
}

func NewTcellPasteEventWrapper(event *tcell.EventPaste) *TcellPasteEventWrapper {
	return &TcellPasteEventWrapper{
		Start: event.Start(),
	}
}

func (wrapper TcellPasteEventWrapper) toTcellEvent() tcell.Event {
	return tcell.NewEventPaste(wrapper.Start)
}

// pollEvent get tcell.Event and transform it into gocuiEvent
func (g *Gui) pollEvent() GocuiEvent {
	var tev tcell.Event
	var task Task
	if g.playRecording {
		select {
		case ev := <-g.replayedEvents.Keys:
			tev = ev.toTcellEvent()
			task = ev.task
		case ev := <-g.replayedEvents.Resizes:
			tev = ev.toTcellEvent()
			task = ev.task
		case ev := <-g.replayedEvents.MouseEvents:
			tev = ev.toTcellEvent()
			task = ev.task
		case ev := <-g.replayedEvents.FocusEvents:
			tev = ev.toTcellEvent()
			task = ev.task
		case ev := <-g.replayedEvents.PasteEvents:
			tev = ev.toTcellEvent()
			task = ev.task
		}
	} else {
		tev = <-Screen.EventQ()
	}

	event := gocuiEventFromTcellEvent(tev)
	event.task = task
	return event
}

func gocuiEventFromTcellEvent(tev tcell.Event) GocuiEvent {
	switch tev := tev.(type) {
	case *tcell.EventInterrupt:
		return GocuiEvent{Type: eventInterrupt}
	case *tcell.EventResize:
		w, h := tev.Size()
		return GocuiEvent{Type: eventResize, Width: w, Height: h}
	case *tcell.EventKey:
		k := tev.Key()
		ch := ""
		if k == tcell.KeyRune {
			ch = tev.Str()
		} else if k >= tcell.KeyCtrlA && k <= tcell.KeyCtrlZ {
			ch = string(rune('a' + (k - tcell.KeyCtrlA)))
			k = tcell.KeyRune
		}
		mod := tev.Modifiers()

		return GocuiEvent{
			Type: eventKey,
			Key:  NewKey(KeyName(k), ch, Modifier(mod)),
		}
	case *tcell.EventMouse:
		x, y := tev.Position()
		button := tev.Buttons()
		mouseKey := MouseRelease
		mouseMod := ModNone
		// process mouse wheel
		if button&tcell.WheelUp != 0 {
			mouseKey = MouseWheelUp
		}
		if button&tcell.WheelDown != 0 {
			mouseKey = MouseWheelDown
		}
		if button&tcell.WheelLeft != 0 {
			mouseKey = MouseWheelLeft
		}
		if button&tcell.WheelRight != 0 {
			mouseKey = MouseWheelRight
		}

		wheeling := mouseKey == MouseWheelUp || mouseKey == MouseWheelDown || mouseKey == MouseWheelLeft || mouseKey == MouseWheelRight
		wheelMod := ModNone
		if wheeling {
			wheelMod = Modifier(tev.Modifiers())
		}

		// process button events (not wheel events)
		button &= tcell.ButtonMask(0xff)
		newButtonPress := false
		buttonReleased := false
		if button != tcell.ButtonNone && lastMouseKey == tcell.ButtonNone {
			newButtonPress = true
			lastMouseKey = button
			// The keyboard modifiers held at press time apply to the whole gesture:
			// the press, every drag event, and the release. Snapshotting them here
			// keeps a modified press from producing events that match unmodified
			// bindings, and ignores modifier changes while the button is held.
			lastMouseMod = tev.Modifiers()
			mouseMod = Modifier(lastMouseMod)
			switch button {
			case tcell.ButtonPrimary:
				mouseKey = MouseLeft
				dragState = MAYBE_DRAGGING
				lastX = x
				lastY = y
			case tcell.Button4:
				mouseKey = MouseBack
			case tcell.Button5:
				mouseKey = MouseForward
			case tcell.ButtonSecondary:
				mouseKey = MouseRight
			case tcell.ButtonMiddle:
				mouseKey = MouseMiddle
			default:
			}
		}

		switch tev.Buttons() {
		case tcell.ButtonNone:
			if lastMouseKey != tcell.ButtonNone {
				buttonReleased = true
				releasedButton := lastMouseKey
				switch lastMouseKey {
				case tcell.ButtonPrimary:
					dragState = NOT_DRAGGING
				case tcell.ButtonSecondary:
				case tcell.ButtonMiddle:
				default:
				}
				mouseMod = Modifier(lastMouseMod)
				lastMouseMod = tcell.ModNone
				lastMouseKey = tcell.ButtonNone
				if releasedButton == tcell.Button4 || releasedButton == tcell.Button5 {
					return GocuiEvent{Type: eventNone}
				}
			}
		default:
		}

		if !wheeling && !buttonReleased && mouseKey != MouseBack && mouseKey != MouseForward {
			switch dragState {
			case NOT_DRAGGING:
				return GocuiEvent{
					Type:   eventMouseMove,
					MouseX: x,
					MouseY: y,
				}
			// if we haven't released the left mouse button and we've moved the cursor then we're dragging
			case MAYBE_DRAGGING:
				if x == lastX && y == lastY {
					// Deliver the button press itself, but swallow held-button
					// motion events within the same cell: they carry no new
					// information, and if they fell through they would be
					// delivered with the default MouseRelease key.
					if !newButtonPress {
						return GocuiEvent{Type: eventNone}
					}
					break
				}
				// The first movement is already part of the drag; give it the
				// same key and modifier as the DRAGGING events below so it
				// reaches drag bindings instead of being delivered with the
				// default MouseRelease key.
				dragState = DRAGGING
				mouseMod = Modifier(lastMouseMod) | ModMotion
				mouseKey = MouseLeft
			case DRAGGING:
				mouseMod = Modifier(lastMouseMod) | ModMotion
				mouseKey = MouseLeft
			}
		}

		return GocuiEvent{
			Type:     eventMouse,
			MouseX:   x,
			MouseY:   y,
			Key:      NewKey(mouseKey, "", mouseMod),
			When:     tev.When(),
			WheelMod: wheelMod,
		}
	case *tcell.EventFocus:
		return GocuiEvent{
			Type:    eventFocus,
			Focused: tev.Focused,
		}
	case *tcell.EventPaste:
		return GocuiEvent{
			Type:  eventPaste,
			Start: tev.Start(),
		}
	default:
		return GocuiEvent{Type: eventNone}
	}
}
