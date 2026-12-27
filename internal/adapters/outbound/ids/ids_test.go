package ids_test

import (
	"regexp"
	"testing"

	"github.com/claudioed/partner-onboarding/internal/adapters/outbound/ids"
)

func TestNewApplicationIDIsOpaqueAndUnique(t *testing.T) {
	rx := regexp.MustCompile(`^app-[0-9a-f]{32}$`)
	first, second := ids.Generator{}.NewApplicationID(), ids.Generator{}.NewApplicationID()
	if !rx.MatchString(string(first)) || first == second {
		t.Fatalf("ids = %q %q", first, second)
	}
}
