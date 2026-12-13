package buffer

import "unicode/utf8"

// Operation describes one text edit: Old was replaced by New at Pos.
type Operation struct {
	Pos int
	Old string
	New string
}

type unit struct {
	ID    int
	Group string
	Ops   []Operation
}

// UndoStack stores undo units. A unit is applied as a whole; operations inside
// a unit are in application order, and their positions are valid in the buffer
// state just before each operation was applied.
type UndoStack struct {
	units      []unit
	position   int
	nextID     int
	blockGroup bool
}

const maxCoalescedRunes = 200

func NewUndoStack() *UndoStack {
	return &UndoStack{}
}

// Push appends a single-operation unit and drops the redo tail.
func (u *UndoStack) Push(op Operation) {
	u.pushUnit(unit{Ops: []Operation{op}})
}

// PushComposite appends a unit with several operations in application order.
func (u *UndoStack) PushComposite(ops []Operation) {
	if len(ops) == 0 {
		return
	}
	u.pushUnit(unit{Ops: ops})
}

// PushGroup appends an operation, coalescing it with the previous unit when it
// belongs to the same group, is contiguous, and stays under the rune limit.
func (u *UndoStack) PushGroup(op Operation, group string) {
	if group != "" && !u.blockGroup && u.position == len(u.units) && len(u.units) > 0 {
		top := &u.units[len(u.units)-1]
		if top.Group == group && len(top.Ops) == 1 {
			last := top.Ops[0]
			if merged, ok := coalesce(last, op, group); ok {
				top.Ops[0] = merged
				return
			}
		}
	}
	u.pushUnit(unit{Group: group, Ops: []Operation{op}})
}

// BreakGroup prevents the next operation from coalescing with the current one.
func (u *UndoStack) BreakGroup() {
	u.blockGroup = true
}

func (u *UndoStack) pushUnit(un unit) {
	u.units = u.units[:u.position]
	u.nextID++
	un.ID = u.nextID
	u.units = append(u.units, un)
	u.position = len(u.units)
	u.blockGroup = false
}

func coalesce(prev, next Operation, group string) (Operation, bool) {
	if prev.Pos < 0 || next.Pos < 0 {
		return Operation{}, false
	}
	switch group {
	case "type":
		if prev.Old != "" || next.Old != "" || prev.New == "" || next.New == "" {
			return Operation{}, false
		}
		if containsNewline(prev.New) || containsNewline(next.New) {
			return Operation{}, false
		}
		if prev.Pos+utf8.RuneCountInString(prev.New) != next.Pos {
			return Operation{}, false
		}
		if utf8.RuneCountInString(prev.New)+utf8.RuneCountInString(next.New) > maxCoalescedRunes {
			return Operation{}, false
		}
		return Operation{Pos: prev.Pos, Old: "", New: prev.New + next.New}, true
	case "backspace":
		if prev.New != "" || next.New != "" || prev.Old == "" || next.Old == "" {
			return Operation{}, false
		}
		if containsNewline(prev.Old) || containsNewline(next.Old) {
			return Operation{}, false
		}
		if next.Pos+utf8.RuneCountInString(next.Old) != prev.Pos {
			return Operation{}, false
		}
		if utf8.RuneCountInString(prev.Old)+utf8.RuneCountInString(next.Old) > maxCoalescedRunes {
			return Operation{}, false
		}
		return Operation{Pos: next.Pos, Old: next.Old + prev.Old, New: ""}, true
	case "delete":
		if prev.New != "" || next.New != "" || prev.Old == "" || next.Old == "" {
			return Operation{}, false
		}
		if containsNewline(prev.Old) || containsNewline(next.Old) {
			return Operation{}, false
		}
		if prev.Pos != next.Pos {
			return Operation{}, false
		}
		if utf8.RuneCountInString(prev.Old)+utf8.RuneCountInString(next.Old) > maxCoalescedRunes {
			return Operation{}, false
		}
		return Operation{Pos: prev.Pos, Old: prev.Old + next.Old, New: ""}, true
	}
	return Operation{}, false
}

func containsNewline(s string) bool {
	for _, r := range s {
		if r == '\n' {
			return true
		}
	}
	return false
}

func (u *UndoStack) CanUndo() bool {
	return u.position > 0
}

func (u *UndoStack) CanRedo() bool {
	return u.position < len(u.units)
}

// Undo returns the operations to reverse, in reverse application order.
func (u *UndoStack) Undo() ([]Operation, bool) {
	if !u.CanUndo() {
		return nil, false
	}
	u.position--
	un := u.units[u.position]
	ops := make([]Operation, len(un.Ops))
	for i := range un.Ops {
		ops[i] = un.Ops[len(un.Ops)-1-i]
	}
	u.blockGroup = true
	return ops, true
}

// Redo returns the operations to reapply, in application order.
func (u *UndoStack) Redo() ([]Operation, bool) {
	if !u.CanRedo() {
		return nil, false
	}
	un := u.units[u.position]
	u.position++
	ops := make([]Operation, len(un.Ops))
	copy(ops, un.Ops)
	u.blockGroup = true
	return ops, true
}

func (u *UndoStack) Clear() {
	u.units = nil
	u.position = 0
	u.blockGroup = false
}

// Len returns the number of undo units.
func (u *UndoStack) Len() int {
	return len(u.units)
}

// CurrentID identifies the buffer state at the current position. It changes
// whenever a new edit is pushed, even if it reuses the old unit count.
func (u *UndoStack) CurrentID() int {
	if u.position == 0 {
		return 0
	}
	return u.units[u.position-1].ID
}
