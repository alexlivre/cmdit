package buffer

import (
	"testing"
)

func TestNewUndoStack(t *testing.T) {
	u := NewUndoStack()
	if u.CanUndo() {
		t.Error("new stack should not have undo")
	}
	if u.CanRedo() {
		t.Error("new stack should not have redo")
	}
	if u.CurrentID() != 0 {
		t.Error("new stack should have ID 0")
	}
}

func TestPushAndUndo(t *testing.T) {
	u := NewUndoStack()
	u.Push(Operation{Pos: 0, Old: "", New: "hello"})

	if !u.CanUndo() {
		t.Error("should have undo after push")
	}
	ops, ok := u.Undo()
	if !ok || len(ops) != 1 {
		t.Fatalf("expected one undo op, got %v", ops)
	}
	if ops[0].New != "hello" {
		t.Errorf("unexpected operation: %+v", ops[0])
	}
	if u.CanUndo() {
		t.Error("should not have more undo")
	}
}

func TestUndoAndRedoOrder(t *testing.T) {
	u := NewUndoStack()
	u.Push(Operation{Pos: 0, Old: "", New: "a"})
	u.Push(Operation{Pos: 1, Old: "", New: "b"})

	ops, _ := u.Undo()
	if ops[0].New != "b" {
		t.Errorf("expected 'b', got %q", ops[0].New)
	}
	ops, _ = u.Undo()
	if ops[0].New != "a" {
		t.Errorf("expected 'a', got %q", ops[0].New)
	}

	ops, _ = u.Redo()
	if ops[0].New != "a" {
		t.Errorf("expected 'a' on redo, got %q", ops[0].New)
	}
	ops, _ = u.Redo()
	if ops[0].New != "b" {
		t.Errorf("expected 'b' on redo, got %q", ops[0].New)
	}
	if u.CanRedo() {
		t.Error("should not have more redo")
	}
}

func TestPushDiscardsRedoHistory(t *testing.T) {
	u := NewUndoStack()
	u.Push(Operation{Pos: 0, Old: "", New: "a"})
	u.Push(Operation{Pos: 1, Old: "", New: "b"})
	u.Undo()
	u.Push(Operation{Pos: 1, Old: "", New: "c"})

	if u.CanRedo() {
		t.Error("redo history should be discarded after new push")
	}
	ops, _ := u.Undo()
	if ops[0].New != "c" {
		t.Errorf("expected 'c', got %q", ops[0].New)
	}
}

func TestClear(t *testing.T) {
	u := NewUndoStack()
	u.Push(Operation{Pos: 0, Old: "", New: "a"})
	u.Clear()
	if u.CanUndo() || u.Len() != 0 {
		t.Error("stack should be empty after clear")
	}
}

func TestMultipleOperations(t *testing.T) {
	u := NewUndoStack()
	for i := 0; i < 100; i++ {
		u.Push(Operation{Pos: i, Old: "", New: "x"})
	}
	count := 0
	for u.CanUndo() {
		u.Undo()
		count++
	}
	if count != 100 {
		t.Errorf("expected 100 undos, got %d", count)
	}
}

func TestPushCompositeUndoRedoRange(t *testing.T) {
	u := NewUndoStack()
	ops := []Operation{
		{Pos: 0, Old: "", New: "a"},
		{Pos: 1, Old: "", New: "b"},
		{Pos: 2, Old: "", New: "c"},
	}
	u.PushComposite(ops)
	if u.Len() != 1 {
		t.Fatalf("PushComposite should count as 1 undo unit, got %d", u.Len())
	}

	undoOps, ok := u.Undo()
	if !ok || len(undoOps) != 3 {
		t.Fatalf("expected 3 operations in composite undo, got %d", len(undoOps))
	}
	if undoOps[0].New != "c" || undoOps[2].New != "a" {
		t.Errorf("undo ops should be reversed: %+v", undoOps)
	}

	redoOps, ok := u.Redo()
	if !ok || len(redoOps) != 3 {
		t.Fatalf("expected 3 operations in composite redo, got %d", len(redoOps))
	}
	if redoOps[0].New != "a" || redoOps[2].New != "c" {
		t.Errorf("redo ops should be in application order: %+v", redoOps)
	}
}

func TestCoalesceTyping(t *testing.T) {
	u := NewUndoStack()
	u.PushGroup(Operation{Pos: 0, Old: "", New: "h"}, "type")
	u.PushGroup(Operation{Pos: 1, Old: "", New: "e"}, "type")
	u.PushGroup(Operation{Pos: 2, Old: "", New: "y"}, "type")

	if u.Len() != 1 {
		t.Fatalf("typing should coalesce into one unit, got %d", u.Len())
	}
	ops, _ := u.Undo()
	if len(ops) != 1 || ops[0].Old != "" || ops[0].New != "hey" {
		t.Fatalf("unexpected merged op: %+v", ops)
	}
}

func TestCoalesceBackspace(t *testing.T) {
	u := NewUndoStack()
	u.PushGroup(Operation{Pos: 2, Old: "c", New: ""}, "backspace")
	u.PushGroup(Operation{Pos: 1, Old: "b", New: ""}, "backspace")
	u.PushGroup(Operation{Pos: 0, Old: "a", New: ""}, "backspace")

	if u.Len() != 1 {
		t.Fatalf("backspaces should coalesce into one unit, got %d", u.Len())
	}
	ops, _ := u.Undo()
	if len(ops) != 1 || ops[0].Pos != 0 || ops[0].Old != "abc" || ops[0].New != "" {
		t.Fatalf("unexpected merged op: %+v", ops)
	}
}

func TestCoalesceStopsAtNewline(t *testing.T) {
	u := NewUndoStack()
	u.PushGroup(Operation{Pos: 0, Old: "", New: "a"}, "type")
	u.PushGroup(Operation{Pos: 1, Old: "", New: "\n"}, "type")
	if u.Len() != 2 {
		t.Fatalf("newline must break coalescing, got %d units", u.Len())
	}
}

func TestBreakGroupStopsCoalescing(t *testing.T) {
	u := NewUndoStack()
	u.PushGroup(Operation{Pos: 0, Old: "", New: "a"}, "type")
	u.BreakGroup()
	u.PushGroup(Operation{Pos: 1, Old: "", New: "b"}, "type")
	if u.Len() != 2 {
		t.Fatalf("BreakGroup should start a new unit, got %d", u.Len())
	}
}

func TestCoalesceLimit(t *testing.T) {
	u := NewUndoStack()
	for i := 0; i < maxCoalescedRunes+1; i++ {
		u.PushGroup(Operation{Pos: i, Old: "", New: "x"}, "type")
	}
	if u.Len() != 2 {
		t.Fatalf("expected two units after the limit, got %d", u.Len())
	}
}

func TestCurrentIDTracksSavePoint(t *testing.T) {
	u := NewUndoStack()
	u.Push(Operation{Pos: 0, Old: "", New: "a"})
	u.Push(Operation{Pos: 1, Old: "", New: "b"})
	saved := u.CurrentID()

	u.Undo()
	if u.CurrentID() == saved {
		t.Fatal("undo must change the state ID")
	}
	u.Redo()
	if u.CurrentID() != saved {
		t.Fatal("redo back to the saved state must restore the ID")
	}

	u.Undo()
	u.Push(Operation{Pos: 1, Old: "", New: "c"})
	if u.CurrentID() == saved {
		t.Fatal("new edit at the same unit count must have a different ID")
	}
}
