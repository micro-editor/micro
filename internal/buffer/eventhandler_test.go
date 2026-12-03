package buffer

import (
	"strings"
	"testing"
	"time"

	"github.com/micro-editor/micro/v2/internal/config"
	ulua "github.com/micro-editor/micro/v2/internal/lua"
	"github.com/micro-editor/micro/v2/pkg/highlight"
	luar "layeh.com/gopher-luar"
)

// Insert

func TestInsertDeltaEndSingleLine(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)

	buf.Insert(Loc{5, 0}, ",")

	end := buf.UndoStack.Peek().Deltas[0].End
	expected := Loc{6, 0}
	if end != expected {
		t.Errorf("Expected end at %v, got %v", expected, end)
	}
}

func TestInsertDeltaEndMultiLine(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)

	buf.Insert(Loc{5, 0}, "\nbig\nwide")

	end := buf.UndoStack.Peek().Deltas[0].End
	expected := Loc{4, 2}
	if end != expected {
		t.Errorf("Expected end at %v, got %v", expected, end)
	}
}

func TestInsertDeltaEndTrailingNewline(t *testing.T) {
	buf := NewBufferFromString("world", "", BTDefault)

	buf.Insert(Loc{0, 0}, "hello\n")

	end := buf.UndoStack.Peek().Deltas[0].End
	expected := Loc{0, 1}
	if end != expected {
		t.Errorf("Expected end at %v, got %v", expected, end)
	}
}

// Remove

func TestRemoveWithinLine(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)

	buf.Remove(Loc{5, 0}, Loc{11, 0})

	expectedText := "hello"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text %q, got %q", expectedText, buf.Bytes())
	}

	removed := buf.UndoStack.Peek().Deltas[0].Text
	expectedRemoved := " world"
	if string(removed) != expectedRemoved {
		t.Errorf("Expected removed text %q, got %q", expectedRemoved, removed)
	}
}

func TestRemoveDeltaKeepsEndAndStoresText(t *testing.T) {
	buf := NewBufferFromString("ab\ncd\nef", "", BTDefault)

	buf.Remove(Loc{1, 0}, Loc{1, 2})

	delta := buf.UndoStack.Peek().Deltas[0]
	expected := Loc{1, 2}
	if delta.End != expected {
		t.Errorf("Expected end at %v, got %v", expected, delta.End)
	}

	expectedText := "b\ncd\ne"
	if string(delta.Text) != expectedText {
		t.Errorf("Expected removed text %q, got %q", expectedText, delta.Text)
	}
}

func TestRemoveNewlineJoinsLines(t *testing.T) {
	buf := NewBufferFromString("ab\ncd", "", BTDefault)

	buf.Remove(Loc{2, 0}, Loc{0, 1})

	expectedText := "abcd"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text %q, got %q", expectedText, buf.Bytes())
	}
}

func TestRemoveWholeLine(t *testing.T) {
	buf := NewBufferFromString("ab\ncd\nef", "", BTDefault)

	buf.Remove(Loc{0, 1}, Loc{0, 2})

	expectedText := "ab\nef"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text %q, got %q", expectedText, buf.Bytes())
	}
}

func TestRemoveLineContentKeepsEmptyLine(t *testing.T) {
	buf := NewBufferFromString("ab\ncd\nef", "", BTDefault)

	buf.Remove(Loc{0, 1}, Loc{2, 1})

	expectedText := "ab\n\nef"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text %q, got %q", expectedText, buf.Bytes())
	}
}

func TestRemoveWholeBuffer(t *testing.T) {
	buf := NewBufferFromString("ab\ncd", "", BTDefault)

	buf.Remove(buf.Start(), buf.End())

	if string(buf.Bytes()) != "" {
		t.Errorf("Expected empty buffer, got %q", buf.Bytes())
	}
	if buf.LinesNum() != 1 {
		t.Errorf("Expected 1 line, got %d", buf.LinesNum())
	}
}

// Replace

func TestReplaceDeltaEndSingleLine(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)

	buf.MultipleReplace([]Delta{{[]byte("there!"), Loc{6, 0}, Loc{11, 0}}})

	delta := buf.UndoStack.Peek().Deltas[0]
	expected := Loc{12, 0}
	if delta.End != expected {
		t.Errorf("Expected end at %v, got %v", expected, delta.End)
	}

	expectedText := "world"
	if string(delta.Text) != expectedText {
		t.Errorf("Expected removed text %q, got %q", expectedText, delta.Text)
	}
}

func TestReplaceDeltaEndEmptyText(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)

	buf.MultipleReplace([]Delta{{[]byte{}, Loc{5, 0}, Loc{11, 0}}})

	end := buf.UndoStack.Peek().Deltas[0].End
	expected := Loc{5, 0}
	if end != expected {
		t.Errorf("Expected end at %v, got %v", expected, end)
	}
}

func TestReplaceDeltaEndMultiLineWithSingleLine(t *testing.T) {
	buf := NewBufferFromString("abc\ndef\nghi", "", BTDefault)

	buf.MultipleReplace([]Delta{{[]byte("X"), Loc{2, 0}, Loc{2, 2}}})

	end := buf.UndoStack.Peek().Deltas[0].End
	expected := Loc{3, 0}
	if end != expected {
		t.Errorf("Expected end at %v, got %v", expected, end)
	}

	expectedText := "abXi"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text %q, got %q", expectedText, buf.Bytes())
	}
}

// Empty, out of range and rejected edits

func TestInsertIntoEmptyBuffer(t *testing.T) {
	buf := NewBufferFromString("", "", BTDefault)

	buf.Insert(Loc{0, 0}, "ab")

	end := buf.UndoStack.Peek().Deltas[0].End
	expected := Loc{2, 0}
	if end != expected {
		t.Errorf("Expected end at %v, got %v", expected, end)
	}

	buf.UndoOneEvent()
	if string(buf.Bytes()) != "" {
		t.Errorf("Expected empty buffer after undo, got %q", buf.Bytes())
	}
}

