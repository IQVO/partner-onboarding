// Package ids is the production ports.IDGenerator: an application id is "app-"
// and the 32 hexadecimal characters of a random UUID.
package ids

import (
	"strings"

	"github.com/google/uuid"

	"github.com/claudioed/partner-onboarding/internal/application/ports"
	"github.com/claudioed/partner-onboarding/internal/domain/partnerapplication"
)

// Generator mints ids.
type Generator struct{}

var _ ports.IDGenerator = Generator{}

// NewApplicationID returns "app-" followed by 32 random hexadecimal characters.
func (Generator) NewApplicationID() partnerapplication.ID {
	return partnerapplication.ID("app-" + strings.ReplaceAll(uuid.NewString(), "-", ""))
}
