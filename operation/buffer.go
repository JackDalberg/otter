package operation

import (
	"errors"
)

var (
	ErrInvalidPosition = errors.New("transform has invalid position")
	ErrNegativeDelete  = errors.New("transform has negative delete")
	ErrVersionTooOld   = errors.New("transform has version older than server document")
	ErrVersionSkipped  = errors.New("transform has version beyond server version")
)

type Buffer struct {
	contentLen int
	version    int
	applied    []Transform
	unapplied  []Transform
}

func NewBuffer(contentLen int) *Buffer {
	return &Buffer{
		contentLen: contentLen,
		version:    1,
	}
}

func (b *Buffer) Version() int {
	return b.version
}

// Pushes transform to unapplied buffer while updating its own internal version
// and fixing the received transform to reflect the proper past of all
// applied transforms.
func (b *Buffer) PushTransform(clientTransform Transform) (Transform, error) {
	if clientTransform.Position < 0 {
		return Transform{}, ErrInvalidPosition
	}

	if clientTransform.Delete < 0 {
		return Transform{}, ErrNegativeDelete
	}

	versionDiff := (b.version + 1) - clientTransform.Version
	if versionDiff < 0 {
		return Transform{}, ErrVersionSkipped
	}
	if versionDiff > len(b.unapplied)+len(b.applied) {
		return Transform{}, ErrVersionTooOld
	}

	// Based on versionDiff, we need to fix by that many server transforms.
	numUnapplied := min(versionDiff, len(b.unapplied))
	numApplied := min(versionDiff-numUnapplied, len(b.applied))
	for _, transform := range b.applied[len(b.applied)-numApplied:] {
		clientTransform = FixLateClientTransform(transform, clientTransform)
	}
	for _, transform := range b.unapplied[len(b.unapplied)-numUnapplied:] {
		clientTransform = FixLateClientTransform(transform, clientTransform)
	}

	// Check document bounds now that it is corrected
	if clientTransform.Position+clientTransform.Delete > b.contentLen {
		return Transform{}, ErrOutOfBounds
	}

	// Now we accept the transform
	b.version++
	clientTransform.Version = b.version
	b.unapplied = append(b.unapplied, clientTransform)
	b.contentLen += len([]rune(clientTransform.Insert)) - clientTransform.Delete

	return clientTransform, nil
}

// Applies all unapplied transforms to content.
// Returns false, nil when there is no error and there were no changes
// to be applied.
func (b *Buffer) ApplyBuffered(content []rune) (ok bool, err error) {
	applyCount := len(b.unapplied)

	for _, transform := range b.unapplied {
		content, err = ApplyTransform(content, transform)
		if err != nil {
			return false, err
		}
	}
	b.applied = append(b.applied, b.unapplied...)
	b.unapplied = make([]Transform, 0)
	return applyCount > 0, nil
}
