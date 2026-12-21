package otter

import (
	"errors"
	"slices"
)

var (
	ErrInvalidPosition = errors.New("transform has invalid position")
	ErrNegativeDelete  = errors.New("transform has negative delete")
	ErrVersionTooOld   = errors.New("transform has version older than server document")
	ErrVersionSkipped  = errors.New("transform has version beyond server version")
)

type Document struct {
	content []rune
	// version must be equal to len(history).
	version uint64
	history []CommittedOperation
}

func NewDocument(content []rune) *Document {
	return &Document{
		content: content,
	}
}

func (d *Document) Commit(op Operation) (CommittedOperation, error) {
	// Transform op if wrong version.
	// TODO(jack): Change this to OperationsSince(op.ClientVersion) if we ever prune history.
	if op.ClientVersion > d.version {
		return CommittedOperation{}, ErrVersionSkipped
	}
	if op.Delete < 0 {
		return CommittedOperation{}, ErrNegativeDelete
	}
	if op.Position < 0 {
		return CommittedOperation{}, ErrOutOfBounds
	}
	for _, prev := range d.history[op.ClientVersion:] {
		op, _ = TransformPair(op, prev.Operation)
	}

	if op.Position < 0 || op.Position > len(d.content) {
		return CommittedOperation{}, ErrOutOfBounds
	}
	if op.Delete > len(d.content)-op.Position {
		return CommittedOperation{}, ErrOutOfBounds
	}

	opRunes := []rune(op.Insert)
	opLen := len(opRunes)

	// TODO(jack): Apply no copy route if document has the capacity to hold the changes.
	newContent := make([]rune, len(d.content)+opLen-op.Delete)
	copy(newContent, d.content[:op.Position])
	copy(newContent[op.Position:], opRunes)
	copy(newContent[op.Position+opLen:], d.content[op.Position+op.Delete:])

	d.content = newContent
	cOp := CommittedOperation{
		Operation:     op,
		ServerVersion: d.version,
	}
	d.history = append(d.history, cOp)
	d.version += 1
	return cOp, nil
}

func (d *Document) Snapshot() ([]rune, uint64) {
	return slices.Clone(d.content), d.version
}
