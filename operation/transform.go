package operation

import "errors"

var (
	ErrOutOfBounds = errors.New("transform intends to act past content bounds")
)

type Transform struct {
	// Starting rune index
	Position int `json:"position"`
	// Number of runes to delete
	Delete int    `json:"delete"`
	Insert string `json:"insert"`
	// Version is metadata used by the auditor
	Version int `json:"version"`
}

// This is only called once we have verified that the Transform is intended for
// this version of content. All calls to (Fix*|Merge)Transform must be done before
// applying to content.
func ApplyTransform(content []rune, t Transform) ([]rune, error) {
	// Validate
	if t.Position > len(content) {
		return content, ErrOutOfBounds
	}
	// TODO: Think about whether to allow OOB deletions treated as tail deletions
	if t.Position+t.Delete > len(content) {
		return content, ErrOutOfBounds
	}

	tRunes := []rune(t.Insert)
	tLen := len(tRunes)

	newContent := make([]rune, len(content)+tLen-t.Delete)
	copy(newContent, content[:t.Position])
	copy(newContent[t.Position:], tRunes)
	copy(newContent[t.Position+tLen:], content[t.Position+t.Delete:])
	return newContent, nil
}

// This is called by the client to make larger deltas if possible by combining
// two consecutive Transforms before sending to the server.
func MergeTransforms(first, second Transform) (Transform, bool) {
	// NOTE: This checks whether first transform is noop since there may be
	// an empty transform stack on client.
	var combined Transform
	if first == combined {
		return second, true
	}

	firstRunes := []rune(first.Insert)
	firstLen := len(firstRunes)
	switch {
	case first.Position+firstLen == second.Position:
		combined.Position = first.Position
		combined.Delete = first.Delete + second.Delete
		combined.Insert = first.Insert + second.Insert

	case first.Position == second.Position:
		combined.Position = first.Position
		// Split second.Delete into overlapping and non-overlapping part
		excess := max(0, second.Delete-firstLen)
		overlap := second.Delete - excess

		combined.Delete = first.Delete + excess
		combined.Insert = second.Insert + string(firstRunes[overlap:])

	case first.Position+firstLen > second.Position && second.Position > first.Position:
		combined.Position = first.Position
		// 0 < offset < firstLen
		offset := second.Position - first.Position

		combined.Delete = first.Delete + max(0, second.Delete-firstLen)
		combined.Insert = string(firstRunes[:offset]) +
			second.Insert +
			string(firstRunes[offset+min(second.Delete, firstLen-offset):])

	default:
		return Transform{}, false
	}

	return combined, true
}

// The version of the document on the server is higher then the client. We
// adjust the client transform to reflect the current state of the document
// that the client did not know before sending this transform before we can
// boradcast the transform to other clients.
func FixLateClientTransform(server, client Transform) Transform {
	serverRunes := []rune(server.Insert)
	clientRunes := []rune(client.Insert)
	serverLen := len(serverRunes)
	clientLen := len(clientRunes)

	switch {
	case server.Position <= client.Position && server.Delete >= 0:
		if server.Position+server.Delete <= client.Position {
			client.Position += (serverLen - server.Delete)
		} else {
			client.Position = server.Position + serverLen
			client.Delete -= min(client.Delete, (server.Position+server.Delete)-client.Position)
		}

	case server.Position < client.Position+client.Delete:
		offset := server.Position - client.Position
		excess := max(0, client.Delete-offset)

		// This would delete server.Insert, so over delete and add server.Insert
		// to client.Insert
		if excess > server.Delete {
			client.Delete += (serverLen - server.Delete)
			client.Insert = string(append(clientRunes, serverRunes[clientLen:]...))
		} else {
			client.Delete = offset
		}
	}
	return client
}
