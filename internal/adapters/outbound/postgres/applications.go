package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/claudioed/partner-onboarding/internal/application/ports"
	"github.com/claudioed/partner-onboarding/internal/application/repository"
	"github.com/claudioed/partner-onboarding/internal/domain/partnerapplication"
)

// ApplicationRepository is the Postgres ports.ApplicationRepository.
type ApplicationRepository struct{ pool *pgxpool.Pool }

var _ ports.ApplicationRepository = (*ApplicationRepository)(nil)

// NewApplicationRepository constructs an ApplicationRepository over pool.
func NewApplicationRepository(pool *pgxpool.Pool) *ApplicationRepository {
	return &ApplicationRepository{pool: pool}
}

// uniqueViolation is the SQLSTATE of a broken unique index.
const uniqueViolation = "23505"

// heldIndex is the partial unique index of the one-application-per-partnerId
// invariant.
const heldIndex = "partner_applications_partner_id_held"

const columns = `application_id, partner_id, legal_name, contact_name, contact_email, country_code, lanes,
	ack_window_minutes, agreement_version, status, decision_reason, submitted_at, decided_at, version`

const insertSQL = `INSERT INTO partner_applications (` + columns + `)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)`

// updateSQL changes only what a command can change; the version guard is the
// optimistic lock.
const updateSQL = `UPDATE partner_applications SET status = $2, decision_reason = $3, decided_at = $4, version = $5
	WHERE application_id = $1 AND version = $6`

// Get implements ports.ApplicationRepository.
func (r *ApplicationRepository) Get(ctx context.Context, id partnerapplication.ID) (*partnerapplication.Application, error) {
	row := queryFor(ctx, r.pool).QueryRow(ctx, `SELECT `+columns+` FROM partner_applications WHERE application_id = $1`, string(id))
	a, err := scanApplication(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("application %s: %w", id, ports.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("get application %s: %w", id, err)
	}
	return a, nil
}

// Save implements ports.ApplicationRepository.
func (r *ApplicationRepository) Save(ctx context.Context, a *partnerapplication.Application) error {
	s := a.Snapshot()
	var (
		tag pgconn.CommandTag
		err error
	)
	q := queryFor(ctx, r.pool)
	if a.LoadedVersion() == 0 {
		tag, err = q.Exec(ctx, insertSQL, insertArgs(s)...)
	} else {
		tag, err = q.Exec(ctx, updateSQL, string(s.ID), string(s.Status), nullText(s.DecisionReason),
			nullTime(s.DecidedAt), s.Version, a.LoadedVersion())
	}
	if err != nil {
		return saveError(s.ID, err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("application %s loaded at version %d: %w", s.ID, a.LoadedVersion(), ports.ErrConcurrentUpdate)
	}
	a.MarkPersisted()
	return nil
}

// saveError maps a unique violation: the held partnerId is the domain's error,
// any other (the id) is a lost create race.
func saveError(id partnerapplication.ID, err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == uniqueViolation {
		if pg.ConstraintName == heldIndex {
			return fmt.Errorf("application %s: %w", id, partnerapplication.ErrPartnerIDTaken)
		}
		return fmt.Errorf("application %s: %w", id, ports.ErrConcurrentUpdate)
	}
	return fmt.Errorf("save application %s: %w", id, err)
}

func insertArgs(s partnerapplication.Snapshot) []any {
	lanes := make([]string, len(s.Lanes))
	for i, l := range s.Lanes {
		lanes[i] = string(l)
	}
	var window *int
	if s.AckWindowMinutes != 0 {
		window = &s.AckWindowMinutes
	}
	return []any{
		string(s.ID), string(s.PartnerID), s.LegalName, s.ContactName, s.ContactEmail, s.CountryCode, lanes,
		window, s.AgreementVersion, string(s.Status), nullText(s.DecisionReason), s.SubmittedAt, nullTime(s.DecidedAt), s.Version,
	}
}

func nullText(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func nullTime(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

// List implements ports.ApplicationRepository.
func (r *ApplicationRepository) List(ctx context.Context, f repository.ListFilter) ([]*partnerapplication.Application, error) {
	sql, args := listQuery(f)
	rows, err := queryFor(ctx, r.pool).Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("list applications: %w", err)
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (*partnerapplication.Application, error) {
		return scanApplication(row)
	})
	if err != nil {
		return nil, fmt.Errorf("read applications: %w", err)
	}
	return out, nil
}

// listQuery builds the keyset query; every value is a bound argument.
func listQuery(f repository.ListFilter) (string, []any) {
	var where []string
	var args []any
	if f.Status != "" {
		args = append(args, string(f.Status))
		where = append(where, fmt.Sprintf("status = $%d", len(args)))
	}
	if f.After != nil {
		args = append(args, f.After.SubmittedAt, string(f.After.ID))
		where = append(where, fmt.Sprintf("(submitted_at, application_id) > ($%d, $%d)", len(args)-1, len(args)))
	}
	sql := `SELECT ` + columns + ` FROM partner_applications`
	if len(where) > 0 {
		sql += ` WHERE ` + strings.Join(where, " AND ")
	}
	args = append(args, f.Limit)
	return sql + fmt.Sprintf(` ORDER BY submitted_at, application_id LIMIT $%d`, len(args)), args
}

func scanApplication(row pgx.Row) (*partnerapplication.Application, error) {
	var (
		s       partnerapplication.Snapshot
		lanes   []string
		window  *int
		reason  *string
		decided *time.Time
	)
	if err := row.Scan(&s.ID, &s.PartnerID, &s.LegalName, &s.ContactName, &s.ContactEmail, &s.CountryCode, &lanes,
		&window, &s.AgreementVersion, &s.Status, &reason, &s.SubmittedAt, &decided, &s.Version); err != nil {
		return nil, err
	}
	for _, l := range lanes {
		s.Lanes = append(s.Lanes, partnerapplication.Lane(l))
	}
	if window != nil {
		s.AckWindowMinutes = *window
	}
	if reason != nil {
		s.DecisionReason = *reason
	}
	if decided != nil {
		s.DecidedAt = *decided
	}
	return partnerapplication.Restore(s)
}