func TestInsertEmptyTextCreatesNoEvent(t *testing.T) {
	buf := NewBufferFromString("abc", "", BTDefault)

	buf.Insert(Loc{1, 0}, "")

	if buf.UndoStack.Len() != 0 {
		t.Errorf("Expected no event, got %d", buf.UndoStack.Len())
	}
}

func TestRemoveEmptyRangeCreatesNoEvent(t *testing.T) {
	buf := NewBufferFromString("abc", "", BTDefault)

	buf.Remove(Loc{1, 0}, Loc{1, 0})

	if buf.UndoStack.Len() != 0 {
		t.Errorf("Expected no event, got %d", buf.UndoStack.Len())
	}
}

func TestInsertDeltaEndAtBufferEnd(t *testing.T) {
	buf := NewBufferFromString("ab\ncð", "", BTDefault)

	buf.Insert(buf.End(), "x")

	end := buf.UndoStack.Peek().Deltas[0].End
	expected := Loc{3, 1}
	if end != expected {
		t.Errorf("Expected end at %v, got %v", expected, end)
	}
}

func TestInsertDeltaEndPastEndOfLine(t *testing.T) {
	buf := NewBufferFromString("ab\ncd", "", BTDefault)

	buf.Insert(Loc{9, 0}, "X")

	// the text is appended to the line, and the end is where it really is
	end := buf.UndoStack.Peek().Deltas[0].End
	expected := Loc{3, 0}
	if end != expected {
		t.Errorf("Expected end at %v, got %v", expected, end)
	}

	expectedText := "abX\ncd"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text %q, got %q", expectedText, buf.Bytes())
	}
}

func TestInsertPastLastLineIsClamped(t *testing.T) {
	buf := NewBufferFromString("ab", "", BTDefault)

	buf.Insert(Loc{0, 5}, "x")

	expectedText := "abx"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text %q, got %q", expectedText, buf.Bytes())
	}
}

func TestRemovePastLastLineIsClamped(t *testing.T) {
	buf := NewBufferFromString("ab\ncd", "", BTDefault)

	buf.Remove(Loc{1, 0}, Loc{0, 5})

	expectedText := "a"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text %q, got %q", expectedText, buf.Bytes())
	}
}

func TestReadonlyBufferIgnoresInsertAndRemove(t *testing.T) {
	buf := NewBufferFromString("abc", "", BTHelp)

	buf.Insert(Loc{0, 0}, "x")
	buf.Remove(Loc{0, 0}, Loc{2, 0})

	expectedText := "abc"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text %q, got %q", expectedText, buf.Bytes())
	}
}

// Unicode and line endings

func TestInsertDeltaEndAfterMultiByteCharacter(t *testing.T) {
	buf := NewBufferFromString("æð", "", BTDefault)

	buf.Insert(Loc{1, 0}, "x")

	// characters, not bytes
	end := buf.UndoStack.Peek().Deltas[0].End
	expected := Loc{2, 0}
	if end != expected {
		t.Errorf("Expected end at %v, got %v", expected, end)
	}
}

func TestInsertDeltaEndMultiByteLastLine(t *testing.T) {
	buf := NewBufferFromString("hello", "", BTDefault)

	buf.Insert(Loc{2, 0}, "æ\nðø")

	end := buf.UndoStack.Peek().Deltas[0].End
	expected := Loc{2, 1}
	if end != expected {
		t.Errorf("Expected end at %v, got %v", expected, end)
	}
}

func TestInsertDeltaEndCombiningMark(t *testing.T) {
	buf := NewBufferFromString("ab", "", BTDefault)

	buf.Insert(Loc{1, 0}, "é")

	// a combining mark belongs to the character before it
	end := buf.UndoStack.Peek().Deltas[0].End
	expected := Loc{2, 0}
	if end != expected {
		t.Errorf("Expected end at %v, got %v", expected, end)
	}
}

func TestInsertLoneCombiningMarkAtLineEnd(t *testing.T) {
	buf := NewBufferFromString("ab", "", BTDefault)
	cursor := NewCursor(buf, Loc{2, 0})
	buf.SetCursors([]*Cursor{cursor})

	buf.Insert(Loc{2, 0}, "́")

	expected := Loc{2, 0}
	end := buf.UndoStack.Peek().Deltas[0].End
	if end != expected {
		t.Errorf("Expected end at %v, got %v", expected, end)
	}
	if cursor.Loc != expected {
		t.Errorf("Expected cursor at %v, got %v", expected, cursor.Loc)
	}
}

func TestRemoveMultiByteCharacters(t *testing.T) {
	buf := NewBufferFromString("æðþx", "", BTDefault)

	buf.Remove(Loc{1, 0}, Loc{3, 0})

	expectedText := "æx"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text %q, got %q", expectedText, buf.Bytes())
	}

	removed := buf.UndoStack.Peek().Deltas[0].Text
	expectedRemoved := "ðþ"
	if string(removed) != expectedRemoved {
		t.Errorf("Expected removed text %q, got %q", expectedRemoved, removed)
	}
}

func TestRemoveCharacterWithCombiningMark(t *testing.T) {
	buf := NewBufferFromString("aéb", "", BTDefault)

	buf.Remove(Loc{1, 0}, Loc{2, 0})

	expectedText := "ab"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text %q, got %q", expectedText, buf.Bytes())
	}
}

func TestInsertDeltaEndCRLF(t *testing.T) {
	buf := NewBufferFromString("abc", "", BTDefault)

	buf.Insert(Loc{0, 0}, "AB\r\nCD")

	end := buf.UndoStack.Peek().Deltas[0].End
	expected := Loc{2, 1}
	if end != expected {
		t.Errorf("Expected end at %v, got %v", expected, end)
	}

	expectedText := "AB\nCDabc"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text %q, got %q", expectedText, buf.Bytes())
	}
}

func TestInsertDeltaEndLoneCR(t *testing.T) {
	buf := NewBufferFromString("abc", "", BTDefault)

	buf.Insert(Loc{0, 0}, "D\r")

	// without a following '\n', '\r' is an ordinary character
	end := buf.UndoStack.Peek().Deltas[0].End
	expected := Loc{2, 0}
	if end != expected {
		t.Errorf("Expected end at %v, got %v", expected, end)
	}
}

