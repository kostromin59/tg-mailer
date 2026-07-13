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

type Category struct {
	pool *pgxpool.Pool
}

func NewCategory(pool *pgxpool.Pool) *Category {
	return &Category{
		pool: pool,
	}
}

func (c *Category) CreateFull(ctx context.Context, dto models.CreateFullCategoryDTO) (models.Category, error) {
	const op = "repositories.Category.CreateFull"
	log := slog.With(slog.String("op", op))

	tx, err := c.pool.BeginTx(ctx, pgx.TxOptions{
		IsoLevel: pgx.ReadCommitted,
	})
	if err != nil {
		return models.Category{}, fmt.Errorf("%s: %w", op, err)
	}
	defer func() {
		if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			log.Warn("rollback error", slog.String("err", err.Error()))
		}
	}()

	category := models.Category{
		Name:         dto.Name,
		Notification: dto.Notification,
	}

	row := tx.QueryRow(ctx, `INSERT INTO categories(name, company_id, notification) VALUES ($1, $2, $3) RETURNING id`, dto.Name, dto.CompanyID, dto.Notification)
	if err := row.Scan(&category.ID); err != nil {
		return models.Category{}, fmt.Errorf("%s: %w", op, err)
	}

	if _, err := tx.Exec(ctx, `INSERT INTO accounts_categories(account_id, category_id) VALUES ($1, $2)`, dto.AccountID, category.ID); err != nil {
		return models.Category{}, fmt.Errorf("%s: %w", op, err)
	}

	for _, r := range dto.Replies {
		if _, err := tx.Exec(ctx, `INSERT INTO replies(value, category_id) VALUES ($1, $2)`, r.Value, category.ID); err != nil {
			return models.Category{}, fmt.Errorf("%s: %w", op, err)
		}
	}

	for _, ch := range dto.Channels {
		if _, err := tx.Exec(ctx, `INSERT INTO channels(id, url, name) VALUES ($1, $2, $3) ON CONFLICT(id) DO NOTHING`, ch.ID, ch.URL, ch.Name); err != nil {
			return models.Category{}, fmt.Errorf("%s: %w", op, err)
		}
	}

	for _, ch := range dto.Channels {
		if _, err := tx.Exec(ctx, `INSERT INTO channels_categories(channel_id, category_id) VALUES ($1, $2)`, ch.ID, category.ID); err != nil {
			return models.Category{}, fmt.Errorf("%s: %w", op, err)
		}
	}

	for _, k := range dto.Keys {
		if _, err := tx.Exec(ctx, `INSERT INTO keys(type, value, category_id) VALUES ($1, $2, $3)`, k.Type, k.Value, category.ID); err != nil {
			return models.Category{}, fmt.Errorf("%s: %w", op, err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return models.Category{}, fmt.Errorf("%s: %w", op, err)
	}

	return category, nil
}

type CategoryByChannelID struct {
	ID                   int64  `db:"id"`
	CategoryID           int64  `db:"category_id"`
	CategoryName         string `db:"category_name"`
	CategoryNotification bool   `db:"category_notification"`
}

type KeyByCategory struct {
	ID         int64  `db:"id"`
	Type       string `db:"type"`
	Value      string `db:"value"`
	CategoryID int64  `db:"category_id"`
}

func (c *Category) FindWithKeysByChannelIDAndAccountID(ctx context.Context, channelID models.ChannelID, accountID models.AccountID) ([]models.CategoryWithKeysAndChannelCategoryID, error) {
	const op = "repositories.Category.FindWithKeysByChannelID"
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

	rows, err := tx.Query(ctx,
		`SELECT
			cc.id, 
			c.id AS category_id, 
			c.name AS category_name, 
			c.notification AS category_notification
		FROM channels_categories cc
		LEFT JOIN categories c ON cc.category_id = c.id
		LEFT JOIN accounts_categories ac ON c.id = ac.category_id
		WHERE cc.channel_id = $1 AND ac.account_id = $2`, channelID, accountID)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	dbCategories, err := pgx.CollectRows(rows, pgx.RowToStructByName[CategoryByChannelID])
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if len(dbCategories) == 0 {
		return nil, models.ErrCategoryNotFound
	}

	categoryIDs := make([]int64, 0, len(dbCategories))
	for _, dbc := range dbCategories {
		categoryIDs = append(categoryIDs, dbc.CategoryID)
	}

	keyRows, err := tx.Query(ctx, `SELECT id, type, value, category_id FROM keys WHERE category_id = ANY($1)`, categoryIDs)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer keyRows.Close()

	dbKeys, err := pgx.CollectRows(keyRows, pgx.RowToStructByName[KeyByCategory])
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	mappedKeys := make(map[int64][]models.Key, len(categoryIDs))
	for _, dbk := range dbKeys {
		key := models.Key{
			ID:    models.KeyID(dbk.ID),
			Type:  models.KeyType(dbk.Type),
			Value: dbk.Value,
		}

		keys, ok := mappedKeys[dbk.CategoryID]
		if !ok {
			mappedKeys[dbk.CategoryID] = []models.Key{key}
			continue
		}

		mappedKeys[dbk.CategoryID] = append(keys, key)
	}

	categories := make([]models.CategoryWithKeysAndChannelCategoryID, 0, len(dbCategories))
	for _, dbc := range dbCategories {
		categoryWithKeys := models.CategoryWithKeysAndChannelCategoryID{
			ChannelCategoryID: dbc.ID,
			CategoryWithKeys: models.CategoryWithKeys{
				Category: models.Category{
					ID:           models.CategoryID(dbc.CategoryID),
					Name:         dbc.CategoryName,
					Notification: dbc.CategoryNotification,
				},
				Keys: mappedKeys[dbc.CategoryID],
			},
		}

		categories = append(categories, categoryWithKeys)
	}

	return categories, nil
}
