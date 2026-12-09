package buffer

import (
	"testing"
)

func makeCursorWithSelection(b *Buffer, locX, locY, selStartX, selStartY, selEndX, selEndY int) *Cursor {
	c := NewCursor(b, Loc{locX, locY})
	c.CurSelection = [2]Loc{{selStartX, selStartY}, {selEndX, selEndY}}
	c.OrigSelection = [2]Loc{{selStartX, selStartY}, {selEndX, selEndY}}
	return c
}

func TestInsertTextMoveCursorAfter(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)
	cursor := NewCursor(buf, Loc{5, 0})
	buf.SetCursors([]*Cursor{cursor})

	buf.Insert(Loc{0, 0}, "Hi ")

	expected := Loc{8, 0}
	if cursor.Loc != expected {
		t.Errorf("Expected cursor at %v, got %v", expected, cursor.Loc)
	}

	expectedText := "Hi hello world"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text '%s', got '%s'", expectedText, string(buf.Bytes()))
	}
}

func TestInsertTextMoveCursorBefore(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)
	cursor := NewCursor(buf, Loc{5, 0})
	buf.SetCursors([]*Cursor{cursor})

	buf.Insert(Loc{6, 0}, "Hi ")

	expected := Loc{5, 0}
	if cursor.Loc != expected {
		t.Errorf("Expected cursor at %v, got %v", expected, cursor.Loc)
	}

	expectedText := "hello Hi world"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text '%s', got '%s'", expectedText, string(buf.Bytes()))
	}
}

func TestInsertMultiLineText(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)
	cursor := NewCursor(buf, Loc{6, 0})
	buf.SetCursors([]*Cursor{cursor})

	buf.Insert(Loc{0, 0}, "line1\nline2\n")

	expected := Loc{6, 2}
	if cursor.Loc != expected {
		t.Errorf("Expected cursor at %v, got %v", expected, cursor.Loc)
	}

	expectedText := "line1\nline2\nhello world"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text '%s', got '%s'", expectedText, string(buf.Bytes()))
	}
}

func TestRemoveTextMoveCursorAfter(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)
	cursor := NewCursor(buf, Loc{11, 0})
	buf.SetCursors([]*Cursor{cursor})

	buf.Remove(Loc{0, 0}, Loc{6, 0})

	expected := Loc{5, 0}
	if cursor.Loc != expected {
		t.Errorf("Expected cursor at %v, got %v", expected, cursor.Loc)
	}

	expectedText := "world"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text '%s', got '%s'", expectedText, string(buf.Bytes()))
	}
}

func TestRemoveTextMoveCursorBefore(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)
	cursor := NewCursor(buf, Loc{5, 0})
	buf.SetCursors([]*Cursor{cursor})

	buf.Remove(Loc{6, 0}, Loc{11, 0})

	expected := Loc{5, 0}
	if cursor.Loc != expected {
		t.Errorf("Expected cursor at %v, got %v", expected, cursor.Loc)
	}

	expectedText := "hello "
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text '%s', got '%s'", expectedText, string(buf.Bytes()))
	}
}

func TestRemoveMultiLineText(t *testing.T) {
	buf := NewBufferFromString("line1\nline2\nline3", "", BTDefault)
	cursor := NewCursor(buf, Loc{5, 2})
	buf.SetCursors([]*Cursor{cursor})

	buf.Remove(Loc{0, 0}, Loc{0, 2})

	expected := Loc{5, 0}
	if cursor.Loc != expected {
		t.Errorf("Expected cursor at %v, got %v", expected, cursor.Loc)
	}

	expectedText := "line3"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text '%s', got '%s'", expectedText, string(buf.Bytes()))
	}
}

func TestReplaceSingleLineText(t *testing.T) {
	buf := NewBufferFromString("hello world test", "", BTDefault)
	cursor := NewCursor(buf, Loc{16, 0})
	buf.SetCursors([]*Cursor{cursor})

	buf.Replace(Loc{6, 0}, Loc{11, 0}, "everyone")

	expected := Loc{19, 0}
	if cursor.Loc != expected {
		t.Errorf("Expected cursor at %v, got %v", expected, cursor.Loc)
	}

	expectedText := "hello everyone test"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text '%s', got '%s'", expectedText, string(buf.Bytes()))
	}
}

func TestReplaceSingleLineWithMultiLine(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)
	cursor := NewCursor(buf, Loc{11, 0})
	buf.SetCursors([]*Cursor{cursor})

	buf.Replace(Loc{6, 0}, Loc{11, 0}, "beautiful\nnew world")

	expected := Loc{9, 1}
	if cursor.Loc != expected {
		t.Errorf("Expected cursor at %v, got %v", expected, cursor.Loc)
	}

	expectedText := "hello beautiful\nnew world"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text '%s', got '%s'", expectedText, string(buf.Bytes()))
	}
}

func TestReplaceMultiLineWithSingleLine(t *testing.T) {
	buf := NewBufferFromString("hello\nbeautiful\nworld", "", BTDefault)
	cursor := NewCursor(buf, Loc{5, 2})
	buf.SetCursors([]*Cursor{cursor})

	buf.Replace(Loc{5, 0}, Loc{0, 2}, " ")

	expected := Loc{11, 0}
	if cursor.Loc != expected {
		t.Errorf("Expected cursor at %v, got %v", expected, cursor.Loc)
	}

	expectedText := "hello world"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text '%s', got '%s'", expectedText, string(buf.Bytes()))
	}
}

func TestReplaceMultiLineWithMultiLine(t *testing.T) {
	buf := NewBufferFromString("line1\nline2\nline3\nline4", "", BTDefault)
	cursor := NewCursor(buf, Loc{5, 3})
	buf.SetCursors([]*Cursor{cursor})

	buf.Replace(Loc{0, 1}, Loc{0, 3}, "new\nmiddle")

	expected := Loc{11, 2}
	if cursor.Loc != expected {
		t.Errorf("Expected cursor at %v, got %v", expected, cursor.Loc)
	}

	expectedText := "line1\nnew\nmiddleline4"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text '%s', got '%s'", expectedText, string(buf.Bytes()))
	}
}

func TestReplaceCursorBefore(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)
	cursor := NewCursor(buf, Loc{11, 0})
	buf.SetCursors([]*Cursor{cursor})

	buf.Replace(Loc{0, 0}, Loc{5, 0}, "Hi")

	expected := Loc{8, 0}
	if cursor.Loc != expected {
		t.Errorf("Expected cursor at %v, got %v", expected, cursor.Loc)
	}

	expectedText := "Hi world"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text '%s', got '%s'", expectedText, string(buf.Bytes()))
	}
}

func TestInsertWithSelection(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)
	cursor := makeCursorWithSelection(buf, 11, 0, 6, 0, 11, 0)
	buf.SetCursors([]*Cursor{cursor})

	buf.Insert(Loc{0, 0}, "Hi ")

	expectedLoc := Loc{14, 0}
	if cursor.Loc != expectedLoc {
		t.Errorf("Expected cursor.Loc at %v, got %v", expectedLoc, cursor.Loc)
	}

	expectedSelStart := Loc{9, 0}
	expectedSelEnd := Loc{14, 0}
	if cursor.CurSelection[0] != expectedSelStart || cursor.CurSelection[1] != expectedSelEnd {
		t.Errorf("Expected selection [%v,%v], got [%v,%v]",
			expectedSelStart, expectedSelEnd, cursor.CurSelection[0], cursor.CurSelection[1])
	}

	expectedText := "Hi hello world"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text '%s', got '%s'", expectedText, string(buf.Bytes()))
	}
}

func TestRemoveWithSelection(t *testing.T) {
	buf := NewBufferFromString("hello world test", "", BTDefault)
	cursor := makeCursorWithSelection(buf, 16, 0, 12, 0, 16, 0)
	buf.SetCursors([]*Cursor{cursor})

	buf.Remove(Loc{0, 0}, Loc{6, 0})

	expectedLoc := Loc{10, 0}
	if cursor.Loc != expectedLoc {
		t.Errorf("Expected cursor.Loc at %v, got %v", expectedLoc, cursor.Loc)
	}

	expectedSelStart := Loc{6, 0}
	expectedSelEnd := Loc{10, 0}
	if cursor.CurSelection[0] != expectedSelStart || cursor.CurSelection[1] != expectedSelEnd {
		t.Errorf("Expected selection [%v,%v], got [%v,%v]",
			expectedSelStart, expectedSelEnd, cursor.CurSelection[0], cursor.CurSelection[1])
	}

	expectedText := "world test"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text '%s', got '%s'", expectedText, string(buf.Bytes()))
	}
}

