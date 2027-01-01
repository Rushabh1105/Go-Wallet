package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/Rushabh1105/Go-Wallet/monolith/internal/user/model"
)

type UserRepository interface {
	Create(ctx context.Context, user *model.User) error
	FindByID(ctx context.Context, id string) (*model.User, error)
	FindByEmail(ctx context.Context, email string) (*model.User, error)
	Update(ctx context.Context, user *model.User) error
	CreateTx(ctx context.Context, tx *sql.Tx, user *model.User) error
	SoftDelete(ctx context.Context, id string) error
	UpdateAvatar(ctx context.Context, id string, path string) error
}

type mysqlUserRepository struct {
	db *sql.DB
}

func NewMySQLUserRepository(db *sql.DB) UserRepository {
	return &mysqlUserRepository{db: db}
}

func (repo *mysqlUserRepository) Create(ctx context.Context, user *model.User) error {
	query := "INSERT INTO users (id, full_name, email, password_hash) VALUES (?, ?, ?, ?)"
	_, err := repo.db.ExecContext(ctx, query, user.ID, user.FullName, user.Email, user.PasswordHash)
	return err
}

func (repo *mysqlUserRepository) FindByID(ctx context.Context, id string) (*model.User, error) {
	query := "SELECT id, full_name, email, password_hash, created_at, updated_at, deleted_at FROM users WHERE id = ? AND deleted_at IS NULL"
	var user model.User

	err := repo.db.QueryRowContext(ctx, query, id).Scan(&user.ID, &user.FullName, &user.Email, &user.PasswordHash, &user.CreatedAt, &user.UpdatedAt, &user.DeletedAt)

	if err != nil {
		if err == sql.ErrNoRows	{
			return nil, errors.New("User not found")
		}
	}
	return &user, nil
}

func (repo *mysqlUserRepository) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	query := "SELECT id, full_name, email, password_hash, created_at, updated_at, deleted_at FROM users WHERE email = ? AND deleted_at IS NULL"
	var user model.User

	err := repo.db.QueryRowContext(ctx, query, email).Scan(&user.ID, &user.FullName, &user.Email, &user.PasswordHash, &user.CreatedAt, &user.UpdatedAt, &user.DeletedAt)

	if err != nil {
		if err == sql.ErrNoRows	{
			return nil, errors.New("User not found")
		}
	}
	return &user, nil
}

func (repo *mysqlUserRepository) Update(ctx context.Context, user *model.User) error {
	query := "UPDATE users SET full_name = ? WHERE id = ? AND deleted_at IS NULL"

	_, err := repo.db.ExecContext(ctx, query, user.FullName, user.ID)

	if err != nil {
		return err
	}

	return nil
}

func (repo *mysqlUserRepository) CreateTx(ctx context.Context, tx *sql.Tx, user *model.User) error {
	query := `INSERT INTO users (id, full_name, email, password_hash) VALUES (?, ?, ?, ?)`
	_, err := tx.ExecContext(ctx, query, user.ID, user.FullName, user.Email, user.PasswordHash)
	return err
}

func (repo *mysqlUserRepository) SoftDelete(ctx context.Context, id string) error {
	query := `UPDATE users SET deleted_at = NOW() WHERE id = ? AND deleted_at IS NULL`
	result, err := repo.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("User not found")
	}

	return nil
}


func (repo *mysqlUserRepository) UpdateAvatar(ctx context.Context, id string, path string) error {
	query := `UPDATE users SET avatar_url = ? WHERE id = ? AND deleted_at IS NULL`
	_, err := repo.db.ExecContext(ctx, query, path, id)

	return err
}