// Cursor relocation

func TestInsertMultiLineTextMovesCursorToNewLine(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)
	cursor := NewCursor(buf, Loc{8, 0})
	buf.SetCursors([]*Cursor{cursor})

	buf.Insert(Loc{5, 0}, "x\nyz")

	expected := Loc{5, 1}
	if cursor.Loc != expected {
		t.Errorf("Expected cursor at %v, got %v", expected, cursor.Loc)
	}
}

func TestInsertMultiByteTextMovesCursorByCharacters(t *testing.T) {
	buf := NewBufferFromString("hello", "", BTDefault)
	cursor := NewCursor(buf, Loc{5, 0})
	buf.SetCursors([]*Cursor{cursor})

	buf.Insert(Loc{0, 0}, "æð")

	expected := Loc{7, 0}
	if cursor.Loc != expected {
		t.Errorf("Expected cursor at %v, got %v", expected, cursor.Loc)
	}
}

func TestRemoveStartingAtCursorKeepsCursor(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)
	cursor := NewCursor(buf, Loc{3, 0})
	buf.SetCursors([]*Cursor{cursor})

	buf.Remove(Loc{3, 0}, Loc{6, 0})

	expected := Loc{3, 0}
	if cursor.Loc != expected {
		t.Errorf("Expected cursor at %v, got %v", expected, cursor.Loc)
	}
}

func TestRemoveEndingAtCursorMovesCursorToStart(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)
	cursor := NewCursor(buf, Loc{6, 0})
	buf.SetCursors([]*Cursor{cursor})

	buf.Remove(Loc{3, 0}, Loc{6, 0})

	expected := Loc{3, 0}
	if cursor.Loc != expected {
		t.Errorf("Expected cursor at %v, got %v", expected, cursor.Loc)
	}
}

func TestRemoveMultiByteTextMovesCursorByCharacters(t *testing.T) {
	buf := NewBufferFromString("æðhello", "", BTDefault)
	cursor := NewCursor(buf, Loc{7, 0})
	buf.SetCursors([]*Cursor{cursor})

	buf.Remove(Loc{0, 0}, Loc{2, 0})

	expected := Loc{5, 0}
	if cursor.Loc != expected {
		t.Errorf("Expected cursor at %v, got %v", expected, cursor.Loc)
	}
}

func TestRemoveMultiLineMovesCursorsInsideAndAfterRange(t *testing.T) {
	buf := NewBufferFromString("æbc\ndef\nghij\nkl", "", BTDefault)
	inside := NewCursor(buf, Loc{2, 1})
	endLine := NewCursor(buf, Loc{3, 2})
	below := NewCursor(buf, Loc{1, 3})
	buf.SetCursors([]*Cursor{inside, endLine, below})

	buf.Remove(Loc{1, 0}, Loc{1, 2})

	expectedInside := Loc{1, 0}
	if inside.Loc != expectedInside {
		t.Errorf("Expected inside cursor at %v, got %v", expectedInside, inside.Loc)
	}

	expectedEndLine := Loc{3, 0}
	if endLine.Loc != expectedEndLine {
		t.Errorf("Expected end line cursor at %v, got %v", expectedEndLine, endLine.Loc)
	}

	expectedBelow := Loc{1, 1}
	if below.Loc != expectedBelow {
		t.Errorf("Expected cursor below at %v, got %v", expectedBelow, below.Loc)
	}
}

// Cursor relocation through replace events

// MultipleReplace does not relocate cursors, so the cursors are placed after
// it. The first cursor is restored by undo, the others are relocated

func TestUndoReplaceMovesCursorBehindReplacement(t *testing.T) {
	buf := NewBufferFromString("hello world!", "", BTDefault)
	buf.MultipleReplace([]Delta{{[]byte("x"), Loc{6, 0}, Loc{11, 0}}})
	cursor := NewCursor(buf, Loc{8, 0})
	buf.SetCursors([]*Cursor{NewCursor(buf, Loc{0, 0}), cursor})

	buf.UndoOneEvent()

	expected := Loc{12, 0}
	if cursor.Loc != expected {
		t.Errorf("Expected cursor at %v, got %v", expected, cursor.Loc)
	}
}

func TestUndoReplaceKeepsCursorAtStart(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)
	buf.MultipleReplace([]Delta{{[]byte("x"), Loc{6, 0}, Loc{11, 0}}})
	cursor := NewCursor(buf, Loc{6, 0})
	buf.SetCursors([]*Cursor{NewCursor(buf, Loc{0, 0}), cursor})

	buf.UndoOneEvent()

	expected := Loc{6, 0}
	if cursor.Loc != expected {
		t.Errorf("Expected cursor at %v, got %v", expected, cursor.Loc)
	}
}

func TestUndoReplaceMovesCursorInsideReplacementToEnd(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)
	buf.MultipleReplace([]Delta{{[]byte("æðþ"), Loc{6, 0}, Loc{11, 0}}})
	cursor := NewCursor(buf, Loc{7, 0})
	buf.SetCursors([]*Cursor{NewCursor(buf, Loc{0, 0}), cursor})

	buf.UndoOneEvent()

	expected := Loc{11, 0}
	if cursor.Loc != expected {
		t.Errorf("Expected cursor at %v, got %v", expected, cursor.Loc)
	}
}

func TestUndoMultiLineReplaceMovesCursorsAfterReplacement(t *testing.T) {
	buf := NewBufferFromString("ab\ncd\nef", "", BTDefault)
	buf.MultipleReplace([]Delta{{[]byte("X"), Loc{1, 0}, Loc{1, 1}}})
	sameLine := NewCursor(buf, Loc{3, 0})
	below := NewCursor(buf, Loc{1, 1})
	buf.SetCursors([]*Cursor{NewCursor(buf, Loc{0, 0}), sameLine, below})

	buf.UndoOneEvent()

	expectedSameLine := Loc{2, 1}
	if sameLine.Loc != expectedSameLine {
		t.Errorf("Expected cursor at %v, got %v", expectedSameLine, sameLine.Loc)
	}

	expectedBelow := Loc{1, 2}
	if below.Loc != expectedBelow {
		t.Errorf("Expected cursor below at %v, got %v", expectedBelow, below.Loc)
	}
}

