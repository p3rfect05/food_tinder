package postgres

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

func isForeignKeyViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23503" // foreign_key_violation
	}

	return false
}

func isIntegrityViolation(err error) bool {
	errPgCodes := map[string]struct{}{
		"23000": {}, // integrity_constraint_violation (generic integrity constraint error)
		"23001": {}, // restrict_violation (RESTRICT constraint failed on delete/update)
		"23503": {}, // foreign_key_violation (referenced parent row does not exist or child rows block delete)
		"23505": {}, // unique_violation (duplicate value in PRIMARY KEY or UNIQUE constraint)
		"23514": {}, // check_violation (CHECK constraint expression evaluated to false)
		"23P01": {}, // exclusion_violation (EXCLUDE constraint conflict)
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		if _, exists := errPgCodes[pgErr.Code]; exists {
			return true
		}
	}

	return false
}
