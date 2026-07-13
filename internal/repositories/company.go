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

type DBCompany struct {
	ID          int64  `db:"id"`
	Name        string `db:"name"`
	IsActivated bool   `db:"is_activated"`
}

type Company struct {
	pool *pgxpool.Pool
}

func NewCompany(pool *pgxpool.Pool) *Company {
	return &Company{
		pool: pool,
	}
}

func (c *Company) FindActivatedByUserID(ctx context.Context, userID models.UserID) ([]models.Company, error) {
	const op = "repositories.Company.FindActivatedByUserID"
	log := slog.With(slog.String("op", op))

	tx, err := c.pool.BeginTx(ctx, pgx.TxOptions{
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

	rows, err := tx.Query(ctx, `SELECT c.id, c.name, c.is_activated FROM users_companies uc LEFT JOIN companies c ON c.id = uc.company_id WHERE c.is_activated = true AND uc.user_id = $1`, userID)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	dbCompanies, err := pgx.CollectRows(rows, pgx.RowToStructByName[DBCompany])
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if len(dbCompanies) == 0 {
		return nil, fmt.Errorf("%s: %w", op, models.ErrCompanyNotFound)
	}

	companies := make([]models.Company, len(dbCompanies))
	for i, company := range dbCompanies {
		companies[i] = models.Company{
			ID:          models.CompanyID(company.ID),
			Name:        company.Name,
			IsActivated: company.IsActivated,
		}
	}

	return companies, nil
}
