package repositories

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"tg-mailer/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DBUser struct {
	ID   int64  `db:"id"`
	Name string `db:"name"`
}

type User struct {
	pool *pgxpool.Pool
}

func NewUser(pool *pgxpool.Pool) *User {
	return &User{
		pool: pool,
	}
}

func (u *User) FindByID(ctx context.Context, id models.UserID) (models.User, error) {
	const op = "repositories.User.FindByID"
	log := slog.With(slog.String("op", op))

	tx, err := u.pool.BeginTx(ctx, pgx.TxOptions{
		AccessMode: pgx.ReadOnly,
		IsoLevel:   pgx.ReadCommitted,
	})
	if err != nil {
		return models.User{}, fmt.Errorf("%s: %w", op, err)
	}
	defer func() {
		if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			log.Warn("rollback error", slog.String("err", err.Error()))
		}
	}()

	dbUser := DBUser{}
	row := tx.QueryRow(ctx, `SELECT id, name FROM users WHERE id = $1`, id)
	if err := row.Scan(&dbUser.ID, &dbUser.Name); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.User{}, fmt.Errorf("%s: %w", op, models.ErrUserNotFound)
		}

		return models.User{}, fmt.Errorf("%s: %w", op, err)
	}

	user := models.User{
		ID:   models.UserID(dbUser.ID),
		Name: dbUser.Name,
	}

	return user, nil
}

func (u *User) FindByCategoryID(ctx context.Context, categoryID models.CategoryID) ([]models.User, error) {
	const op = "repositories.User.FindByCategoryID"
	log := slog.With(slog.String("op", op))

	tx, err := u.pool.BeginTx(ctx, pgx.TxOptions{
		AccessMode: pgx.ReadOnly,
		IsoLevel:   pgx.ReadCommitted,
	})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer func() {
		if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			log.Warn("rollback error", slog.String("err", err.Error()))
		}
	}()

	rows, err := tx.Query(ctx,
		`SELECT 
			u.id, u.name 
		FROM categories c
		LEFT JOIN companies comp ON c.company_id = comp.id
		LEFT JOIN users_companies uc ON comp.id = uc.company_id
		LEFT JOIN users u ON uc.user_id = u.id
		WHERE c.id = $1`, categoryID)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	dbUsers, err := pgx.CollectRows(rows, pgx.RowToStructByName[DBUser])
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if len(dbUsers) == 0 {
		return nil, fmt.Errorf("%s: %w", op, models.ErrAccountNotFound)
	}

	users := make([]models.User, 0, len(dbUsers))
	for _, dbu := range dbUsers {
		users = append(users, models.User{
			ID:   models.UserID(dbu.ID),
			Name: dbu.Name,
		})
	}

	return users, nil
}
