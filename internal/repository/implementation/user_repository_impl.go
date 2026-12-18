package implementation

import (
	"auth/internal/errors"
	"auth/internal/model"
	"context"
	stdErrors "errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepositoryImpl struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepositoryImpl {
	return &UserRepositoryImpl{db: db}
}

// userColumns liste les colonnes lues pour reconstruire un model.User complet.
// Les COALESCE protègent les comptes créés avant l'ajout de ces colonnes, où elles peuvent être NULL.
const userColumns = `id, email, COALESCE(username, ''), COALESCE(first_name, ''), COALESCE(last_name, ''),
	COALESCE(date_of_birth, DATE '0001-01-01'), password, role_id, is_active, created_at, updated_at`

func (r *UserRepositoryImpl) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	var exists bool
	query := "SELECT EXISTS(SELECT 1 FROM public.user WHERE LOWER(email) = LOWER($1))"
	err := r.db.QueryRow(ctx, query, email).Scan(&exists)
	return exists, err
}

func (r *UserRepositoryImpl) Create(ctx context.Context, user *model.User) error {
	query := `
		INSERT INTO public.user (id, email, password, username, first_name, last_name, date_of_birth, role_id, is_active)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING created_at, updated_at
	`
	err := r.db.QueryRow(ctx, query, user.ID, user.Email, user.Password, user.Username, user.FirstName, user.LastName, user.DateOfBirth, user.RoleID, user.IsActive).
		Scan(&user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if stdErrors.As(err, &pgErr) && pgErr.Code == "23505" {
			switch pgErr.ConstraintName {
			case "user_username_lower_idx":
				return errors.ErrorUsernameAlreadyExists
			default:
				return errors.ErrorEmailAlreadyExists
			}
		}
		return err
	}
	return nil
}

func (r *UserRepositoryImpl) ExistsByUsername(ctx context.Context, username string) (bool, error) {
	var exists bool
	query := "SELECT EXISTS(SELECT 1 FROM public.user WHERE LOWER(username) = LOWER($1))"
	err := r.db.QueryRow(ctx, query, username).Scan(&exists)
	return exists, err
}

func (r *UserRepositoryImpl) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	var user model.User
	query := "SELECT " + userColumns + " FROM public.user WHERE LOWER(email) = LOWER($1)"
	err := r.db.QueryRow(ctx, query, email).Scan(&user.ID, &user.Email, &user.Username, &user.FirstName, &user.LastName, &user.DateOfBirth, &user.Password, &user.RoleID, &user.IsActive, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		if stdErrors.Is(err, pgx.ErrNoRows) {
			return nil, errors.ErrorUserNotFound
		}
		return nil, err
	}
	return &user, nil
}

func (r *UserRepositoryImpl) FindByID(ctx context.Context, id string) (*model.User, error) {
	var user model.User
	query := "SELECT " + userColumns + " FROM public.user WHERE id = $1"
	err := r.db.QueryRow(ctx, query, id).Scan(&user.ID, &user.Email, &user.Username, &user.FirstName, &user.LastName, &user.DateOfBirth, &user.Password, &user.RoleID, &user.IsActive, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		if stdErrors.Is(err, pgx.ErrNoRows) {
			return nil, errors.ErrorUserNotFound
		}
		return nil, err
	}
	return &user, nil
}

func (r *UserRepositoryImpl) UpdatePassword(ctx context.Context, userID uuid.UUID, hashedPassword string) error {
	query := `UPDATE public."user" SET password = $1, updated_at = now() WHERE id = $2`
	ct, err := r.db.Exec(ctx, query, hashedPassword, userID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return errors.ErrorUserNotFound
	}
	return nil
}

func (r *UserRepositoryImpl) UpdateEmail(ctx context.Context, userID uuid.UUID, newEmail string) error {
	query := `UPDATE public."user" SET email = $1, updated_at = now() WHERE id = $2`
	ct, err := r.db.Exec(ctx, query, newEmail, userID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return errors.ErrorUserNotFound
	}
	return nil
}

func (r *UserRepositoryImpl) Delete(ctx context.Context, userID uuid.UUID) error {
	query := `DELETE FROM public."user" WHERE id = $1`
	ct, err := r.db.Exec(ctx, query, userID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return errors.ErrorUserNotFound
	}
	return nil
}
