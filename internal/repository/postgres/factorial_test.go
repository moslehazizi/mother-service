package postgres

import (
	"errors"
	"fmt"
	"mother-service/config"
	"mother-service/internal/domain/entity"
	"mother-service/pkg/database/postgres/mocks"
	"os"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestFactorialRepository_Create_Success(t *testing.T) {
	cfg := &config.Config{
		Postgres: config.Postgres{
			Table: "factorial",
		},
	}
	err := os.Setenv("POSTGRES_TABLE", cfg.Postgres.Table)
	assert.NoError(t, err)

	conn := new(mocks.Connection)
	db, mock, err := conn.OpenConnection()

	repo := NewFactorialRepository(db)
	now := time.Now()

	factorial := &entity.Factorial{
		Model:   gorm.Model{CreatedAt: now, UpdatedAt: now},
		EventID: uuid.New().String(),
		Input:   "5",
		Output:  "120",
	}

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(fmt.Sprintf(`INSERT INTO "%s" ("created_at","updated_at","deleted_at","event_id","input","output") VALUES ($1,$2,$3,$4,$5,$6) RETURNING "id"`, cfg.Postgres.Table))).
		WithArgs(now, now, nil, factorial.EventID, factorial.Input, factorial.Output).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	mock.ExpectCommit()

	err = repo.Create(t.Context(), factorial)

	require.NoError(t, err)
	require.Equal(t, uint(1), factorial.ID)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestFactorialRepository_Create_DBError(t *testing.T) {
	cfg := &config.Config{
		Postgres: config.Postgres{
			Table: "factorial",
		},
	}
	err := os.Setenv("POSTGRES_TABLE", cfg.Postgres.Table)
	assert.NoError(t, err)

	conn := new(mocks.Connection)
	db, mock, err := conn.OpenConnection()
	require.NoError(t, err)

	repo := NewFactorialRepository(db)
	now := time.Now()

	factorial := &entity.Factorial{
		Model:   gorm.Model{CreatedAt: now, UpdatedAt: now},
		EventID: uuid.New().String(),
		Input:   "5",
		Output:  "120",
	}

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(fmt.Sprintf(`INSERT INTO "%s" ("created_at","updated_at","deleted_at","event_id","input","output") VALUES ($1,$2,$3,$4,$5,$6) RETURNING "id"`, cfg.Postgres.Table))).
		WithArgs(now, now, nil, factorial.EventID, factorial.Input, factorial.Output).
		WillReturnError(errors.New("insert failed"))
	mock.ExpectRollback()

	err = repo.Create(t.Context(), factorial)

	require.Error(t, err)
	require.Contains(t, err.Error(), "failed to create factorial record")
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestFactorialRepository_Create_DuplicateEvent(t *testing.T) {
	cfg := &config.Config{
		Postgres: config.Postgres{
			Table: "factorial",
		},
	}
	err := os.Setenv("POSTGRES_TABLE", cfg.Postgres.Table)
	assert.NoError(t, err)

	conn := new(mocks.Connection)
	db, mock, err := conn.OpenConnection()

	repo := NewFactorialRepository(db)
	now := time.Now()

	factorial := &entity.Factorial{
		Model:   gorm.Model{CreatedAt: now, UpdatedAt: now},
		EventID: uuid.New().String(),
		Input:   "5",
		Output:  "120",
	}

	duplicateErr := &pgconn.PgError{
		Code:    "23505",
		Message: "duplicate key value violates unique constraint",
	}

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(fmt.Sprintf(`INSERT INTO "%s" ("created_at","updated_at","deleted_at","event_id","input","output") VALUES ($1,$2,$3,$4,$5,$6) RETURNING "id"`, cfg.Postgres.Table))).
		WithArgs(now, now, nil, factorial.EventID, factorial.Input, factorial.Output).
		WillReturnError(duplicateErr)
	mock.ExpectRollback()

	err = repo.Create(t.Context(), factorial)

	require.NoError(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}