// Replace as a single event

func TestReplaceCreatesSingleEvent(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)

	buf.Replace(Loc{6, 0}, Loc{11, 0}, "Earth")

	if buf.UndoStack.Len() != 1 || buf.UndoStack.Peek().EventType != TextEventReplace {
		t.Errorf("Expected a single replace event, got %d events", buf.UndoStack.Len())
	}
}

func TestReplaceWithEmptyTextCreatesRemoveEvent(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)

	buf.Replace(Loc{5, 0}, Loc{11, 0}, "")

	eventType := buf.UndoStack.Peek().EventType
	if eventType != TextEventRemove {
		t.Errorf("Expected a remove event, got type %d", eventType)
	}
}

func TestReplaceEmptyRangeCreatesInsertEvent(t *testing.T) {
	buf := NewBufferFromString("hello", "", BTDefault)

	buf.Replace(Loc{5, 0}, Loc{5, 0}, " world")

	eventType := buf.UndoStack.Peek().EventType
	if eventType != TextEventInsert {
		t.Errorf("Expected an insert event, got type %d", eventType)
	}
}

func TestReplaceNothingWithNothingCreatesNoEvent(t *testing.T) {
	buf := NewBufferFromString("", "", BTDefault)

	buf.Replace(buf.Start(), buf.End(), "")

	if buf.UndoStack.Len() != 0 {
		t.Errorf("Expected no event, got %d", buf.UndoStack.Len())
	}
}

func TestReplaceReversedRange(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)

	buf.Replace(Loc{5, 0}, Loc{0, 0}, "bye")

	expectedText := "bye world"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text %q, got %q", expectedText, buf.Bytes())
	}
}

func TestReplacePastEndOfLine(t *testing.T) {
	// as typing at the end of a line does in overwrite mode
	buf := NewBufferFromString("ab\ncd", "", BTDefault)
	cursor := NewCursor(buf, Loc{2, 0})
	buf.SetCursors([]*Cursor{cursor})

	buf.Replace(Loc{2, 0}, Loc{3, 0}, "x")

	expectedText := "abx\ncd"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text %q, got %q", expectedText, buf.Bytes())
	}

	expected := Loc{3, 0}
	if cursor.Loc != expected {
		t.Errorf("Expected cursor at %v, got %v", expected, cursor.Loc)
	}
}

func TestReadonlyBufferIgnoresReplace(t *testing.T) {
	buf := NewBufferFromString("abc", "", BTHelp)

	buf.Replace(Loc{0, 0}, Loc{2, 0}, "x")

	expectedText := "abc"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text %q, got %q", expectedText, buf.Bytes())
	}
}

func TestReplaceMovesActiveCursorAtStartBehindText(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)
	cursor := NewCursor(buf, Loc{6, 0})
	buf.SetCursors([]*Cursor{cursor})

	buf.Replace(Loc{6, 0}, Loc{11, 0}, "Earth")

	expected := Loc{11, 0}
	if cursor.Loc != expected {
		t.Errorf("Expected cursor at %v, got %v", expected, cursor.Loc)
	}
}

func TestReplaceKeepsOtherCursorAtStart(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)
	other := NewCursor(buf, Loc{6, 0})
	buf.SetCursors([]*Cursor{NewCursor(buf, Loc{11, 0}), other})

	buf.Replace(Loc{6, 0}, Loc{11, 0}, "Earth")

	expected := Loc{6, 0}
	if other.Loc != expected {
		t.Errorf("Expected cursor at %v, got %v", expected, other.Loc)
	}
}

// https://github.com/micro-editor/micro/issues/4304
func TestReplaceAdjacentSelectionsKeepsBothCursors(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)
	first := makeCursorWithSelection(buf, 6, 0, 5, 0, 6, 0)
	second := makeCursorWithSelection(buf, 7, 0, 6, 0, 7, 0)
	buf.SetCursors([]*Cursor{first})
	buf.AddCursor(second)

	// replace each selection, as typing over them does
	for _, c := range buf.GetCursors() {
		buf.SetCurCursor(c.Num)
		buf.Replace(c.CurSelection[0], c.CurSelection[1], "ab")
	}
	buf.MergeCursors()

	if buf.NumCursors() != 2 {
		t.Fatalf("Expected 2 cursors, got %d", buf.NumCursors())
	}

	expectedFirst := Loc{7, 0}
	if first.Loc != expectedFirst {
		t.Errorf("Expected first cursor at %v, got %v", expectedFirst, first.Loc)
	}

	expectedSecond := Loc{9, 0}
	if second.Loc != expectedSecond {
		t.Errorf("Expected second cursor at %v, got %v", expectedSecond, second.Loc)
	}
}

func TestUndoRedoReplaceInOneStep(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)
	buf.Replace(Loc{6, 0}, Loc{11, 0}, "big\nEarth")

	buf.UndoOneEvent()
	expectedText := "hello world"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text %q after undo, got %q", expectedText, buf.Bytes())
	}

	buf.RedoOneEvent()
	expectedText = "hello big\nEarth"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text %q after redo, got %q", expectedText, buf.Bytes())
	}
}

func TestRedoReplaceMovesCursorWhichMadeIt(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)
	cursor := makeCursorWithSelection(buf, 6, 0, 6, 0, 11, 0)
	buf.SetCursors([]*Cursor{NewCursor(buf, Loc{0, 0})})
	buf.AddCursor(cursor)
	buf.SetCurCursor(1)
	buf.Replace(Loc{6, 0}, Loc{11, 0}, "Earth")
	buf.UndoOneEvent()
	buf.SetCurCursor(0)

	buf.RedoOneEvent()

	expected := Loc{11, 0}
	if cursor.Loc != expected {
		t.Errorf("Expected cursor at %v, got %v", expected, cursor.Loc)
	}
}