func TestReplaceWithSelection(t *testing.T) {
	buf := NewBufferFromString("hello world test", "", BTDefault)
	cursor := makeCursorWithSelection(buf, 16, 0, 12, 0, 16, 0)
	buf.SetCursors([]*Cursor{cursor})

	buf.Replace(Loc{0, 0}, Loc{5, 0}, "Hi")

	expectedLoc := Loc{13, 0}
	if cursor.Loc != expectedLoc {
		t.Errorf("Expected cursor.Loc at %v, got %v", expectedLoc, cursor.Loc)
	}

	expectedSelStart := Loc{9, 0}
	expectedSelEnd := Loc{13, 0}
	if cursor.CurSelection[0] != expectedSelStart || cursor.CurSelection[1] != expectedSelEnd {
		t.Errorf("Expected selection [%v,%v], got [%v,%v]",
			expectedSelStart, expectedSelEnd, cursor.CurSelection[0], cursor.CurSelection[1])
	}

	expectedText := "Hi world test"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text '%s', got '%s'", expectedText, string(buf.Bytes()))
	}
}

func TestReplaceOverlappingSelection(t *testing.T) {
	buf := NewBufferFromString("0123456789abcdefghijkLMNOPQrstuvwxyz", "", BTDefault)
	cursor := makeCursorWithSelection(buf, 27, 0, 21, 0, 27, 0)
	buf.SetCursors([]*Cursor{cursor})

	buf.Replace(Loc{20, 0}, Loc{23, 0}, "ABCDE")

	expectedLoc := Loc{29, 0}
	if cursor.Loc != expectedLoc {
		t.Errorf("Expected cursor.Loc at %v, got %v", expectedLoc, cursor.Loc)
	}

	expectedSelStart := Loc{25, 0}
	expectedSelEnd := Loc{29, 0}
	if cursor.CurSelection[0] != expectedSelStart || cursor.CurSelection[1] != expectedSelEnd {
		t.Errorf("Expected selection [%v,%v], got [%v,%v]",
			expectedSelStart, expectedSelEnd, cursor.CurSelection[0], cursor.CurSelection[1])
	}

	expectedText := "0123456789abcdefghijABCDENOPQrstuvwxyz"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text '%s', got '%s'", expectedText, string(buf.Bytes()))
	}
}

func TestReplaceSelectedTextCollapsesSelection(t *testing.T) {
	buf := NewBufferFromString("hello world test", "", BTDefault)

	cursor := makeCursorWithSelection(buf, 11, 0, 6, 0, 11, 0)
	buf.SetCursors([]*Cursor{cursor})

	buf.Replace(Loc{6, 0}, Loc{11, 0}, "X")

	t.Logf("After replace: cursor.Loc=%v, selection=[%v,%v]",
		cursor.Loc, cursor.CurSelection[0], cursor.CurSelection[1])

	expectedLoc := Loc{7, 0}
	if cursor.Loc != expectedLoc {
		t.Errorf("Expected cursor at %v, got %v", expectedLoc, cursor.Loc)
	}

	expectedSelStart := Loc{7, 0}
	expectedSelEnd := Loc{7, 0}
	if cursor.CurSelection[0] != expectedSelStart || cursor.CurSelection[1] != expectedSelEnd {
		t.Errorf("Expected selection [%v,%v], got [%v,%v]",
			expectedSelStart, expectedSelEnd, cursor.CurSelection[0], cursor.CurSelection[1])
	}

	expectedText := "hello X test"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text '%s', got '%s'", expectedText, string(buf.Bytes()))
	}
}

func TestInsertMultipleCursorsSameLine(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)
	cursor1 := NewCursor(buf, Loc{5, 0})
	cursor2 := NewCursor(buf, Loc{11, 0})
	buf.SetCursors([]*Cursor{cursor1, cursor2})

	buf.Insert(Loc{0, 0}, "Hi ")

	expectedLoc1 := Loc{8, 0}
	if cursor1.Loc != expectedLoc1 {
		t.Errorf("Expected cursor1 at %v, got %v", expectedLoc1, cursor1.Loc)
	}

	expectedLoc2 := Loc{14, 0}
	if cursor2.Loc != expectedLoc2 {
		t.Errorf("Expected cursor2 at %v, got %v", expectedLoc2, cursor2.Loc)
	}

	expectedText := "Hi hello world"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text '%s', got '%s'", expectedText, string(buf.Bytes()))
	}
}

func TestInsertMultipleCursorsBeforeAndAfter(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)
	cursor1 := NewCursor(buf, Loc{3, 0})
	cursor2 := NewCursor(buf, Loc{9, 0})
	buf.SetCursors([]*Cursor{cursor1, cursor2})

	buf.Insert(Loc{6, 0}, "big ")

	expectedLoc1 := Loc{3, 0}
	if cursor1.Loc != expectedLoc1 {
		t.Errorf("Expected cursor1 at %v, got %v", expectedLoc1, cursor1.Loc)
	}

	expectedLoc2 := Loc{13, 0}
	if cursor2.Loc != expectedLoc2 {
		t.Errorf("Expected cursor2 at %v, got %v", expectedLoc2, cursor2.Loc)
	}

	expectedText := "hello big world"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text '%s', got '%s'", expectedText, string(buf.Bytes()))
	}
}

func TestInsertMultipleCursorsDifferentLines(t *testing.T) {
	buf := NewBufferFromString("line1\nline2\nline3", "", BTDefault)
	cursor1 := NewCursor(buf, Loc{5, 0})
	cursor2 := NewCursor(buf, Loc{5, 1})
	cursor3 := NewCursor(buf, Loc{5, 2})
	buf.SetCursors([]*Cursor{cursor1, cursor2, cursor3})

	buf.Insert(Loc{0, 0}, "START ")

	expectedLoc1 := Loc{11, 0}
	if cursor1.Loc != expectedLoc1 {
		t.Errorf("Expected cursor1 at %v, got %v", expectedLoc1, cursor1.Loc)
	}

	expectedLoc2 := Loc{5, 1}
	if cursor2.Loc != expectedLoc2 {
		t.Errorf("Expected cursor2 at %v, got %v", expectedLoc2, cursor2.Loc)
	}

	expectedLoc3 := Loc{5, 2}
	if cursor3.Loc != expectedLoc3 {
		t.Errorf("Expected cursor3 at %v, got %v", expectedLoc3, cursor3.Loc)
	}

	expectedText := "START line1\nline2\nline3"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text '%s', got '%s'", expectedText, string(buf.Bytes()))
	}
}

func TestInsertMultipleCursorsMultilineText(t *testing.T) {
	buf := NewBufferFromString("hello\nworld", "", BTDefault)
	cursor1 := NewCursor(buf, Loc{5, 0})
	cursor2 := NewCursor(buf, Loc{5, 1})
	buf.SetCursors([]*Cursor{cursor1, cursor2})

	buf.Insert(Loc{0, 0}, "A\nB\n")

	expectedLoc1 := Loc{5, 2}
	if cursor1.Loc != expectedLoc1 {
		t.Errorf("Expected cursor1 at %v, got %v", expectedLoc1, cursor1.Loc)
	}

	expectedLoc2 := Loc{5, 3}
	if cursor2.Loc != expectedLoc2 {
		t.Errorf("Expected cursor2 at %v, got %v", expectedLoc2, cursor2.Loc)
	}

	expectedText := "A\nB\nhello\nworld"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text '%s', got '%s'", expectedText, string(buf.Bytes()))
	}
}

func TestInsertMultipleCursorsWithSelections(t *testing.T) {
	buf := NewBufferFromString("hello world test", "", BTDefault)
	cursor1 := makeCursorWithSelection(buf, 5, 0, 0, 0, 5, 0)
	cursor2 := makeCursorWithSelection(buf, 11, 0, 6, 0, 11, 0)
	buf.SetCursors([]*Cursor{cursor1, cursor2})

	buf.Insert(Loc{0, 0}, ">> ")

	expectedLoc1 := Loc{8, 0}
	if cursor1.Loc != expectedLoc1 {
		t.Errorf("Expected cursor1 at %v, got %v", expectedLoc1, cursor1.Loc)
	}
	expectedSel1 := [2]Loc{{3, 0}, {8, 0}}
	if cursor1.CurSelection != expectedSel1 {
		t.Errorf("Expected cursor1 selection %v, got %v", expectedSel1, cursor1.CurSelection)
	}

	expectedLoc2 := Loc{14, 0}
	if cursor2.Loc != expectedLoc2 {
		t.Errorf("Expected cursor2 at %v, got %v", expectedLoc2, cursor2.Loc)
	}
	expectedSel2 := [2]Loc{{9, 0}, {14, 0}}
	if cursor2.CurSelection != expectedSel2 {
		t.Errorf("Expected cursor2 selection %v, got %v", expectedSel2, cursor2.CurSelection)
	}

	expectedText := ">> hello world test"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text '%s', got '%s'", expectedText, string(buf.Bytes()))
	}
}

