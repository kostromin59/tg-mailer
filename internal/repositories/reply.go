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

type DBReply struct {
	ID    int64  `db:"id"`
	Value string `db:"value"`
}

type Reply struct {
	pool *pgxpool.Pool
}

func NewReply(pool *pgxpool.Pool) *Reply {
	return &Reply{
		pool: pool,
	}
}

func (r *Reply) FindRandomByChannelCategoryID(ctx context.Context, id int64) (models.Reply, error) {
	const op = "repositories.Reply.FindRandomByChannelCategoryID"
	log := slog.With(slog.String("op", op))

	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{
		AccessMode: pgx.ReadOnly,
		IsoLevel:   pgx.ReadCommitted,
	})
	if err != nil {
		return models.Reply{}, fmt.Errorf("%s: %w", op, err)
	}
	defer func() {
		if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			log.Warn("rollback error", slog.String("err", err.Error()))
		}
	}()

	dbReply := DBReply{}
	row := tx.QueryRow(ctx,
		`SELECT 
			r.id,
			r.value 
		FROM channels_categories cc
		LEFT JOIN categories c ON cc.category_id = c.id
		LEFT JOIN replies r ON c.id = r.category_id
		WHERE cc.id = $1
		ORDER BY RANDOM()`, id)

	if err := row.Scan(&dbReply.ID, &dbReply.Value); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.Reply{}, fmt.Errorf("%s: %w", op, models.ErrReplyNotFound)
		}

		return models.Reply{}, fmt.Errorf("%s: %w", op, err)
	}

	reply := models.Reply{
		ID:    models.ReplyID(dbReply.ID),
		Value: dbReply.Value,
	}

	return reply, nil
}