func TestUpdateTrailingWsReplaceMultiByteAtEOL(t *testing.T) {
	buf := NewBufferFromString("hællo wörld", "", BTDefault)
	cursor := NewCursor(buf, Loc{11, 0})
	buf.SetCursors([]*Cursor{cursor})

	buf.Replace(Loc{6, 0}, Loc{11, 0}, "test  ")

	if cursor.NewTrailingWsY != 0 {
		t.Errorf("Expected NewTrailingWsY 0, got %d", cursor.NewTrailingWsY)
	}
}

func TestUpdateTrailingWsReplaceWithSpaceAfterSpace(t *testing.T) {
	tests := []struct {
		text     string
		expected int
	}{
		// the space after "a" becomes trailing whitespace
		{"a b", 0},
		// it has already been trailing whitespace
		{"a  ", -1},
	}

	for _, test := range tests {
		buf := NewBufferFromString(test.text, "", BTDefault)
		cursor := NewCursor(buf, Loc{3, 0})
		buf.SetCursors([]*Cursor{cursor})

		buf.Replace(Loc{2, 0}, Loc{3, 0}, " ")

		if cursor.NewTrailingWsY != test.expected {
			t.Errorf("%q: Expected NewTrailingWsY %d, got %d", test.text, test.expected, cursor.NewTrailingWsY)
		}
	}
}

func TestUpdateTrailingWsLineShiftReplace(t *testing.T) {
	buf := NewBufferFromString("line1\nline2  ", "", BTDefault)
	cursor := NewCursor(buf, Loc{7, 1})
	cursor.NewTrailingWsY = 1
	buf.SetCursors([]*Cursor{cursor})

	buf.Replace(Loc{0, 0}, Loc{5, 0}, "new\nline")

	if cursor.NewTrailingWsY != 2 {
		t.Errorf("Expected NewTrailingWsY 2, got %d", cursor.NewTrailingWsY)
	}
}

// Selections

func TestInsertAtSelectionStartShiftsSelection(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)
	cursor := makeCursorWithSelection(buf, 5, 0, 2, 0, 5, 0)
	buf.SetCursors([]*Cursor{cursor})

	buf.Insert(Loc{2, 0}, "XX")

	expected := [2]Loc{{4, 0}, {7, 0}}
	if cursor.CurSelection != expected {
		t.Errorf("Expected selection %v, got %v", expected, cursor.CurSelection)
	}
}

func TestInsertInsideSelectionExtendsSelection(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)
	cursor := makeCursorWithSelection(buf, 8, 0, 2, 0, 8, 0)
	buf.SetCursors([]*Cursor{cursor})

	buf.Insert(Loc{5, 0}, "XX")

	expected := [2]Loc{{2, 0}, {10, 0}}
	if cursor.CurSelection != expected {
		t.Errorf("Expected selection %v, got %v", expected, cursor.CurSelection)
	}
	if cursor.OrigSelection != expected {
		t.Errorf("Expected original selection %v, got %v", expected, cursor.OrigSelection)
	}
}

func TestInsertNewlineInsideSelection(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)
	cursor := makeCursorWithSelection(buf, 8, 0, 2, 0, 8, 0)
	buf.SetCursors([]*Cursor{cursor})

	buf.Insert(Loc{5, 0}, "\n")

	expected := [2]Loc{{2, 0}, {3, 1}}
	if cursor.CurSelection != expected {
		t.Errorf("Expected selection %v, got %v", expected, cursor.CurSelection)
	}
}

func TestRemoveInsideSelectionShrinksSelection(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)
	cursor := makeCursorWithSelection(buf, 8, 0, 2, 0, 8, 0)
	buf.SetCursors([]*Cursor{cursor})

	buf.Remove(Loc{4, 0}, Loc{6, 0})

	expected := [2]Loc{{2, 0}, {6, 0}}
	if cursor.CurSelection != expected {
		t.Errorf("Expected selection %v, got %v", expected, cursor.CurSelection)
	}
}

func TestRemoveAroundSelectionCollapsesSelection(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)
	cursor := makeCursorWithSelection(buf, 6, 0, 4, 0, 6, 0)
	buf.SetCursors([]*Cursor{cursor})

	buf.Remove(Loc{2, 0}, Loc{8, 0})

	expected := [2]Loc{{2, 0}, {2, 0}}
	if cursor.CurSelection != expected {
		t.Errorf("Expected selection %v, got %v", expected, cursor.CurSelection)
	}
}

// Events with multiple deltas

func TestInsertEventStoresEndOfEachDelta(t *testing.T) {
	buf := NewBufferFromString("aaa\nbbb", "", BTDefault)
	event := &TextEvent{
		EventType: TextEventInsert,
		Deltas: []Delta{
			{Text: []byte("X"), Start: Loc{0, 0}},
			{Text: []byte("Y\nZ"), Start: Loc{1, 1}},
		},
	}

	ExecuteTextEvent(event, buf.SharedBuffer)

	expectedFirst := Loc{1, 0}
	if event.Deltas[0].End != expectedFirst {
		t.Errorf("Expected first end at %v, got %v", expectedFirst, event.Deltas[0].End)
	}

	expectedSecond := Loc{1, 2}
	if event.Deltas[1].End != expectedSecond {
		t.Errorf("Expected second end at %v, got %v", expectedSecond, event.Deltas[1].End)
	}
}

func TestMultipleReplaceReversesDeltas(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)

	buf.MultipleReplace([]Delta{
		{[]byte("Earth"), Loc{6, 0}, Loc{11, 0}},
		{[]byte("Hi"), Loc{0, 0}, Loc{5, 0}},
	})

	// the last applied delta comes first, so it is undone first
	deltas := buf.UndoStack.Peek().Deltas
	expectedFirst := Loc{2, 0}
	if deltas[0].End != expectedFirst || string(deltas[0].Text) != "hello" {
		t.Errorf("Expected 'hello' ending at %v, got %q ending at %v", expectedFirst, deltas[0].Text, deltas[0].End)
	}

	expectedSecond := Loc{11, 0}
	if deltas[1].End != expectedSecond || string(deltas[1].Text) != "world" {
		t.Errorf("Expected 'world' ending at %v, got %q ending at %v", expectedSecond, deltas[1].Text, deltas[1].End)
	}
}

// Undo and redo