func TestRemoveMultipleCursorsSameLine(t *testing.T) {
	buf := NewBufferFromString("hello world test", "", BTDefault)
	cursor1 := NewCursor(buf, Loc{6, 0})
	cursor2 := NewCursor(buf, Loc{16, 0})
	buf.SetCursors([]*Cursor{cursor1, cursor2})

	buf.Remove(Loc{6, 0}, Loc{12, 0})

	expectedLoc1 := Loc{6, 0}
	if cursor1.Loc != expectedLoc1 {
		t.Errorf("Expected cursor1 at %v, got %v", expectedLoc1, cursor1.Loc)
	}

	expectedLoc2 := Loc{10, 0}
	if cursor2.Loc != expectedLoc2 {
		t.Errorf("Expected cursor2 at %v, got %v", expectedLoc2, cursor2.Loc)
	}

	expectedText := "hello test"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text '%s', got '%s'", expectedText, string(buf.Bytes()))
	}
}

func TestRemoveMultipleCursorsBeforeAndAfter(t *testing.T) {
	buf := NewBufferFromString("hello world test", "", BTDefault)
	cursor1 := NewCursor(buf, Loc{3, 0})
	cursor2 := NewCursor(buf, Loc{8, 0})
	cursor3 := NewCursor(buf, Loc{16, 0})
	buf.SetCursors([]*Cursor{cursor1, cursor2, cursor3})

	buf.Remove(Loc{0, 0}, Loc{6, 0})

	expectedLoc1 := Loc{0, 0}
	if cursor1.Loc != expectedLoc1 {
		t.Errorf("Expected cursor1 at %v, got %v", expectedLoc1, cursor1.Loc)
	}

	expectedLoc2 := Loc{2, 0}
	if cursor2.Loc != expectedLoc2 {
		t.Errorf("Expected cursor2 at %v, got %v", expectedLoc2, cursor2.Loc)
	}

	expectedLoc3 := Loc{10, 0}
	if cursor3.Loc != expectedLoc3 {
		t.Errorf("Expected cursor3 at %v, got %v", expectedLoc3, cursor3.Loc)
	}

	expectedText := "world test"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text '%s', got '%s'", expectedText, string(buf.Bytes()))
	}
}

func TestRemoveMultipleCursorsDifferentLines(t *testing.T) {
	buf := NewBufferFromString("line1\nline2\nline3\nline4", "", BTDefault)
	cursor1 := NewCursor(buf, Loc{5, 0})
	cursor2 := NewCursor(buf, Loc{5, 1})
	cursor3 := NewCursor(buf, Loc{5, 2})
	cursor4 := NewCursor(buf, Loc{5, 3})
	buf.SetCursors([]*Cursor{cursor1, cursor2, cursor3, cursor4})

	buf.Remove(Loc{0, 1}, Loc{0, 3})

	expectedLoc1 := Loc{5, 0}
	if cursor1.Loc != expectedLoc1 {
		t.Errorf("Expected cursor1 at %v, got %v", expectedLoc1, cursor1.Loc)
	}

	expectedLoc2 := Loc{0, 1}
	if cursor2.Loc != expectedLoc2 {
		t.Errorf("Expected cursor2 at %v, got %v", expectedLoc2, cursor2.Loc)
	}

	expectedLoc3 := Loc{0, 1}
	if cursor3.Loc != expectedLoc3 {
		t.Errorf("Expected cursor3 at %v, got %v", expectedLoc3, cursor3.Loc)
	}

	expectedLoc4 := Loc{5, 1}
	if cursor4.Loc != expectedLoc4 {
		t.Errorf("Expected cursor4 at %v, got %v", expectedLoc4, cursor4.Loc)
	}

	expectedText := "line1\nline4"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text '%s', got '%s'", expectedText, string(buf.Bytes()))
	}
}

func TestRemoveMultipleCursorsMultiline(t *testing.T) {
	buf := NewBufferFromString("hello\nworld\ntest\nmore", "", BTDefault)
	cursor1 := NewCursor(buf, Loc{3, 0})
	cursor2 := NewCursor(buf, Loc{3, 2})
	cursor3 := NewCursor(buf, Loc{4, 3})
	buf.SetCursors([]*Cursor{cursor1, cursor2, cursor3})

	buf.Remove(Loc{2, 0}, Loc{2, 2})

	expectedLoc1 := Loc{2, 0}
	if cursor1.Loc != expectedLoc1 {
		t.Errorf("Expected cursor1 at %v, got %v", expectedLoc1, cursor1.Loc)
	}

	expectedLoc2 := Loc{3, 0}
	if cursor2.Loc != expectedLoc2 {
		t.Errorf("Expected cursor2 at %v, got %v", expectedLoc2, cursor2.Loc)
	}

	expectedLoc3 := Loc{4, 1}
	if cursor3.Loc != expectedLoc3 {
		t.Errorf("Expected cursor3 at %v, got %v", expectedLoc3, cursor3.Loc)
	}

	expectedText := "hest\nmore"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text '%s', got '%s'", expectedText, string(buf.Bytes()))
	}
}

func TestRemoveMultipleCursorsWithSelections(t *testing.T) {
	buf := NewBufferFromString("hello world test end", "", BTDefault)
	cursor1 := makeCursorWithSelection(buf, 5, 0, 0, 0, 5, 0)
	cursor2 := makeCursorWithSelection(buf, 16, 0, 12, 0, 16, 0)
	buf.SetCursors([]*Cursor{cursor1, cursor2})

	buf.Remove(Loc{0, 0}, Loc{6, 0})

	expectedLoc1 := Loc{0, 0}
	if cursor1.Loc != expectedLoc1 {
		t.Errorf("Expected cursor1 at %v, got %v", expectedLoc1, cursor1.Loc)
	}
	expectedSel1 := [2]Loc{{0, 0}, {0, 0}}
	if cursor1.CurSelection != expectedSel1 {
		t.Errorf("Expected cursor1 selection %v, got %v", expectedSel1, cursor1.CurSelection)
	}

	expectedLoc2 := Loc{10, 0}
	if cursor2.Loc != expectedLoc2 {
		t.Errorf("Expected cursor2 at %v, got %v", expectedLoc2, cursor2.Loc)
	}
	expectedSel2 := [2]Loc{{6, 0}, {10, 0}}
	if cursor2.CurSelection != expectedSel2 {
		t.Errorf("Expected cursor2 selection %v, got %v", expectedSel2, cursor2.CurSelection)
	}

	expectedText := "world test end"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text '%s', got '%s'", expectedText, string(buf.Bytes()))
	}
}

func TestReplaceMultipleCursorsSameLine(t *testing.T) {
	buf := NewBufferFromString("hello world test", "", BTDefault)
	cursor1 := NewCursor(buf, Loc{5, 0})
	cursor2 := NewCursor(buf, Loc{11, 0})
	cursor3 := NewCursor(buf, Loc{16, 0})
	buf.SetCursors([]*Cursor{cursor1, cursor2, cursor3})

	buf.Replace(Loc{6, 0}, Loc{11, 0}, "everyone")

	expectedLoc1 := Loc{5, 0}
	if cursor1.Loc != expectedLoc1 {
		t.Errorf("Expected cursor1 at %v, got %v", expectedLoc1, cursor1.Loc)
	}

	expectedLoc2 := Loc{14, 0}
	if cursor2.Loc != expectedLoc2 {
		t.Errorf("Expected cursor2 at %v, got %v", expectedLoc2, cursor2.Loc)
	}

	expectedLoc3 := Loc{19, 0}
	if cursor3.Loc != expectedLoc3 {
		t.Errorf("Expected cursor3 at %v, got %v", expectedLoc3, cursor3.Loc)
	}

	expectedText := "hello everyone test"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text '%s', got '%s'", expectedText, string(buf.Bytes()))
	}
}

