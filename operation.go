package otter

import "errors"

var ErrOutOfBounds = errors.New("operation range out of bounds")

// Operation is client reported.
type Operation struct {
	// This may be validated/changed by the server.
	ID            ClientID `json:"id"`
	OpNumber      uint64   `json:"op_number"`
	Position      int      `json:"position"`
	Delete        int      `json:"delete"`
	Insert        string   `json:"insert"`
	ClientVersion uint64   `json:"client_version"`
}

// CommittedOperation is the server authoratative view of an Operation.
type CommittedOperation struct {
	Operation
	ServerVersion uint64 `json:"server_version"`
}

// Compose combines two ordered Operations if possible.
func Compose(first, second Operation) (Operation, bool) {
	// Test for no-op.
	if first.Delete == 0 && first.Insert == "" {
		return second, true
	}
	if second.Delete == 0 && second.Insert == "" {
		return first, true
	}

	firstRunes := []rune(first.Insert)
	firstLen := len(firstRunes)
	var combined Operation
	combined.Position = first.Position
	switch {
	case first.Position+firstLen == second.Position:
		combined.Delete = first.Delete + second.Delete
		combined.Insert = first.Insert + second.Insert

	case first.Position == second.Position:
		// Split second.Delete into overlapping and non-overlapping part
		excess := max(0, second.Delete-firstLen)
		overlap := second.Delete - excess

		combined.Delete = first.Delete + excess
		combined.Insert = second.Insert + string(firstRunes[overlap:])

	case first.Position+firstLen > second.Position && second.Position > first.Position:
		// 0 < offset < firstLen
		offset := second.Position - first.Position

		combined.Delete = first.Delete + max(0, second.Delete-firstLen)
		combined.Insert = string(firstRunes[:offset]) +
			second.Insert +
			string(firstRunes[offset+min(second.Delete, firstLen-offset):])

	default:
		return Operation{}, false
	}

	return combined, true
}

// TODO(jack): Not correct, just a stub right now.
func TransformPair(op, other Operation) (opAfterOther, otherAfterOp Operation) {
	opRunes := []rune(op.Insert)
	otherRunes := []rune(other.Insert)
	opLen := len(opRunes)
	otherLen := len(otherRunes)

	switch {
	case op.Position <= other.Position && op.Delete >= 0:
		if op.Position+op.Delete <= other.Position {
			other.Position += (opLen - op.Delete)
		} else {
			other.Position = op.Position + opLen
			other.Delete -= min(other.Delete, (op.Position+op.Delete)-other.Position)
		}

	case op.Position < other.Position+other.Delete:
		offset := op.Position - other.Position
		excess := max(0, other.Delete-offset)

		// This would delete op.Insert, so over delete and add op.Insert
		// to other.Insert
		if excess > op.Delete {
			other.Delete += (opLen - op.Delete)
			other.Insert = string(append(otherRunes, opRunes[otherLen:]...))
		} else {
			other.Delete = offset
		}
	}
	return other, Operation{}
}