func TestUndoRedoEmptyStacks(t *testing.T) {
	buf := NewBufferFromString("abc", "", BTDefault)

	if buf.Undo() {
		t.Errorf("Expected Undo to return false")
	}
	if buf.Redo() {
		t.Errorf("Expected Redo to return false")
	}
}

func TestUndoOneEventInReverseOrder(t *testing.T) {
	buf := NewBufferFromString("", "", BTDefault)
	buf.Insert(Loc{0, 0}, "a")
	buf.Insert(Loc{1, 0}, "b")

	buf.UndoOneEvent()
	if string(buf.Bytes()) != "a" {
		t.Errorf("Expected text %q, got %q", "a", buf.Bytes())
	}

	buf.UndoOneEvent()
	if string(buf.Bytes()) != "" {
		t.Errorf("Expected empty buffer, got %q", buf.Bytes())
	}
}

func TestUndoRedoMultiLineInsert(t *testing.T) {
	buf := NewBufferFromString("hello", "", BTDefault)

	buf.Insert(Loc{2, 0}, "æ\nðø")

	buf.UndoOneEvent()
	expectedText := "hello"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text %q after undo, got %q", expectedText, buf.Bytes())
	}

	buf.RedoOneEvent()
	expectedText = "heæ\nðøllo"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text %q after redo, got %q", expectedText, buf.Bytes())
	}
}

func TestUndoRedoMultiLineRemove(t *testing.T) {
	buf := NewBufferFromString("æbc\ndef\nghi", "", BTDefault)

	buf.Remove(Loc{1, 0}, Loc{1, 2})

	buf.UndoOneEvent()
	expectedText := "æbc\ndef\nghi"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text %q after undo, got %q", expectedText, buf.Bytes())
	}

	buf.RedoOneEvent()
	expectedText = "æhi"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text %q after redo, got %q", expectedText, buf.Bytes())
	}
}

func TestUndoInsertCRLF(t *testing.T) {
	buf := NewBufferFromString("abc", "", BTDefault)

	buf.Insert(Loc{1, 0}, "x\r\ny")
	buf.UndoOneEvent()

	expectedText := "abc"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text %q, got %q", expectedText, buf.Bytes())
	}
}

func TestUndoRedoMultipleReplace(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)

	buf.MultipleReplace([]Delta{
		{[]byte("Earth"), Loc{6, 0}, Loc{11, 0}},
		{[]byte("Hi"), Loc{0, 0}, Loc{5, 0}},
	})

	buf.UndoOneEvent()
	expectedText := "hello world"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text %q after undo, got %q", expectedText, buf.Bytes())
	}

	buf.RedoOneEvent()
	expectedText = "Hi Earth"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text %q after redo, got %q", expectedText, buf.Bytes())
	}
}

func TestUndoRedoGroupsEventsCloseInTime(t *testing.T) {
	buf := NewBufferFromString("", "", BTDefault)
	buf.Insert(Loc{0, 0}, "a")
	buf.UndoStack.Peek().Time = time.Unix(10, 0)
	buf.Insert(Loc{1, 0}, "b")
	buf.UndoStack.Peek().Time = time.Unix(10, 1)

	buf.Undo()
	if string(buf.Bytes()) != "" {
		t.Errorf("Expected empty buffer after undo, got %q", buf.Bytes())
	}

	buf.Redo()
	if string(buf.Bytes()) != "ab" {
		t.Errorf("Expected text %q after redo, got %q", "ab", buf.Bytes())
	}
}

func TestUndoRedoSeparatesEventsFarApartInTime(t *testing.T) {
	buf := NewBufferFromString("", "", BTDefault)
	buf.Insert(Loc{0, 0}, "a")
	buf.UndoStack.Peek().Time = time.Unix(10, 0)
	buf.Insert(Loc{1, 0}, "b")
	buf.UndoStack.Peek().Time = time.Unix(20, 0)

	buf.Undo()
	if string(buf.Bytes()) != "a" {
		t.Errorf("Expected text %q after first undo, got %q", "a", buf.Bytes())
	}

	buf.Undo()
	buf.Redo()
	if string(buf.Bytes()) != "a" {
		t.Errorf("Expected text %q after redo, got %q", "a", buf.Bytes())
	}
}

func TestNewEditClearsRedoStack(t *testing.T) {
	buf := NewBufferFromString("abc", "", BTDefault)
	buf.Insert(Loc{0, 0}, "x")
	buf.UndoOneEvent()

	buf.Insert(Loc{0, 0}, "y")

	if buf.RedoStack.Len() != 0 {
		t.Errorf("Expected empty redo stack, got %d events", buf.RedoStack.Len())
	}
}

func TestUndoRedoRestoresCursor(t *testing.T) {
	buf := NewBufferFromString("hello", "", BTDefault)
	cursor := NewCursor(buf, Loc{5, 0})
	buf.SetCursors([]*Cursor{cursor})
	buf.Insert(Loc{5, 0}, " world")

	buf.UndoOneEvent()
	expected := Loc{5, 0}
	if cursor.Loc != expected {
		t.Errorf("Expected cursor at %v after undo, got %v", expected, cursor.Loc)
	}

	buf.RedoOneEvent()
	expected = Loc{11, 0}
	if cursor.Loc != expected {
		t.Errorf("Expected cursor at %v after redo, got %v", expected, cursor.Loc)
	}
}

func TestUndoRemoveRestoresSelection(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)
	cursor := makeCursorWithSelection(buf, 11, 0, 6, 0, 11, 0)
	buf.SetCursors([]*Cursor{cursor})
	buf.Remove(Loc{6, 0}, Loc{11, 0})

	buf.UndoOneEvent()

	expected := [2]Loc{{6, 0}, {11, 0}}
	if cursor.CurSelection != expected {
		t.Errorf("Expected selection %v, got %v", expected, cursor.CurSelection)
	}
}

