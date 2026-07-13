package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"

	"tg-mailer/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DBAccount struct {
	ID            string        `db:"id"`
	Username      string        `db:"username"`
	Phone         string        `db:"phone"`
	TGAPIHash     string        `db:"tg_api_hash"`
	CompanyID     sql.NullInt64 `db:"company_id"`
	IsUserAccount bool          `db:"is_user_account"`
	TGAPIID       int32         `db:"tg_api_id"`
}

type Account struct {
	pool *pgxpool.Pool
}

func NewAccount(pool *pgxpool.Pool) *Account {
	return &Account{
		pool: pool,
	}
}

func (a *Account) FindAll(ctx context.Context) ([]models.Account, error) {
	const op = "repositories.Account.FindAll"
	log := slog.With(slog.String("op", op))

	tx, err := a.pool.BeginTx(ctx, pgx.TxOptions{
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

	rows, err := tx.Query(ctx, `SELECT id, username, phone, tg_api_hash, company_id, is_user_account, tg_api_id FROM accounts`)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	dbAccounts, err := pgx.CollectRows(rows, pgx.RowToStructByName[DBAccount])
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if len(dbAccounts) == 0 {
		return nil, fmt.Errorf("%s: %w", op, models.ErrAccountNotFound)
	}

	accounts := make([]models.Account, len(dbAccounts))
	for i, account := range dbAccounts {
		accounts[i] = models.Account{
			ID:        models.AccountID(account.ID),
			Username:  account.Username,
			Phone:     account.Phone,
			TGAPIID:   account.TGAPIID,
			TGAPIHash: account.TGAPIHash,
			// TODO: COMPANY,
			IsUserAccount: account.IsUserAccount,
		}
	}

	return accounts, nil
}