func TestReplaceMultipleCursorsDifferentLines(t *testing.T) {
	buf := NewBufferFromString("line1\nline2\nline3", "", BTDefault)
	cursor1 := NewCursor(buf, Loc{5, 0})
	cursor2 := NewCursor(buf, Loc{5, 1})
	cursor3 := NewCursor(buf, Loc{5, 2})
	buf.SetCursors([]*Cursor{cursor1, cursor2, cursor3})

	buf.Replace(Loc{0, 0}, Loc{5, 0}, "FIRST")

	expectedLoc1 := Loc{5, 0}
	if cursor1.Loc != expectedLoc1 {
		t.Errorf("Expected cursor1 at %v, got %v", expectedLoc1, cursor1.Loc)
	}

	expectedLoc2 := Loc{5, 1}
	if cursor2.Loc != expectedLoc2 {
		t.Errorf("Expected cursor2 at %v, got %v", expectedLoc2, cursor2.Loc)
	}

	expectedLoc3 := Loc{5, 2}
	if cursor3.Loc != expectedLoc3 {
		t.Errorf("Expected cursor3 at %v, got %v", expectedLoc3, cursor3.Loc)
	}

	expectedText := "FIRST\nline2\nline3"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text '%s', got '%s'", expectedText, string(buf.Bytes()))
	}
}

func TestReplaceMultipleCursorsMultilineToSingleLine(t *testing.T) {
	buf := NewBufferFromString("line1\nline2\nline3\nline4", "", BTDefault)
	cursor1 := NewCursor(buf, Loc{3, 0})
	cursor2 := NewCursor(buf, Loc{3, 1})
	cursor3 := NewCursor(buf, Loc{3, 2})
	cursor4 := NewCursor(buf, Loc{3, 3})
	buf.SetCursors([]*Cursor{cursor1, cursor2, cursor3, cursor4})

	buf.Replace(Loc{0, 0}, Loc{0, 2}, "REPLACED")

	expectedLoc1 := Loc{8, 0}
	if cursor1.Loc != expectedLoc1 {
		t.Errorf("Expected cursor1 at %v, got %v", expectedLoc1, cursor1.Loc)
	}

	expectedLoc2 := Loc{8, 0}
	if cursor2.Loc != expectedLoc2 {
		t.Errorf("Expected cursor2 at %v, got %v", expectedLoc2, cursor2.Loc)
	}

	expectedLoc3 := Loc{11, 0}
	if cursor3.Loc != expectedLoc3 {
		t.Errorf("Expected cursor3 at %v, got %v", expectedLoc3, cursor3.Loc)
	}

	expectedLoc4 := Loc{3, 1}
	if cursor4.Loc != expectedLoc4 {
		t.Errorf("Expected cursor4 at %v, got %v", expectedLoc4, cursor4.Loc)
	}

	expectedText := "REPLACEDline3\nline4"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text '%s', got '%s'", expectedText, string(buf.Bytes()))
	}
}

func TestReplaceMultipleCursorsSingleLineToMultiline(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)
	cursor1 := NewCursor(buf, Loc{5, 0})
	cursor2 := NewCursor(buf, Loc{11, 0})
	buf.SetCursors([]*Cursor{cursor1, cursor2})

	buf.Replace(Loc{6, 0}, Loc{11, 0}, "new\ntext")

	expectedLoc1 := Loc{5, 0}
	if cursor1.Loc != expectedLoc1 {
		t.Errorf("Expected cursor1 at %v, got %v", expectedLoc1, cursor1.Loc)
	}

	expectedLoc2 := Loc{4, 1}
	if cursor2.Loc != expectedLoc2 {
		t.Errorf("Expected cursor2 at %v, got %v", expectedLoc2, cursor2.Loc)
	}

	expectedText := "hello new\ntext"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text '%s', got '%s'", expectedText, string(buf.Bytes()))
	}
}

func TestReplaceMultipleCursorsWithSelections(t *testing.T) {
	buf := NewBufferFromString("hello world test end", "", BTDefault)
	cursor1 := makeCursorWithSelection(buf, 5, 0, 0, 0, 5, 0)
	cursor2 := makeCursorWithSelection(buf, 16, 0, 12, 0, 16, 0)
	cursor3 := makeCursorWithSelection(buf, 20, 0, 17, 0, 20, 0)
	buf.SetCursors([]*Cursor{cursor1, cursor2, cursor3})

	buf.Replace(Loc{6, 0}, Loc{12, 0}, "XX")

	expectedLoc1 := Loc{5, 0}
	if cursor1.Loc != expectedLoc1 {
		t.Errorf("Expected cursor1 at %v, got %v", expectedLoc1, cursor1.Loc)
	}
	expectedSel1 := [2]Loc{{0, 0}, {5, 0}}
	if cursor1.CurSelection != expectedSel1 {
		t.Errorf("Expected cursor1 selection %v, got %v", expectedSel1, cursor1.CurSelection)
	}

	expectedLoc2 := Loc{12, 0}
	if cursor2.Loc != expectedLoc2 {
		t.Errorf("Expected cursor2 at %v, got %v", expectedLoc2, cursor2.Loc)
	}
	expectedSel2 := [2]Loc{{8, 0}, {12, 0}}
	if cursor2.CurSelection != expectedSel2 {
		t.Errorf("Expected cursor2 selection %v, got %v", expectedSel2, cursor2.CurSelection)
	}

	expectedLoc3 := Loc{16, 0}
	if cursor3.Loc != expectedLoc3 {
		t.Errorf("Expected cursor3 at %v, got %v", expectedLoc3, cursor3.Loc)
	}
	expectedSel3 := [2]Loc{{13, 0}, {16, 0}}
	if cursor3.CurSelection != expectedSel3 {
		t.Errorf("Expected cursor3 selection %v, got %v", expectedSel3, cursor3.CurSelection)
	}

	expectedText := "hello XXtest end"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text '%s', got '%s'", expectedText, string(buf.Bytes()))
	}
}

func TestReplaceMultipleCursorsComplexMultiline(t *testing.T) {
	buf := NewBufferFromString("A\nB\nC\nD\nE", "", BTDefault)
	cursor1 := NewCursor(buf, Loc{1, 0})
	cursor2 := NewCursor(buf, Loc{1, 2})
	cursor3 := NewCursor(buf, Loc{1, 4})
	buf.SetCursors([]*Cursor{cursor1, cursor2, cursor3})

	buf.Replace(Loc{0, 1}, Loc{0, 3}, "X\nY\nZ\n")

	expectedLoc1 := Loc{1, 0}
	if cursor1.Loc != expectedLoc1 {
		t.Errorf("Expected cursor1 at %v, got %v", expectedLoc1, cursor1.Loc)
	}

	expectedLoc2 := Loc{0, 4}
	if cursor2.Loc != expectedLoc2 {
		t.Errorf("Expected cursor2 at %v, got %v", expectedLoc2, cursor2.Loc)
	}

	expectedLoc3 := Loc{1, 5}
	if cursor3.Loc != expectedLoc3 {
		t.Errorf("Expected cursor3 at %v, got %v", expectedLoc3, cursor3.Loc)
	}

	expectedText := "A\nX\nY\nZ\nD\nE"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text '%s', got '%s'", expectedText, string(buf.Bytes()))
	}
}

func TestMultipleCursorsInsertAtSameLocation(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)
	cursor1 := NewCursor(buf, Loc{6, 0})
	cursor2 := NewCursor(buf, Loc{6, 0})
	cursor3 := NewCursor(buf, Loc{11, 0})
	buf.SetCursors([]*Cursor{cursor1, cursor2, cursor3})

	buf.Insert(Loc{6, 0}, "BIG ")

	expectedLoc := Loc{10, 0}
	if cursor1.Loc != expectedLoc {
		t.Errorf("Expected cursor1 at %v, got %v", expectedLoc, cursor1.Loc)
	}
	if cursor2.Loc != expectedLoc {
		t.Errorf("Expected cursor2 at %v, got %v", expectedLoc, cursor2.Loc)
	}

	expectedLoc3 := Loc{15, 0}
	if cursor3.Loc != expectedLoc3 {
		t.Errorf("Expected cursor3 at %v, got %v", expectedLoc3, cursor3.Loc)
	}

	expectedText := "hello BIG world"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text '%s', got '%s'", expectedText, string(buf.Bytes()))
	}
}

