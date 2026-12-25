package ui

type focusStop struct {
	id     string
	action func()
}

// FocusOrder tracks a group of stable control IDs (for example, the controls
// inside a dialog). Register visible, enabled controls in tab order each frame.
type FocusOrder struct {
	current string
	stops   []focusStop
}

func (f *FocusOrder) Current() string { return f.current }
func (f *FocusOrder) Set(id string)   { f.current = id }
func (f *FocusOrder) Begin()          { f.stops = f.stops[:0] }

func (f *FocusOrder) Add(id string, activate func()) {
	f.stops = append(f.stops, focusStop{id, activate})
}

// Move cycles within the group, including when the focused control disappeared.
func (f *FocusOrder) Move(back bool) {
	count := len(f.stops)
	if count == 0 {
		return
	}
	delta, pos := 1, -1
	if back {
		delta, pos = -1, 0
	}
	for i, stop := range f.stops {
		if stop.id == f.current {
			pos = i
			break
		}
	}
	f.current = f.stops[(pos+delta+count)%count].id
}

// Activate runs the focused button action. Fields return false.
func (f *FocusOrder) Activate() bool {
	for _, stop := range f.stops {
		if stop.id == f.current && stop.action != nil {
			stop.action()
			return true
		}
	}
	return false
}
