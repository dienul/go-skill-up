package repository

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestMapCreateError(t *testing.T) {
	other := errors.New("database failure")
	for _, test := range []struct {
		name      string
		err       error
		duplicate bool
	}{
		{"Goose email unique", &pgconn.PgError{Code: "23505", ConstraintName: "users_email_unique"}, true},
		{"GORM email unique", &pgconn.PgError{Code: "23505", ConstraintName: "uni_users_email"}, true},
		{"other unique constraint", &pgconn.PgError{Code: "23505", ConstraintName: "classes_name_unique"}, false},
		{"email check constraint", &pgconn.PgError{Code: "23514", ConstraintName: "users_email_unique"}, false},
		{"other error", other, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := mapCreateError(test.err)
			if errors.Is(got, ErrEmailExists) != test.duplicate {
				t.Fatal("wrong duplicate mapping")
			}
			if !test.duplicate && !errors.Is(got, test.err) {
				t.Fatal("unrelated error was lost")
			}
		})
	}
}