func TestMultipleCursorsRemoveAcrossCursors(t *testing.T) {
	buf := NewBufferFromString("0123456789", "", BTDefault)
	cursor1 := NewCursor(buf, Loc{2, 0})
	cursor2 := NewCursor(buf, Loc{5, 0})
	cursor3 := NewCursor(buf, Loc{8, 0})
	buf.SetCursors([]*Cursor{cursor1, cursor2, cursor3})

	buf.Remove(Loc{3, 0}, Loc{7, 0})

	expectedLoc1 := Loc{2, 0}
	if cursor1.Loc != expectedLoc1 {
		t.Errorf("Expected cursor1 at %v, got %v", expectedLoc1, cursor1.Loc)
	}

	expectedLoc2 := Loc{3, 0}
	if cursor2.Loc != expectedLoc2 {
		t.Errorf("Expected cursor2 at %v, got %v", expectedLoc2, cursor2.Loc)
	}

	expectedLoc3 := Loc{4, 0}
	if cursor3.Loc != expectedLoc3 {
		t.Errorf("Expected cursor3 at %v, got %v", expectedLoc3, cursor3.Loc)
	}

	expectedText := "012789"
	if string(buf.Bytes()) != expectedText {
		t.Errorf("Expected text '%s', got '%s'", expectedText, string(buf.Bytes()))
	}
}

func TestUpdateTrailingWsInsertAtEOL(t *testing.T) {
	buf := NewBufferFromString("hello", "", BTDefault)
	cursor := NewCursor(buf, Loc{5, 0})
	buf.SetCursors([]*Cursor{cursor})

	buf.Insert(Loc{5, 0}, "  ")

	if cursor.NewTrailingWsY != 0 {
		t.Errorf("Expected NewTrailingWsY to be 0, got %d", cursor.NewTrailingWsY)
	}
}

func TestUpdateTrailingWsInsertNonWsAtEOL(t *testing.T) {
	buf := NewBufferFromString("hello", "", BTDefault)
	cursor := NewCursor(buf, Loc{5, 0})
	buf.SetCursors([]*Cursor{cursor})

	buf.Insert(Loc{5, 0}, "world")

	if cursor.NewTrailingWsY != -1 {
		t.Errorf("Expected NewTrailingWsY to be -1, got %d", cursor.NewTrailingWsY)
	}
}

func TestUpdateTrailingWsInsertTextWithTrailingWs(t *testing.T) {
	buf := NewBufferFromString("hello", "", BTDefault)
	cursor := NewCursor(buf, Loc{5, 0})
	buf.SetCursors([]*Cursor{cursor})

	buf.Insert(Loc{5, 0}, " world  ")

	if cursor.NewTrailingWsY != 0 {
		t.Errorf("Expected NewTrailingWsY to be 0, got %d", cursor.NewTrailingWsY)
	}
}

func TestUpdateTrailingWsInsertWsOnlyAfterWs(t *testing.T) {
	buf := NewBufferFromString("hello ", "", BTDefault)
	cursor := NewCursor(buf, Loc{6, 0})
	buf.SetCursors([]*Cursor{cursor})

	buf.Insert(Loc{6, 0}, "  ")

	if cursor.NewTrailingWsY != -1 {
		t.Errorf("Expected NewTrailingWsY to be -1 (ws-only after ws), got %d", cursor.NewTrailingWsY)
	}
}

func TestUpdateTrailingWsInsertMultiLineAtEOL(t *testing.T) {
	buf := NewBufferFromString("hello", "", BTDefault)
	cursor := NewCursor(buf, Loc{5, 0})
	buf.SetCursors([]*Cursor{cursor})

	buf.Insert(Loc{5, 0}, "\nworld  ")

	if cursor.NewTrailingWsY != 1 {
		t.Errorf("Expected NewTrailingWsY to be 1, got %d", cursor.NewTrailingWsY)
	}
}

func TestUpdateTrailingWsInsertMultiLineWithoutTrailingWs(t *testing.T) {
	buf := NewBufferFromString("hello", "", BTDefault)
	cursor := NewCursor(buf, Loc{5, 0})
	buf.SetCursors([]*Cursor{cursor})

	buf.Insert(Loc{5, 0}, "\nworld")

	if cursor.NewTrailingWsY != -1 {
		t.Errorf("Expected NewTrailingWsY to be -1, got %d", cursor.NewTrailingWsY)
	}
}

func TestUpdateTrailingWsRemoveAtEOLLeavingTrailingWs(t *testing.T) {
	buf := NewBufferFromString("hello  world", "", BTDefault)
	cursor := NewCursor(buf, Loc{7, 0})
	buf.SetCursors([]*Cursor{cursor})

	buf.Remove(Loc{7, 0}, Loc{12, 0})

	if cursor.NewTrailingWsY != 0 {
		t.Errorf("Expected NewTrailingWsY to be 0, got %d", cursor.NewTrailingWsY)
	}
}

func TestUpdateTrailingWsRemoveAtEOLNoTrailingWs(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)
	cursor := NewCursor(buf, Loc{5, 0})
	buf.SetCursors([]*Cursor{cursor})

	buf.Remove(Loc{5, 0}, Loc{11, 0})

	if cursor.NewTrailingWsY != -1 {
		t.Errorf("Expected NewTrailingWsY to be -1, got %d", cursor.NewTrailingWsY)
	}
}

func TestUpdateTrailingWsRemoveWsOnlyAtEOLLeavingNoTrailingWs(t *testing.T) {
	buf := NewBufferFromString("hello world  ", "", BTDefault)
	cursor := NewCursor(buf, Loc{11, 0})
	buf.SetCursors([]*Cursor{cursor})

	buf.Remove(Loc{11, 0}, Loc{13, 0})

	if cursor.NewTrailingWsY != -1 {
		t.Errorf("Expected NewTrailingWsY to be -1 (removed ws-only), got %d", cursor.NewTrailingWsY)
	}
}

func TestUpdateTrailingWsRemoveWsOnlyAtEOLLeavingTrailingWs(t *testing.T) {
	buf := NewBufferFromString("hello world  ", "", BTDefault)
	cursor := NewCursor(buf, Loc{13, 0})
	cursor.NewTrailingWsY = 0
	buf.SetCursors([]*Cursor{cursor})

	buf.Remove(Loc{12, 0}, Loc{13, 0})

	if cursor.NewTrailingWsY != 0 {
		t.Errorf("Expected NewTrailingWsY to stay 0 (ws-only removal leaving trailing ws), got %d", cursor.NewTrailingWsY)
	}
}

func TestUpdateTrailingWsRemoveMultiLineAtEOL(t *testing.T) {
	buf := NewBufferFromString("hello  \nworld\ntest", "", BTDefault)
	cursor := NewCursor(buf, Loc{7, 0})
	buf.SetCursors([]*Cursor{cursor})

	buf.Remove(Loc{7, 0}, Loc{5, 1})

	if cursor.NewTrailingWsY != -1 {
		t.Errorf("Expected NewTrailingWsY to be -1 (removed with newline immediately), got %d", cursor.NewTrailingWsY)
	}
}

func TestUpdateTrailingWsRemoveMultiLineNonWsAtEOL(t *testing.T) {
	buf := NewBufferFromString("hello world\nmore\ntest", "", BTDefault)
	cursor := NewCursor(buf, Loc{11, 0})
	buf.SetCursors([]*Cursor{cursor})

	buf.Remove(Loc{7, 0}, Loc{4, 1})

	if cursor.NewTrailingWsY != -1 {
		t.Errorf("Expected NewTrailingWsY to be -1, got %d", cursor.NewTrailingWsY)
	}
}

func TestUpdateTrailingWsRemoveMultiLineRevealTrailingWs(t *testing.T) {
	buf := NewBufferFromString("hello  text\nmore", "", BTDefault)
	cursor := NewCursor(buf, Loc{7, 0})
	buf.SetCursors([]*Cursor{cursor})

	buf.Remove(Loc{7, 0}, Loc{4, 1})

	if cursor.NewTrailingWsY != 0 {
		t.Errorf("Expected NewTrailingWsY to be 0 (revealed trailing ws by removing non-ws), got %d", cursor.NewTrailingWsY)
	}
}

func TestUpdateTrailingWsRemoveMultiLineWsOnlyAtEOL(t *testing.T) {
	buf := NewBufferFromString("hello  \n  \nworld", "", BTDefault)
	cursor := NewCursor(buf, Loc{7, 0})
	buf.SetCursors([]*Cursor{cursor})

	buf.Remove(Loc{7, 0}, Loc{0, 2})

	if cursor.NewTrailingWsY != -1 {
		t.Errorf("Expected NewTrailingWsY to be -1 (removed ws-only multiline), got %d", cursor.NewTrailingWsY)
	}
}

func TestUpdateTrailingWsInsertNotAtEOL(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)
	cursor := NewCursor(buf, Loc{5, 0})
	buf.SetCursors([]*Cursor{cursor})

	buf.Insert(Loc{5, 0}, "  ")

	if cursor.NewTrailingWsY != -1 {
		t.Errorf("Expected NewTrailingWsY to be -1 (not at EOL), got %d", cursor.NewTrailingWsY)
	}
}

