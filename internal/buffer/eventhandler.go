package buffer

import (
	"bytes"
	"time"

	"github.com/micro-editor/micro/v2/internal/config"
	ulua "github.com/micro-editor/micro/v2/internal/lua"
	"github.com/micro-editor/micro/v2/internal/screen"
	"github.com/micro-editor/micro/v2/internal/util"
	dmp "github.com/sergi/go-diff/diffmatchpatch"
	luar "layeh.com/gopher-luar"
)

const (
	// Opposite and undoing events must have opposite values

	// TextEventInsert represents an insertion event
	TextEventInsert = 1
	// TextEventRemove represents a deletion event
	TextEventRemove = -1
	// TextEventReplace represents a replace event
	TextEventReplace = 0

	undoThreshold = 1000 // If two events are less than n milliseconds apart, undo both of them
)

// TextEvent holds data for a manipulation on some text that can be undone
type TextEvent struct {
	C Cursor

	EventType int
	Deltas    []Delta
	Time      time.Time
}

// A Delta is a change to the buffer
type Delta struct {
	Text  []byte
	Start Loc
	End   Loc
}

// DoTextEvent runs a text event
func (eh *EventHandler) DoTextEvent(t *TextEvent, useUndo bool) {
	if useUndo {
		if !eh.Execute(t) {
			return
		}
	} else {
		ExecuteTextEvent(t, eh.buf)
	}
	// deferred, so that plugins see the relocated cursors
	defer eh.runAfterTextEvent(t)

	if len(t.Deltas) != 1 {
		return
	}

	// the event replaced the text from start to oldEnd with the text from start
	// to newEnd
	start := t.Deltas[0].Start
	var oldEnd, newEnd Loc
	switch t.EventType {
	case TextEventInsert:
		oldEnd, newEnd = start, t.Deltas[0].End
	case TextEventRemove:
		oldEnd, newEnd = t.Deltas[0].End, start
	case TextEventReplace:
		// the delta holds the removed text and the end of the new text
		x, y := util.TextExtent(t.Deltas[0].Text)
		if y == 0 {
			x += start.X
		}
		oldEnd, newEnd = Loc{x, start.Y + y}, t.Deltas[0].End
	}

	// move returns where loc is after the event
	move := func(loc Loc, isEventCursor bool) Loc {
		// a location at the start of removed text stays there, unless it
		// belongs to the cursor which replaces the text and hence moves along
		if loc.LessThan(start) || loc == start && start != oldEnd && !isEventCursor {
			return loc
		}
		if loc.LessThan(oldEnd) {
			return newEnd
		}
		if loc.Y == oldEnd.Y {
			loc.X += newEnd.X - oldEnd.X
		}
		loc.Y += newEnd.Y - oldEnd.Y
		return loc
	}

	for i, c := range eh.cursors {
		isEventCursor := i == t.C.Num
		c.Loc = move(c.Loc, isEventCursor)
		c.CurSelection[0] = move(c.CurSelection[0], isEventCursor)
		c.CurSelection[1] = move(c.CurSelection[1], isEventCursor)
		c.OrigSelection[0] = move(c.OrigSelection[0], isEventCursor)
		c.OrigSelection[1] = move(c.OrigSelection[1], isEventCursor)
		c.Relocate()
		c.StoreVisualX()
	}

	if useUndo {
		eh.updateTrailingWs(t)
	}
}

// runAfterTextEvent notifies the plugins that a text event has been applied
func (eh *EventHandler) runAfterTextEvent(t *TextEvent) {
	err := config.RunPluginFn("onAfterTextEvent", luar.New(ulua.L, eh.buf), luar.New(ulua.L, t))
	if err != nil {
		screen.TermMessage(err)
	}
}

// ExecuteTextEvent runs a text event
func ExecuteTextEvent(t *TextEvent, buf *SharedBuffer) {
	if t.EventType == TextEventInsert {
		for i, d := range t.Deltas {
			t.Deltas[i].End = buf.insert(d.Start, d.Text)
		}
	} else if t.EventType == TextEventRemove {
		for i, d := range t.Deltas {
			t.Deltas[i].Text = buf.remove(d.Start, d.End)
		}
	} else if t.EventType == TextEventReplace {
		for i, d := range t.Deltas {
			t.Deltas[i].Text = buf.remove(d.Start, d.End)
			t.Deltas[i].Start = d.Start
			t.Deltas[i].End = buf.insert(d.Start, d.Text)
		}
		for i, j := 0, len(t.Deltas)-1; i < j; i, j = i+1, j-1 {
			t.Deltas[i], t.Deltas[j] = t.Deltas[j], t.Deltas[i]
		}
	}
}

// UndoTextEvent undoes a text event
func (eh *EventHandler) UndoTextEvent(t *TextEvent) {
	t.EventType = -t.EventType
	eh.undoing = true
	eh.DoTextEvent(t, false)
	eh.undoing = false
}

