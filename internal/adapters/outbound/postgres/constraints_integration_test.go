//go:build integration

package postgres_test

import (
	"context"
	"testing"

	"github.com/claudioed/partner-onboarding/internal/testing/pgtest"
)

const insertRow = `INSERT INTO partner_applications
	(application_id, partner_id, legal_name, contact_name, contact_email, country_code, lanes,
	 ack_window_minutes, agreement_version, status, decision_reason, submitted_at, decided_at, version)
	VALUES ($1, $1, 'n', 'c', 'c@example.test', 'NL', $2, $3, '1', $4, $5, now(), CASE WHEN $6 THEN now() END, 1)`

type row struct {
	lanes   []string
	window  *int
	status  string
	reason  *string
	decided bool
}

// The schema refuses a row that breaks an invariant, whatever wrote it.
func TestSchemaRefusesBrokenRows(t *testing.T) {
	pool := pgtest.NewPool(t)
	window, short, reason := 240, 59, "r"
	cases := map[string]row{
		"vendor without window":   {lanes: []string{"VENDOR"}, status: "SUBMITTED"},
		"seller with window":      {lanes: []string{"SELLER"}, window: &window, status: "SUBMITTED"},
		"window out of range":     {lanes: []string{"VENDOR"}, window: &short, status: "SUBMITTED"},
		"unknown lane":            {lanes: []string{"BUYER"}, status: "SUBMITTED"},
		"no lane":                 {lanes: []string{}, status: "SUBMITTED"},
		"unknown status":          {lanes: []string{"SELLER"}, status: "OTHER"},
		"rejected without reason": {lanes: []string{"SELLER"}, status: "REJECTED", decided: true},
		"reason without reject":   {lanes: []string{"SELLER"}, status: "SUBMITTED", reason: &reason},
		"approved without time":   {lanes: []string{"SELLER"}, status: "APPROVED"},
		"open with a time":        {lanes: []string{"SELLER"}, status: "SUBMITTED", decided: true},
	}
	insert := func(id string, c row) error {
		_, err := pool.Exec(context.Background(), insertRow, id, c.lanes, c.window, c.status, c.reason, c.decided)
		return err
	}
	if err := insert("valid", row{lanes: []string{"VENDOR"}, window: &window, status: "SUBMITTED"}); err != nil {
		t.Fatalf("a valid row: %v", err)
	}
	for name, c := range cases {
		if err := insert(name, c); err == nil {
			t.Errorf("%s: the row was accepted", name)
		}
	}
}
