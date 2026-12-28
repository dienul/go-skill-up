package database

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"go-skill-up/internal/models"

	"gorm.io/gorm"
)

func TestUserJSONOmitsPasswordHash(t *testing.T) {
	user := models.User{Name: "Test User", PasswordHash: "fixture-hash"}
	body, err := json.Marshal(user)
	if err != nil {
		t.Fatal("could not encode the test user")
	}
	if strings.Contains(string(body), "fixture-hash") || strings.Contains(string(body), "PasswordHash") {
		t.Error("the user JSON included the password hash")
	}
}

func TestUserIntegration(t *testing.T) {
	db, _, databaseName := openTestPostgres(t)
	if databaseName != "skillup_test" {
		t.Fatal("User tests must use the dedicated skillup_test database")
	}

	t.Run("inserts and reads both valid roles", func(t *testing.T) {
		tx := beginUserTest(t, db)
		for _, role := range []string{"student", "admin"} {
			user := userFixture(role)
			if err := tx.Create(&user).Error; err != nil {
				t.Fatalf("could not insert a test user with role %s", role)
			}
			if user.ID <= 0 {
				t.Fatal("PostgreSQL did not generate a user ID")
			}

			var saved models.User
			if err := tx.First(&saved, user.ID).Error; err != nil {
				t.Fatal("could not read back the test user")
			}
			if saved.ID != user.ID || saved.Name != user.Name || saved.Email != user.Email ||
				saved.PasswordHash != user.PasswordHash || saved.Role != role {
				t.Error("the stored user did not match the test fixture")
			}
		}
	})

	t.Run("rejects duplicate normalized email", func(t *testing.T) {
		tx := beginUserTest(t, db)
		user := userFixture("student")
		duplicate := user

		if err := tx.Create(&user).Error; err != nil {
			t.Fatal("could not insert the first test user")
		}
		err := tx.Create(&duplicate).Error
		if err == nil || (!strings.Contains(err.Error(), "users_email_unique") && !strings.Contains(err.Error(), "uni_users_email")) {
			t.Error("the unique email constraint did not reject the duplicate")
		}
	})

	invalidFields := []struct {
		name   string
		column string
		value  any
		reason string
	}{
		{"uppercase email", "email", "NotNormalized@example.test", "users_email_normalized"},
		{"spaces around email", "email", " spaces@example.test ", "users_email_normalized"},
		{"invalid role", "role", "teacher", "users_role_valid"},
		{"null name", "name", nil, "23502"},
		{"null email", "email", nil, "23502"},
		{"null password hash", "password_hash", nil, "23502"},
		{"null role", "role", nil, "23502"},
		{"blank name", "name", " \t", "users_name_not_blank"},
		{"blank email", "email", "", "users_email_not_blank"},
		{"blank password hash", "password_hash", " \t", "users_password_hash_not_blank"},
	}
	for _, test := range invalidFields {
		t.Run(test.name, func(t *testing.T) {
			tx := beginUserTest(t, db)
			user := userFixture("student")
			fields := map[string]any{
				"name":          user.Name,
				"email":         user.Email,
				"password_hash": user.PasswordHash,
				"role":          user.Role,
			}
			fields[test.column] = test.value

			err := tx.Exec(
				"INSERT INTO users (name, email, password_hash, role) VALUES (?, ?, ?, ?)",
				fields["name"], fields["email"], fields["password_hash"], fields["role"],
			).Error
			if err == nil || !strings.Contains(err.Error(), test.reason) {
				t.Errorf("expected the database to reject %s with %s", test.column, test.reason)
			}
		})
	}

	t.Run("uses database timestamp defaults", func(t *testing.T) {
		tx := beginUserTest(t, db)
		user := userFixture("student")

		// Omit the timestamps to test PostgreSQL defaults without GORM filling them in.
		err := tx.Raw(
			"INSERT INTO users (name, email, password_hash, role) VALUES (?, ?, ?, ?) RETURNING id, created_at, updated_at",
			user.Name, user.Email, user.PasswordHash, user.Role,
		).Row().Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)
		if err != nil {
			t.Fatal("could not insert a test user with database defaults")
		}
		if user.ID <= 0 || user.CreatedAt.IsZero() || !user.CreatedAt.Equal(user.UpdatedAt) {
			t.Error("expected a generated ID and matching initial timestamps")
		}
	})

	t.Run("GORM updates only the modification timestamp", func(t *testing.T) {
		tx := beginUserTest(t, db)
		user := userFixture("student")
		previousTime := time.Date(2020, time.January, 1, 0, 0, 0, 0, time.UTC)
		user.CreatedAt = previousTime
		user.UpdatedAt = previousTime

		if err := tx.Create(&user).Error; err != nil {
			t.Fatal("could not create a test user for the update")
		}
		if err := tx.Model(&user).Update("name", "Updated Test User").Error; err != nil {
			t.Fatal("could not update the test user")
		}

		var saved models.User
		if err := tx.First(&saved, user.ID).Error; err != nil {
			t.Fatal("could not read back the updated test user")
		}
		if saved.Name != "Updated Test User" || !saved.CreatedAt.Equal(previousTime) || !saved.UpdatedAt.After(previousTime) {
			t.Error("expected the updated name and modification timestamp with the original creation time")
		}
	})
}

func beginUserTest(t *testing.T, db *gorm.DB) *gorm.DB {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	tx := db.WithContext(ctx).Begin()
	if tx.Error != nil {
		cancel()
		t.Fatal("could not start the User test transaction")
	}
	t.Cleanup(func() {
		defer cancel()
		if err := tx.Rollback().Error; err != nil {
			t.Error("could not roll back the User test transaction")
		}
	})
	return tx
}

func userFixture(role string) models.User {
	return models.User{
		Name:         "Stage 2.1 Test User",
		Email:        fmt.Sprintf("stage21-%d@example.test", time.Now().UnixNano()),
		PasswordHash: "fixture-hash",
		Role:         role,
	}
}
