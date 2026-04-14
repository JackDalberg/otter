package broker

import (
	"otter/document"

	"github.com/google/uuid"
)

type Broker struct {
	IdToManager      map[uuid.UUID]document.Manager
	UsernameToClient map[string]string
}