func TestUndoRestoresActiveCursor(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)
	first := NewCursor(buf, Loc{0, 0})
	second := NewCursor(buf, Loc{5, 0})
	buf.SetCursors([]*Cursor{first})
	buf.AddCursor(second)
	buf.SetCurCursor(1)
	buf.Remove(Loc{0, 0}, Loc{5, 0})

	buf.UndoOneEvent()

	expected := Loc{5, 0}
	if second.Loc != expected {
		t.Errorf("Expected cursor at %v, got %v", expected, second.Loc)
	}
}

// ApplyDiff

func TestApplyDiff(t *testing.T) {
	buf := NewBufferFromString("hello\nwörld\n", "", BTDefault)

	buf.ApplyDiff("hallo\nwörld!\nbye\n")

	expectedText := "hallo\nwörld!\nbye\n"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text %q, got %q", expectedText, buf.Bytes())
	}
}

func TestUndoApplyDiff(t *testing.T) {
	buf := NewBufferFromString("hello\nwörld\n", "", BTDefault)
	buf.ApplyDiff("hallo\nwörld!\nbye\n")

	for buf.UndoStack.Len() > 0 {
		buf.UndoOneEvent()
	}

	expectedText := "hello\nwörld\n"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text %q, got %q", expectedText, buf.Bytes())
	}
}

func TestApplyDiffMovesCursor(t *testing.T) {
	buf := NewBufferFromString("world", "", BTDefault)
	cursor := NewCursor(buf, Loc{5, 0})
	buf.SetCursors([]*Cursor{cursor})

	buf.ApplyDiff("hello world")

	expected := Loc{11, 0}
	if cursor.Loc != expected {
		t.Errorf("Expected cursor at %v, got %v", expected, cursor.Loc)
	}
}

// Side effects on the buffer

func TestEditMarksBufferModified(t *testing.T) {
	buf := NewBufferFromString("abc", "", BTDefault)
	buf.ModifiedThisFrame = false

	buf.Insert(Loc{0, 0}, "x")

	if !buf.ModifiedThisFrame || !buf.Modified() {
		t.Errorf("Expected buffer to be marked as modified")
	}
}

func TestInsertNewlineClearsLineMatches(t *testing.T) {
	// a bare LineArray, because a Buffer highlights the lines again
	la := NewLineArray(4, FFAuto, strings.NewReader("abcd"))
	la.SetMatch(0, highlight.LineMatch{0: 1})

	la.insert(Loc{2, 0}, []byte("\n"))

	if la.Match(0) != nil || la.Match(1) != nil {
		t.Errorf("Expected no matches, got %v and %v", la.Match(0), la.Match(1))
	}
}

// Events vetoed by a plugin

// loadPlugin registers a plugin defined by the Lua code in src, which has to
// create a table with the name of the plugin. It returns a function which
// unloads the plugin again
func loadPlugin(t *testing.T, name, src string) func() {
	if err := ulua.L.DoString(src); err != nil {
		t.Fatal(err)
	}

	plugins := config.Plugins
	unload := func() { config.Plugins = plugins }
	config.Plugins = append(plugins, &config.Plugin{Name: name, Loaded: true})
	t.Cleanup(unload)
	return unload
}

// loadVetoPlugin loads a plugin which vetoes every text event
func loadVetoPlugin(t *testing.T) func() {
	return loadPlugin(t, "veto", `veto = {}
		function veto.onBeforeTextEvent(buf, event)
			return false
		end`)
}

func TestVetoedInsertKeepsTextAndCursor(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)
	cursor := NewCursor(buf, Loc{5, 0})
	buf.SetCursors([]*Cursor{cursor})
	loadVetoPlugin(t)

	buf.Insert(Loc{5, 0}, "XYZ")

	expectedText := "hello world"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text %q, got %q", expectedText, buf.Bytes())
	}

	expected := Loc{5, 0}
	if cursor.Loc != expected {
		t.Errorf("Expected cursor at %v, got %v", expected, cursor.Loc)
	}
}

func TestVetoedRemoveKeepsTextAndSelection(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)
	cursor := makeCursorWithSelection(buf, 11, 0, 6, 0, 11, 0)
	buf.SetCursors([]*Cursor{cursor})
	loadVetoPlugin(t)

	buf.Remove(Loc{0, 0}, Loc{6, 0})

	expectedText := "hello world"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text %q, got %q", expectedText, buf.Bytes())
	}

	expected := [2]Loc{{6, 0}, {11, 0}}
	if cursor.CurSelection != expected {
		t.Errorf("Expected selection %v, got %v", expected, cursor.CurSelection)
	}
}

func TestVetoedMultipleReplaceKeepsText(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)
	loadVetoPlugin(t)

	buf.MultipleReplace([]Delta{{[]byte("Earth"), Loc{6, 0}, Loc{11, 0}}})

	expectedText := "hello world"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text %q, got %q", expectedText, buf.Bytes())
	}
	if buf.UndoStack.Len() != 0 {
		t.Errorf("Expected empty undo stack, got %d events", buf.UndoStack.Len())
	}
}

func TestUndoAfterVetoedInsertUndoesPreviousEdit(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)
	buf.Insert(Loc{0, 0}, "> ")
	unload := loadVetoPlugin(t)
	buf.Insert(Loc{5, 0}, "XYZ")
	unload()

	buf.UndoOneEvent()

	expectedText := "hello world"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text %q, got %q", expectedText, buf.Bytes())
	}
}

func TestVetoedEventKeepsRedoStack(t *testing.T) {
	buf := NewBufferFromString("abc", "", BTDefault)
	buf.Insert(Loc{0, 0}, "x")
	buf.UndoOneEvent()
	unload := loadVetoPlugin(t)
	buf.Insert(Loc{0, 0}, "y")
	unload()

	buf.RedoOneEvent()

	expectedText := "xabc"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text %q, got %q", expectedText, buf.Bytes())
	}
}

// Notifying plugins after events

// loadRecordPlugin loads a plugin which records every applied text event as
// "type deltas textlength endX,endY;", the last two of the first delta. It
// returns a function which returns the record
func loadRecordPlugin(t *testing.T) func() string {
	loadPlugin(t, "record", `record = {log = ""}
		function record.onAfterTextEvent(buf, event)
			local d = event.Deltas[1]
			record.log = record.log .. string.format("%d %d %d %d,%d;",
				event.EventType, #event.Deltas, #d.Text, d.End.X, d.End.Y)
		end`)

	return func() string {
		record := ulua.L.GetGlobal("record")
		return ulua.L.GetField(record, "log").String()
	}
}

