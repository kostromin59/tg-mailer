package tdclient

import (
	"context"
	"maps"
	"math/rand"
	"slices"
	"sync"

	"tg-mailer/internal/models"
)

type PoolTdlibAuthorizer interface {
	AskCode(id string, username string) <-chan string
}

type Pool struct {
	accounts   map[string]*Client
	mu         sync.RWMutex
	ctx        context.Context
	authorizer PoolTdlibAuthorizer
}

func NewPool(ctx context.Context, authorizer PoolTdlibAuthorizer) *Pool {
	return &Pool{
		accounts:   map[string]*Client{},
		ctx:        ctx,
		authorizer: authorizer,
	}
}

func (p *Pool) Register(account models.Account) (*Client, error) {
	client := New(string(account.ID), account.Username, account.Phone, account.TGAPIHash, account.TGAPIID)
	if err := client.Start(p.ctx, p.authorizer); err != nil {
		return nil, err
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	p.accounts[client.ID()] = client

	return client, nil
}

func (p *Pool) TakeByID(id string) (*Client, bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	client, ok := p.accounts[id]
	return client, ok
}

func (p *Pool) TakeRandom() string {
	p.mu.RLock()
	defer p.mu.RUnlock()

	ids := slices.Collect(maps.Keys(p.accounts))
	randomID := ids[rand.Intn(len(ids))]

	return randomID
}