func TestUpdateTrailingWsLineShiftInsert(t *testing.T) {
	buf := NewBufferFromString("line1\nline2  \nline3", "", BTDefault)
	cursor := NewCursor(buf, Loc{7, 1})
	cursor.NewTrailingWsY = 1
	buf.SetCursors([]*Cursor{cursor})

	buf.Insert(Loc{0, 0}, "newline\n")

	if cursor.NewTrailingWsY != 2 {
		t.Errorf("Expected NewTrailingWsY to shift to 2, got %d", cursor.NewTrailingWsY)
	}
}

func TestUpdateTrailingWsLineShiftRemove(t *testing.T) {
	buf := NewBufferFromString("line1\nline2\nline3  \nline4", "", BTDefault)
	cursor := NewCursor(buf, Loc{7, 2})
	cursor.NewTrailingWsY = 2
	buf.SetCursors([]*Cursor{cursor})

	buf.Remove(Loc{0, 0}, Loc{0, 1})

	if cursor.NewTrailingWsY != 1 {
		t.Errorf("Expected NewTrailingWsY to shift to 1, got %d", cursor.NewTrailingWsY)
	}
}

func TestUpdateTrailingWsCursorNotAtEOL(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)
	cursor := NewCursor(buf, Loc{5, 0})
	buf.SetCursors([]*Cursor{cursor})

	buf.Insert(Loc{11, 0}, "  ")

	if cursor.NewTrailingWsY != -1 {
		t.Errorf("Expected NewTrailingWsY to be -1 (cursor not at EOL), got %d", cursor.NewTrailingWsY)
	}
}

func TestUpdateTrailingWsMultipleCursors(t *testing.T) {
	buf := NewBufferFromString("line1\nline2", "", BTDefault)
	cursor1 := NewCursor(buf, Loc{5, 0})
	cursor2 := NewCursor(buf, Loc{5, 1})
	buf.SetCursors([]*Cursor{cursor1, cursor2})

	buf.EventHandler.active = 0
	buf.Insert(Loc{5, 0}, "  ")

	if cursor1.NewTrailingWsY != 0 {
		t.Errorf("Expected cursor1 NewTrailingWsY to be 0, got %d", cursor1.NewTrailingWsY)
	}
	if cursor2.NewTrailingWsY != -1 {
		t.Errorf("Expected cursor2 NewTrailingWsY to be -1, got %d", cursor2.NewTrailingWsY)
	}
}

func TestUpdateTrailingWsReplaceAddingTrailingWs(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)
	cursor := NewCursor(buf, Loc{11, 0})
	buf.SetCursors([]*Cursor{cursor})

	buf.Replace(Loc{6, 0}, Loc{11, 0}, "test  ")

	if cursor.NewTrailingWsY != 0 {
		t.Errorf("Expected NewTrailingWsY to be 0 (replace added trailing ws), got %d", cursor.NewTrailingWsY)
	}
}

func TestUpdateTrailingWsReplaceRemovingTrailingWs(t *testing.T) {
	buf := NewBufferFromString("hello world  ", "", BTDefault)
	cursor := NewCursor(buf, Loc{13, 0})
	buf.SetCursors([]*Cursor{cursor})

	buf.Replace(Loc{6, 0}, Loc{13, 0}, "test")

	if cursor.NewTrailingWsY != -1 {
		t.Errorf("Expected NewTrailingWsY to be -1 (replace removed trailing ws), got %d", cursor.NewTrailingWsY)
	}
}

func TestUpdateTrailingWsReplacePreservingTrailingWs(t *testing.T) {
	buf := NewBufferFromString("hello world  ", "", BTDefault)
	cursor := NewCursor(buf, Loc{13, 0})
	buf.SetCursors([]*Cursor{cursor})

	buf.Replace(Loc{6, 0}, Loc{11, 0}, "test")

	if cursor.NewTrailingWsY != -1 {
		t.Errorf("Expected NewTrailingWsY to be -1 (cursor not at insert end), got %d", cursor.NewTrailingWsY)
	}
}

func TestUpdateTrailingWsReplaceMultiLineWithTrailingWs(t *testing.T) {
	buf := NewBufferFromString("hello world\nmore text", "", BTDefault)
	cursor := NewCursor(buf, Loc{11, 0})
	buf.SetCursors([]*Cursor{cursor})

	buf.Replace(Loc{6, 0}, Loc{4, 1}, "test  ")

	if cursor.NewTrailingWsY != -1 {
		t.Errorf("Expected NewTrailingWsY to be -1 (not at EOL), got %d", cursor.NewTrailingWsY)
	}
}

func TestUpdateTrailingWsReplaceToMultiLineWithTrailingWs(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)
	cursor := NewCursor(buf, Loc{11, 0})
	buf.SetCursors([]*Cursor{cursor})

	buf.Replace(Loc{6, 0}, Loc{11, 0}, "new\ntext  ")

	if cursor.NewTrailingWsY != 1 {
		t.Errorf("Expected NewTrailingWsY to be 1 (multiline replace adds trailing ws), got %d", cursor.NewTrailingWsY)
	}
}

func TestUpdateTrailingWsReplaceAtMiddle(t *testing.T) {
	buf := NewBufferFromString("hello world test", "", BTDefault)
	cursor := NewCursor(buf, Loc{16, 0})
	buf.SetCursors([]*Cursor{cursor})

	buf.Replace(Loc{6, 0}, Loc{11, 0}, "everyone")

	if cursor.NewTrailingWsY != -1 {
		t.Errorf("Expected NewTrailingWsY to be -1 (replace not at cursor EOL), got %d", cursor.NewTrailingWsY)
	}
}

func TestUpdateTrailingWsReplaceEmptyWithTrailingWs(t *testing.T) {
	buf := NewBufferFromString("hello", "", BTDefault)
	cursor := NewCursor(buf, Loc{5, 0})
	buf.SetCursors([]*Cursor{cursor})

	buf.Replace(Loc{5, 0}, Loc{5, 0}, "  ")

	if cursor.NewTrailingWsY != 0 {
		t.Errorf("Expected NewTrailingWsY to be 0 (replace empty is insert with trailing ws), got %d", cursor.NewTrailingWsY)
	}
}

func TestMultipleReplace(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)
	cursor := NewCursor(buf, Loc{0, 0})
	buf.SetCursors([]*Cursor{cursor})

	deltas := []Delta{
		{[]byte("Earth"), Loc{6, 0}, Loc{11, 0}},
		{[]byte("Hi"), Loc{0, 0}, Loc{5, 0}},
	}

	buf.MultipleReplace(deltas)

	expected := "Hi Earth"
	if string(buf.Bytes()) != expected {
		t.Errorf("Expected '%s', got '%s'", expected, string(buf.Bytes()))
	}

	buf.Undo()
	expectedUndo := "hello world"
	if string(buf.Bytes()) != expectedUndo {
		t.Errorf("Undo MultipleReplace failed, expected '%s', got '%s'", expectedUndo, string(buf.Bytes()))
	}
}

func TestReplaceAdjacentTwoCursors(t *testing.T) {
	buf := NewBufferFromString("cc", "", BTDefault)
	c1 := makeCursorWithSelection(buf, 1, 0, 0, 0, 1, 0)
	c2 := makeCursorWithSelection(buf, 2, 0, 1, 0, 2, 0)
	buf.SetCursors([]*Cursor{c1, c2})
	buf.UpdateCursors()

	for _, c := range buf.GetCursors() {
		buf.SetCurCursor(c.Num)
		buf.Replace(c.CurSelection[0], c.CurSelection[1], "x")
		c.ResetSelection()
	}
	buf.MergeCursors()

	if string(buf.Bytes()) != "xx" {
		t.Errorf("Expected 'xx', got '%s'", string(buf.Bytes()))
	}
	if buf.NumCursors() != 2 {
		t.Fatalf("Expected 2 cursors after MergeCursors, got %d", buf.NumCursors())
	}
	if buf.GetCursor(0).Loc != (Loc{1, 0}) {
		t.Errorf("Expected cursor 0 at {1, 0}, got %v", buf.GetCursor(0).Loc)
	}
	if buf.GetCursor(1).Loc != (Loc{2, 0}) {
		t.Errorf("Expected cursor 1 at {2, 0}, got %v", buf.GetCursor(1).Loc)
	}

	// Undo both replaces and verify text and selections are restored
	buf.SetCurCursor(0)
	buf.UndoOneEvent()
	buf.UndoOneEvent()

	if string(buf.Bytes()) != "cc" {
		t.Errorf("After undo, expected 'cc', got '%s'", string(buf.Bytes()))
	}
	if buf.GetCursor(0).Loc != (Loc{1, 0}) || buf.GetCursor(0).CurSelection != ([2]Loc{{0, 0}, {1, 0}}) {
		t.Errorf("After undo, expected cursor 0 at {1, 0} with sel [{0,0},{1,0}], got %v %v",
			buf.GetCursor(0).Loc, buf.GetCursor(0).CurSelection)
	}
	if buf.GetCursor(1).Loc != (Loc{2, 0}) || buf.GetCursor(1).CurSelection != ([2]Loc{{1, 0}, {2, 0}}) {
		t.Errorf("After undo, expected cursor 1 at {2, 0} with sel [{1,0},{2,0}], got %v %v",
			buf.GetCursor(1).Loc, buf.GetCursor(1).CurSelection)
	}

	// Redo both replaces and verify both cursors remain distinct
	buf.RedoOneEvent()
	buf.RedoOneEvent()
	buf.MergeCursors()

	if string(buf.Bytes()) != "xx" {
		t.Errorf("After redo, expected 'xx', got '%s'", string(buf.Bytes()))
	}
	if buf.NumCursors() != 2 {
		t.Fatalf("After redo, expected 2 cursors, got %d", buf.NumCursors())
	}
	if buf.GetCursor(0).Loc != (Loc{1, 0}) {
		t.Errorf("After redo, expected cursor 0 at {1, 0}, got %v", buf.GetCursor(0).Loc)
	}
	if buf.GetCursor(1).Loc != (Loc{2, 0}) {
		t.Errorf("After redo, expected cursor 1 at {2, 0}, got %v", buf.GetCursor(1).Loc)
	}
}

