package tgbot

import (
	"context"
	"time"
)

type Session interface {
	Get(context.Context, string) ([]byte, error)
	Set(context.Context, string, []byte) error
	SetWithExpiration(context.Context, string, []byte, time.Duration) error
	Delete(context.Context, string) error
}