func TestOnAfterTextEventRunsForInsert(t *testing.T) {
	buf := NewBufferFromString("hello", "", BTDefault)
	record := loadRecordPlugin(t)

	buf.Insert(Loc{5, 0}, "\nworld")

	expected := "1 1 6 5,1;"
	if record() != expected {
		t.Errorf("Expected %q, got %q", expected, record())
	}
}

func TestOnAfterTextEventSeesRemovedTextOfReplace(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)
	record := loadRecordPlugin(t)

	buf.Replace(Loc{6, 0}, Loc{11, 0}, "you")

	expected := "0 1 5 9,0;"
	if record() != expected {
		t.Errorf("Expected %q, got %q", expected, record())
	}
}

func TestOnAfterTextEventRunsForUndoAndRedo(t *testing.T) {
	buf := NewBufferFromString("", "", BTDefault)
	buf.Insert(Loc{0, 0}, "ab")
	record := loadRecordPlugin(t)

	buf.UndoOneEvent()
	buf.RedoOneEvent()

	expected := "-1 1 2 2,0;1 1 2 2,0;"
	if record() != expected {
		t.Errorf("Expected %q, got %q", expected, record())
	}
}

func TestOnAfterTextEventRunsOnceForMultipleReplace(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)
	record := loadRecordPlugin(t)

	buf.MultipleReplace([]Delta{
		{[]byte("Earth"), Loc{6, 0}, Loc{11, 0}},
		{[]byte("Hi"), Loc{0, 0}, Loc{5, 0}},
	})

	expected := "0 2 5 2,0;"
	if record() != expected {
		t.Errorf("Expected %q, got %q", expected, record())
	}
}

func TestOnAfterTextEventSeesRelocatedCursor(t *testing.T) {
	buf := NewBufferFromString("hello", "", BTDefault)
	cursor := NewCursor(buf, Loc{5, 0})
	buf.SetCursors([]*Cursor{cursor})
	ulua.L.SetGlobal("testCursor", luar.New(ulua.L, cursor))
	loadPlugin(t, "follow", `follow = {}
		function follow.onAfterTextEvent(buf, event)
			follow.x = testCursor.X
		end`)

	buf.Insert(Loc{0, 0}, "> ")

	x := ulua.L.GetField(ulua.L.GetGlobal("follow"), "x").String()
	if x != "7" {
		t.Errorf("Expected cursor column 7 in the callback, got %s", x)
	}
}

func TestOnAfterTextEventEditsAreIgnoredForUndoAndRedo(t *testing.T) {
	buf := NewBufferFromString("abc", "", BTDefault)
	ulua.L.SetGlobal("editBuffer", luar.New(ulua.L, func() { buf.Insert(Loc{0, 0}, "#") }))
	// The number of edits is limited, since undo would not end otherwise if
	// they were not ignored
	loadPlugin(t, "edit", `edit = {active = false, count = 0}
		function edit.onAfterTextEvent(buf, event)
			if edit.active or edit.count >= 100 then return end
			edit.active = true
			edit.count = edit.count + 1
			editBuffer()
			edit.active = false
		end`)

	buf.Insert(Loc{3, 0}, "x")
	buf.Insert(Loc{5, 0}, "y")

	edited := "##abcxy"
	if string(buf.Bytes()) != edited {
		t.Fatalf("Expected text %q, got %q", edited, buf.Bytes())
	}

	for i := 0; i < 2; i++ {
		for buf.UndoStack.Len() > 0 {
			buf.Undo()
		}
		if string(buf.Bytes()) != "abc" {
			t.Errorf("Expected text %q after undo, got %q", "abc", buf.Bytes())
		}

		for buf.RedoStack.Len() > 0 {
			buf.Redo()
		}
		if string(buf.Bytes()) != edited {
			t.Errorf("Expected text %q after redo, got %q", edited, buf.Bytes())
		}
	}

	buf.Insert(Loc{7, 0}, "z")

	expectedText := "###abcxyz"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text %q, got %q", expectedText, buf.Bytes())
	}
}

func TestOnAfterTextEventSkippedForVetoedEvent(t *testing.T) {
	buf := NewBufferFromString("hello", "", BTDefault)
	record := loadRecordPlugin(t)
	loadVetoPlugin(t)

	buf.Insert(Loc{0, 0}, "x")
	buf.MultipleReplace([]Delta{{[]byte("x"), Loc{0, 0}, Loc{1, 0}}})

	if record() != "" {
		t.Errorf("Expected no calls, got %q", record())
	}
}

// Regressions: the end of a replacement containing newlines

func TestReplaceDeltaEndMultiLineText(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)

	buf.MultipleReplace([]Delta{{[]byte("x\ny"), Loc{6, 0}, Loc{11, 0}}})

	end := buf.UndoStack.Peek().Deltas[0].End
	expected := Loc{1, 1}
	if end != expected {
		t.Errorf("Expected end at %v, got %v", expected, end)
	}
}

func TestUndoRedoMultiLineReplace(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)

	buf.MultipleReplace([]Delta{{[]byte("x\ny"), Loc{6, 0}, Loc{11, 0}}})

	buf.UndoOneEvent()
	expectedText := "hello world"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text %q after undo, got %q", expectedText, buf.Bytes())
	}

	buf.RedoOneEvent()
	expectedText = "hello x\ny"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text %q after redo, got %q", expectedText, buf.Bytes())
	}
}

func TestUndoMultipleMultiLineReplacements(t *testing.T) {
	buf := NewBufferFromString("one two\nthree", "", BTDefault)

	buf.MultipleReplace([]Delta{
		{[]byte("x\ny"), Loc{0, 1}, Loc{5, 1}},
		{[]byte("a\nb"), Loc{4, 0}, Loc{7, 0}},
	})

	buf.UndoOneEvent()
	expectedText := "one two\nthree"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text %q, got %q", expectedText, buf.Bytes())
	}
}