func TestReplaceAdjacentThreeCursors(t *testing.T) {
	buf := NewBufferFromString("ccc", "", BTDefault)
	c1 := makeCursorWithSelection(buf, 1, 0, 0, 0, 1, 0)
	c2 := makeCursorWithSelection(buf, 2, 0, 1, 0, 2, 0)
	c3 := makeCursorWithSelection(buf, 3, 0, 2, 0, 3, 0)
	buf.SetCursors([]*Cursor{c1, c2, c3})
	buf.UpdateCursors()

	for _, c := range buf.GetCursors() {
		buf.SetCurCursor(c.Num)
		buf.Replace(c.CurSelection[0], c.CurSelection[1], "x")
		c.ResetSelection()
	}
	buf.MergeCursors()

	if string(buf.Bytes()) != "xxx" {
		t.Errorf("Expected 'xxx', got '%s'", string(buf.Bytes()))
	}
	if buf.NumCursors() != 3 {
		t.Fatalf("Expected 3 cursors after MergeCursors, got %d", buf.NumCursors())
	}
	expected := []Loc{{1, 0}, {2, 0}, {3, 0}}
	for i, want := range expected {
		if got := buf.GetCursor(i).Loc; got != want {
			t.Errorf("Expected cursor %d at %v, got %v", i, want, got)
		}
	}

	buf.SetCurCursor(0)
	buf.UndoOneEvent()
	buf.UndoOneEvent()
	buf.UndoOneEvent()
	if string(buf.Bytes()) != "ccc" {
		t.Errorf("After undo, expected 'ccc', got '%s'", string(buf.Bytes()))
	}

	buf.RedoOneEvent()
	buf.RedoOneEvent()
	buf.RedoOneEvent()
	buf.MergeCursors()
	if string(buf.Bytes()) != "xxx" {
		t.Errorf("After redo, expected 'xxx', got '%s'", string(buf.Bytes()))
	}
	if buf.NumCursors() != 3 {
		t.Fatalf("After redo, expected 3 cursors, got %d", buf.NumCursors())
	}
	for i, want := range expected {
		if got := buf.GetCursor(i).Loc; got != want {
			t.Errorf("After redo, expected cursor %d at %v, got %v", i, want, got)
		}
	}
}

func TestReplaceAdjacentReverseOrder(t *testing.T) {
	buf := NewBufferFromString("cc", "", BTDefault)
	c1 := makeCursorWithSelection(buf, 2, 0, 1, 0, 2, 0)
	c2 := makeCursorWithSelection(buf, 1, 0, 0, 0, 1, 0)
	buf.SetCursors([]*Cursor{c1, c2})
	buf.UpdateCursors()

	for _, c := range buf.GetCursors() {
		buf.SetCurCursor(c.Num)
		buf.Replace(c.CurSelection[0], c.CurSelection[1], "xy")
		c.ResetSelection()
	}
	buf.MergeCursors()

	if string(buf.Bytes()) != "xyxy" {
		t.Errorf("Expected 'xyxy', got '%s'", string(buf.Bytes()))
	}
	if buf.NumCursors() != 2 {
		t.Fatalf("Expected 2 cursors, got %d", buf.NumCursors())
	}
	if buf.GetCursor(0).Loc != (Loc{4, 0}) {
		t.Errorf("Expected cursor 0 at {4, 0}, got %v", buf.GetCursor(0).Loc)
	}
	if buf.GetCursor(1).Loc != (Loc{2, 0}) {
		t.Errorf("Expected cursor 1 at {2, 0}, got %v", buf.GetCursor(1).Loc)
	}

	buf.SetCurCursor(0)
	buf.UndoOneEvent()
	buf.UndoOneEvent()
	if string(buf.Bytes()) != "cc" {
		t.Errorf("After undo, expected 'cc', got '%s'", string(buf.Bytes()))
	}
	if buf.GetCursor(0).CurSelection != ([2]Loc{{1, 0}, {2, 0}}) {
		t.Errorf("After undo, expected cursor 0 selection [{1,0},{2,0}], got %v", buf.GetCursor(0).CurSelection)
	}
	if buf.GetCursor(1).CurSelection != ([2]Loc{{0, 0}, {1, 0}}) {
		t.Errorf("After undo, expected cursor 1 selection [{0,0},{1,0}], got %v", buf.GetCursor(1).CurSelection)
	}

	buf.RedoOneEvent()
	buf.RedoOneEvent()
	buf.MergeCursors()
	if string(buf.Bytes()) != "xyxy" {
		t.Errorf("After redo, expected 'xyxy', got '%s'", string(buf.Bytes()))
	}
	if buf.NumCursors() != 2 {
		t.Fatalf("After redo, expected 2 cursors, got %d", buf.NumCursors())
	}
	if buf.GetCursor(0).Loc != (Loc{4, 0}) || buf.GetCursor(1).Loc != (Loc{2, 0}) {
		t.Errorf("After redo, expected cursors at {4,0} and {2,0}, got %v and %v",
			buf.GetCursor(0).Loc, buf.GetCursor(1).Loc)
	}
}

func TestReplaceAdjacentBackwardSelections(t *testing.T) {
	buf := NewBufferFromString("cc", "", BTDefault)
	c1 := makeCursorWithSelection(buf, 0, 0, 0, 0, 1, 0)
	c2 := makeCursorWithSelection(buf, 1, 0, 1, 0, 2, 0)
	buf.SetCursors([]*Cursor{c1, c2})
	buf.UpdateCursors()

	for _, c := range buf.GetCursors() {
		buf.SetCurCursor(c.Num)
		c.ReplaceSelection("x")
		c.ResetSelection()
	}
	buf.MergeCursors()

	if string(buf.Bytes()) != "xx" {
		t.Errorf("Expected 'xx', got '%s'", string(buf.Bytes()))
	}
	if buf.NumCursors() != 2 {
		t.Fatalf("Expected 2 cursors, got %d", buf.NumCursors())
	}
	if buf.GetCursor(0).Loc != (Loc{1, 0}) || buf.GetCursor(1).Loc != (Loc{2, 0}) {
		t.Errorf("Expected cursors at {1,0} and {2,0}, got %v and %v",
			buf.GetCursor(0).Loc, buf.GetCursor(1).Loc)
	}

	buf.SetCurCursor(0)
	buf.UndoOneEvent()
	buf.UndoOneEvent()
	if string(buf.Bytes()) != "cc" {
		t.Errorf("After undo, expected 'cc', got '%s'", string(buf.Bytes()))
	}
	if buf.GetCursor(0).Loc != (Loc{0, 0}) || buf.GetCursor(1).Loc != (Loc{1, 0}) {
		t.Errorf("After undo, expected cursors at {0,0} and {1,0}, got %v and %v",
			buf.GetCursor(0).Loc, buf.GetCursor(1).Loc)
	}
}

