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
	if second.Delete < 0 || first.Delete < 0 {
		return first, false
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

		combined.Delete = first.Delete + max(0, second.Delete-(firstLen-offset))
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
	// op replaces [op1, op2) with op.Insert.
	op1, op2 := op.Position, op.Position+op.Delete
	other1, other2 := other.Position, other.Position+other.Delete

	// Only consider when op starts earlier in document than other.
	// Use delete len and then ID as tie braker.
	if other1 < op1 || (other1 == op1 && other2 > op2) || (other1 == op1 && other2 == op2 && other.ID < op.ID) {
		otherAfterOp, opAfterOther = TransformPair(other, op)
		return opAfterOther, otherAfterOp
	}

	opLen := len([]rune(op.Insert))
	otherLen := len([]rune(other.Insert))

	opAfterOther = op
	otherAfterOp = other
	switch {
	// op happens completely before other.
	case op2 <= other1:
		otherAfterOp.Position += opLen - op.Delete

	// op and other overlap partially.
	case other1 < op2 && op2 < other2:
		opAfterOther.Delete = other1 - op1

		otherAfterOp.Position = op1 + opLen
		otherAfterOp.Delete = other2 - op2

	// op contains other completely.
	case op1 <= other1 && other2 <= op2:
		opAfterOther.Delete += otherLen - other.Delete
		opAfterOther.Insert += other.Insert

		otherAfterOp.Position = op1 + opLen
		otherAfterOp.Delete = 0
	}

	return opAfterOther, otherAfterOp
}