// EventHandler executes text manipulations and allows undoing and redoing
type EventHandler struct {
	buf       *SharedBuffer
	cursors   []*Cursor
	active    int
	UndoStack *TEStack
	RedoStack *TEStack

	// Whether an event is being undone or redone
	undoing bool
}

// NewEventHandler returns a new EventHandler
func NewEventHandler(buf *SharedBuffer, cursors []*Cursor) *EventHandler {
	eh := new(EventHandler)
	eh.UndoStack = new(TEStack)
	eh.RedoStack = new(TEStack)
	eh.buf = buf
	eh.cursors = cursors
	return eh
}

// ApplyDiff takes a string and runs the necessary insertion and deletion events to make
// the buffer equal to that string
// This means that we can transform the buffer into any string and still preserve undo/redo
// through insert and delete events
func (eh *EventHandler) ApplyDiff(new string) {
	differ := dmp.New()
	diff := differ.DiffMain(string(eh.buf.Bytes()), new, false)
	loc := eh.buf.Start()
	for _, d := range diff {
		if d.Type == dmp.DiffDelete {
			eh.Remove(loc, loc.MoveLA(util.CharacterCountInString(d.Text), eh.buf.LineArray))
		} else {
			if d.Type == dmp.DiffInsert {
				eh.Insert(loc, d.Text)
			}
			loc = loc.MoveLA(util.CharacterCountInString(d.Text), eh.buf.LineArray)
		}
	}
}

// Insert creates an insert text event and executes it
func (eh *EventHandler) Insert(start Loc, textStr string) {
	text := []byte(textStr)
	eh.InsertBytes(start, text)
}

// InsertBytes creates an insert text event and executes it
func (eh *EventHandler) InsertBytes(start Loc, text []byte) {
	if len(text) == 0 {
		return
	}
	start = clamp(start, eh.buf.LineArray)
	e := &TextEvent{
		C:         *eh.cursors[eh.active],
		EventType: TextEventInsert,
		Deltas:    []Delta{{text, start, start}},
		Time:      time.Now(),
	}
	eh.DoTextEvent(e, true)
}

// Remove creates a remove text event and executes it
func (eh *EventHandler) Remove(start, end Loc) {
	if start == end {
		return
	}
	start = clamp(start, eh.buf.LineArray)
	end = clamp(end, eh.buf.LineArray)
	e := &TextEvent{
		C:         *eh.cursors[eh.active],
		EventType: TextEventRemove,
		Deltas:    []Delta{{[]byte{}, start, end}},
		Time:      time.Now(),
	}
	eh.DoTextEvent(e, true)
}

// MultipleReplace creates a replace text event with multiple deltas and executes it
func (eh *EventHandler) MultipleReplace(deltas []Delta) {
	e := &TextEvent{
		C:         *eh.cursors[eh.active],
		EventType: TextEventReplace,
		Deltas:    deltas,
		Time:      time.Now(),
	}
	if eh.Execute(e) {
		eh.runAfterTextEvent(e)
	}
}

// Replace deletes from start to end and replaces it with the given string
func (eh *EventHandler) Replace(start, end Loc, replace string) {
	start = clamp(start, eh.buf.LineArray)
	end = clamp(end, eh.buf.LineArray)
	if start.GreaterThan(end) {
		start, end = end, start
	}

	if start == end {
		eh.Insert(start, replace)
	} else if replace == "" {
		eh.Remove(start, end)
	} else {
		e := &TextEvent{
			C:         *eh.cursors[eh.active],
			EventType: TextEventReplace,
			Deltas:    []Delta{{[]byte(replace), start, end}},
			Time:      time.Now(),
		}
		eh.DoTextEvent(e, true)
	}
}

// Execute a textevent and add it to the undo stack. Returns false if a plugin
// vetoed the event or if it was created by a plugin while another event is
// undone or redone. In this case the buffer and both stacks are unchanged
func (eh *EventHandler) Execute(t *TextEvent) bool {
	if eh.undoing {
		// it would interfere with the events which are left to undo or redo
		return false
	}

	b, err := config.RunPluginFnBool(nil, "onBeforeTextEvent", luar.New(ulua.L, eh.buf), luar.New(ulua.L, t))
	if err != nil {
		screen.TermMessage(err)
	}

	if !b {
		return false
	}

	if eh.RedoStack.Len() > 0 {
		eh.RedoStack = new(TEStack)
	}
	ExecuteTextEvent(t, eh.buf)
	eh.UndoStack.Push(t)
	return true
}

// Undo the first event in the undo stack. Returns false if the stack is empty.
func (eh *EventHandler) Undo() bool {
	t := eh.UndoStack.Peek()
	if t == nil {
		return false
	}

	startTime := t.Time.UnixNano() / int64(time.Millisecond)
	endTime := startTime - (startTime % undoThreshold)

	for {
		t = eh.UndoStack.Peek()
		if t == nil {
			break
		}

		if t.Time.UnixNano()/int64(time.Millisecond) < endTime {
			break
		}

		eh.UndoOneEvent()
	}
	return true
}