func TestReplaceAdjacentCrossLine(t *testing.T) {
	buf := NewBufferFromString("a\nb", "", BTDefault)
	c1 := makeCursorWithSelection(buf, 0, 1, 0, 0, 0, 1)
	c2 := makeCursorWithSelection(buf, 1, 1, 0, 1, 1, 1)
	buf.SetCursors([]*Cursor{c1, c2})
	buf.UpdateCursors()

	replacements := []string{"X", "Y"}
	for i, c := range buf.GetCursors() {
		buf.SetCurCursor(c.Num)
		c.ReplaceSelection(replacements[i])
		c.ResetSelection()
	}
	buf.MergeCursors()

	if string(buf.Bytes()) != "XY" {
		t.Errorf("Expected 'XY', got '%s'", string(buf.Bytes()))
	}
	if buf.NumCursors() != 2 {
		t.Fatalf("Expected 2 cursors, got %d", buf.NumCursors())
	}
	if buf.GetCursor(0).Loc != (Loc{1, 0}) || buf.GetCursor(1).Loc != (Loc{2, 0}) {
		t.Errorf("Expected cursors at {1,0} and {2,0}, got %v and %v",
			buf.GetCursor(0).Loc, buf.GetCursor(1).Loc)
	}

	buf.SetCurCursor(0)
	buf.UndoOneEvent()
	buf.UndoOneEvent()
	if string(buf.Bytes()) != "a\nb" {
		t.Errorf("After undo, expected 'a\\nb', got %q", string(buf.Bytes()))
	}

	buf.RedoOneEvent()
	buf.RedoOneEvent()
	buf.MergeCursors()
	if string(buf.Bytes()) != "XY" {
		t.Errorf("After redo, expected 'XY', got '%s'", string(buf.Bytes()))
	}
	if buf.NumCursors() != 2 {
		t.Fatalf("After redo, expected 2 cursors, got %d", buf.NumCursors())
	}
}

func TestReplaceAdjacentVariableLengths(t *testing.T) {
	tests := []struct {
		name        string
		initial     string
		sels        [][2]Loc
		replacement string
		wantText    string
		wantLocs    []Loc
	}{
		{
			name:        "same length",
			initial:     "cc",
			sels:        [][2]Loc{{{0, 0}, {1, 0}}, {{1, 0}, {2, 0}}},
			replacement: "z",
			wantText:    "zz",
			wantLocs:    []Loc{{1, 0}, {2, 0}},
		},
		{
			name:        "longer replacement",
			initial:     "cc",
			sels:        [][2]Loc{{{0, 0}, {1, 0}}, {{1, 0}, {2, 0}}},
			replacement: "abc",
			wantText:    "abcabc",
			wantLocs:    []Loc{{3, 0}, {6, 0}},
		},
		{
			name:        "shorter replacement",
			initial:     "aabb",
			sels:        [][2]Loc{{{0, 0}, {2, 0}}, {{2, 0}, {4, 0}}},
			replacement: "x",
			wantText:    "xx",
			wantLocs:    []Loc{{1, 0}, {2, 0}},
		},
		{
			name:        "multiline replacement",
			initial:     "cc",
			sels:        [][2]Loc{{{0, 0}, {1, 0}}, {{1, 0}, {2, 0}}},
			replacement: "1\n2",
			wantText:    "1\n21\n2",
			wantLocs:    []Loc{{1, 1}, {1, 2}},
		},
		{
			name:        "empty replacement merges identical positions",
			initial:     "abccde",
			sels:        [][2]Loc{{{2, 0}, {3, 0}}, {{3, 0}, {4, 0}}},
			replacement: "",
			wantText:    "abde",
			wantLocs:    []Loc{{2, 0}},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			buf := NewBufferFromString(tc.initial, "", BTDefault)
			cursors := make([]*Cursor, len(tc.sels))
			for i, sel := range tc.sels {
				cursors[i] = makeCursorWithSelection(buf, sel[1].X, sel[1].Y, sel[0].X, sel[0].Y, sel[1].X, sel[1].Y)
			}
			buf.SetCursors(cursors)
			buf.UpdateCursors()

			for _, c := range buf.GetCursors() {
				buf.SetCurCursor(c.Num)
				c.ReplaceSelection(tc.replacement)
				c.ResetSelection()
			}
			buf.MergeCursors()

			if string(buf.Bytes()) != tc.wantText {
				t.Errorf("Expected %q, got %q", tc.wantText, string(buf.Bytes()))
			}
			if buf.NumCursors() != len(tc.wantLocs) {
				t.Fatalf("Expected %d cursors, got %d", len(tc.wantLocs), buf.NumCursors())
			}
			for i, want := range tc.wantLocs {
				if got := buf.GetCursor(i).Loc; got != want {
					t.Errorf("Cursor %d: expected %v, got %v", i, want, got)
				}
			}

			buf.SetCurCursor(0)
			for range tc.sels {
				buf.UndoOneEvent()
			}
			if string(buf.Bytes()) != tc.initial {
				t.Errorf("After undo: expected %q, got %q", tc.initial, string(buf.Bytes()))
			}

			for range tc.sels {
				buf.RedoOneEvent()
			}
			buf.MergeCursors()
			if string(buf.Bytes()) != tc.wantText {
				t.Errorf("After redo: expected %q, got %q", tc.wantText, string(buf.Bytes()))
			}
			if buf.NumCursors() != len(tc.wantLocs) {
				t.Fatalf("After redo: expected %d cursors, got %d", len(tc.wantLocs), buf.NumCursors())
			}
		})
	}
}

func TestReplaceOverwriteModeAdjacentCursors(t *testing.T) {
	buf := NewBufferFromString("cc", "", BTDefault)
	c1 := NewCursor(buf, Loc{0, 0})
	c2 := NewCursor(buf, Loc{1, 0})
	buf.SetCursors([]*Cursor{c1, c2})
	buf.UpdateCursors()

	for _, c := range buf.GetCursors() {
		buf.SetCurCursor(c.Num)
		next := c.Loc
		next.X++
		buf.Replace(c.Loc, next, "x")
	}
	buf.MergeCursors()

	if string(buf.Bytes()) != "xx" {
		t.Errorf("Expected 'xx', got '%s'", string(buf.Bytes()))
	}
	if buf.NumCursors() != 2 {
		t.Fatalf("Expected 2 cursors, got %d", buf.NumCursors())
	}
	if buf.GetCursor(0).Loc != (Loc{1, 0}) || buf.GetCursor(1).Loc != (Loc{2, 0}) {
		t.Errorf("Expected cursors at {1,0} and {2,0}, got %v and %v",
			buf.GetCursor(0).Loc, buf.GetCursor(1).Loc)
	}
}

func TestReplaceSingleCursorUndoRedo(t *testing.T) {
	buf := NewBufferFromString("hello world", "", BTDefault)
	cursor := makeCursorWithSelection(buf, 11, 0, 6, 0, 11, 0)
	buf.SetCursors([]*Cursor{cursor})
	buf.UpdateCursors()

	buf.Replace(Loc{6, 0}, Loc{11, 0}, "new\nworld")
	if string(buf.Bytes()) != "hello new\nworld" {
		t.Errorf("Expected 'hello new\\nworld', got %q", string(buf.Bytes()))
	}
	if cursor.Loc != (Loc{5, 1}) {
		t.Errorf("Expected cursor at {5, 1}, got %v", cursor.Loc)
	}

	buf.UndoOneEvent()
	if string(buf.Bytes()) != "hello world" {
		t.Errorf("After undo: expected 'hello world', got %q", string(buf.Bytes()))
	}
	if cursor.Loc != (Loc{11, 0}) || cursor.CurSelection != ([2]Loc{{6, 0}, {11, 0}}) {
		t.Errorf("After undo: expected cursor at {11,0} with sel [{6,0},{11,0}], got %v %v",
			cursor.Loc, cursor.CurSelection)
	}

	buf.RedoOneEvent()
	if string(buf.Bytes()) != "hello new\nworld" {
		t.Errorf("After redo: expected 'hello new\\nworld', got %q", string(buf.Bytes()))
	}
	if cursor.Loc != (Loc{5, 1}) {
		t.Errorf("After redo: expected cursor at {5, 1}, got %v", cursor.Loc)
	}
}

func TestUpdateTrailingWsReplaceRevealingWs(t *testing.T) {
	buf := NewBufferFromString("hello  world", "", BTDefault)
	cursor := NewCursor(buf, Loc{12, 0})
	buf.SetCursors([]*Cursor{cursor})

	buf.Replace(Loc{7, 0}, Loc{12, 0}, "  ")

	if cursor.NewTrailingWsY != 0 {
		t.Errorf("Expected NewTrailingWsY to be 0 (replace revealed trailing ws), got %d", cursor.NewTrailingWsY)
	}
}
