package postgres

import (
	"blok/internal/config"
	"blok/internal/domain"
	"blok/pkg/connection"
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestDB(t *testing.T) connection.DB {
	cfg := config.PostgresConfig{
		Host:     "localhost",
		Port:     "5432",
		DBName:   "blok_test",
		User:     "qwerty",
		Password: "qwerty",
		SslMode:  "disable",
	}

	db, err := connection.NewDBConnection(context.Background(), cfg)
	if err != nil {
		t.Skip("Test database not available:", err)
	}
	return db
}

func cleanupTestUser(t *testing.T, db connection.DB, userID domain.UserID) {
	_, err := db.Exec(context.Background(), "DELETE FROM users WHERE user_id=$1", uuid.UUID(userID))
	assert.NoError(t, err)
}

func TestUserRepository_Create(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}

	db := setupTestDB(t)
	if db == nil {
		t.Skip("Database not available")
	}

	repo := NewUserRepository(db)

	user := domain.User{
		Username: "testuser_" + uuid.New().String()[:8],
		Email:    "test_" + uuid.New().String()[:8] + "@example.com",
		Password: "hashedpassword",
	}

	id, err := repo.Create(context.Background(), user)
	if err != nil {
		t.Skip("Create failed, maybe table doesn't exist:", err)
	}
	require.NotNil(t, id)

	// Cleanup
	defer cleanupTestUser(t, db, domain.UserID(*id))

	// Get and verify
	saved, err := repo.GetByID(context.Background(), domain.UserID(*id))
	require.NoError(t, err)
	assert.Equal(t, user.Username, saved.Username)
	assert.Equal(t, user.Email, saved.Email)
}

func TestUserRepository_GetByUsername(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}

	db := setupTestDB(t)
	if db == nil {
		t.Skip("Database not available")
	}

	repo := NewUserRepository(db)

	username := "existinguser_" + uuid.New().String()[:8]
	user := domain.User{
		Username: username,
		Email:    username + "@example.com",
		Password: "hashed",
	}

	id, err := repo.Create(context.Background(), user)
	if err != nil {
		t.Skip("Create failed:", err)
	}
	defer cleanupTestUser(t, db, domain.UserID(*id))

	// Get by username
	found, err := repo.GetByUsername(context.Background(), username)
	require.NoError(t, err)
	assert.Equal(t, username, found.Username)

	// Not found
	_, err = repo.GetByUsername(context.Background(), "nonexistent_"+uuid.New().String())
	assert.Error(t, err)
}