// UndoOneEvent undoes one event
func (eh *EventHandler) UndoOneEvent() {
	// This event should be undone
	// Pop it off the stack
	t := eh.UndoStack.Pop()
	if t == nil {
		return
	}
	// Undo it
	// Modifies the text event
	eh.UndoTextEvent(t)

	// Set the cursor in the right place
	if t.C.Num >= 0 && t.C.Num < len(eh.cursors) {
		eh.cursors[t.C.Num].Goto(t.C)
		eh.cursors[t.C.Num].NewTrailingWsY = t.C.NewTrailingWsY
	}

	// Push it to the redo stack
	eh.RedoStack.Push(t)
}

// Redo the first event in the redo stack. Returns false if the stack is empty.
func (eh *EventHandler) Redo() bool {
	t := eh.RedoStack.Peek()
	if t == nil {
		return false
	}

	startTime := t.Time.UnixNano() / int64(time.Millisecond)
	endTime := startTime - (startTime % undoThreshold) + undoThreshold

	for {
		t = eh.RedoStack.Peek()
		if t == nil {
			break
		}

		if t.Time.UnixNano()/int64(time.Millisecond) > endTime {
			break
		}

		eh.RedoOneEvent()
	}
	return true
}

// RedoOneEvent redoes one event
func (eh *EventHandler) RedoOneEvent() {
	t := eh.RedoStack.Pop()
	if t == nil {
		return
	}

	if t.C.Num >= 0 && t.C.Num < len(eh.cursors) {
		eh.cursors[t.C.Num].Goto(t.C)
		eh.cursors[t.C.Num].NewTrailingWsY = t.C.NewTrailingWsY
	}

	// Modifies the text event
	eh.UndoTextEvent(t)

	eh.UndoStack.Push(t)
}

// updateTrailingWs updates the cursor's trailing whitespace status after a text event
func (eh *EventHandler) updateTrailingWs(t *TextEvent) {
	if len(t.Deltas) != 1 {
		return
	}
	text := t.Deltas[0].Text
	start := t.Deltas[0].Start
	end := t.Deltas[0].End

	// the delta of a replace event holds the removed text, so the added text
	// has to be read from the buffer
	linesAdded := end.Y - start.Y
	replacedWsOnly := true
	switch t.EventType {
	case TextEventRemove:
		linesAdded = -linesAdded
	case TextEventReplace:
		_, linesRemoved := util.TextExtent(text)
		linesAdded -= linesRemoved
		removed, _, _ := bytes.Cut(text, []byte{'\n'})
		replacedWsOnly = util.IsBytesWhitespace(removed)
		text = eh.buf.Substr(start, end)
	}

	c := eh.cursors[eh.active]
	isEol := func(loc Loc) bool {
		return loc.X == util.CharacterCount(eh.buf.LineBytes(loc.Y))
	}
	if t.EventType != TextEventRemove && c.Loc == end && isEol(end) {
		var addedTrailingWs bool
		addedAfterWs := false
		addedWsOnly := false
		if start.Y == end.Y {
			addedTrailingWs = util.HasTrailingWhitespace(text)
			addedWsOnly = util.IsBytesWhitespace(text)
			addedAfterWs = start.X > 0 && util.IsWhitespace(c.buf.RuneAt(Loc{start.X - 1, start.Y}))
		} else {
			lastnl := bytes.LastIndex(text, []byte{'\n'})
			addedTrailingWs = util.HasTrailingWhitespace(text[lastnl+1:])
		}

		if addedTrailingWs && !(addedAfterWs && addedWsOnly && replacedWsOnly) {
			c.NewTrailingWsY = c.Y
		} else if !addedTrailingWs {
			c.NewTrailingWsY = -1
		}
	} else if t.EventType == TextEventRemove && c.Loc == start && isEol(start) {
		removedAfterWs := util.HasTrailingWhitespace(eh.buf.LineBytes(start.Y))
		var removedWsOnly bool
		if start.Y == end.Y {
			removedWsOnly = util.IsBytesWhitespace(text)
		} else {
			firstnl := bytes.Index(text, []byte{'\n'})
			removedWsOnly = util.IsBytesWhitespace(text[:firstnl])
		}

		if removedAfterWs && !removedWsOnly {
			c.NewTrailingWsY = c.Y
		} else if !removedAfterWs {
			c.NewTrailingWsY = -1
		}
	} else if c.NewTrailingWsY != -1 && linesAdded != 0 && c.Loc.GreaterThan(start) &&
		c.Y == c.NewTrailingWsY+linesAdded {
		// The cursor still has its new trailingws
		// but its line number was shifted by insert or remove of lines above
		c.NewTrailingWsY = c.Y
	}
}
