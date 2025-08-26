package oracle

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// Быстрая проверка подключения (только Ping)
func PingOne(ctx context.Context, c ConnCfg) error {
	dsn, err := BuildDSN(c)
	if err != nil {
		return err
	}
	db, err := sql.Open("godror", dsn)
	if err != nil {
		return fmt.Errorf("[%s] sql.Open: %w", c.GetName(), err)
	}
	defer db.Close()
	return db.PingContext(ctx)
}

// Параллельный Ping со стеклянным потолком parallel и общим timeoutPerDB
func PingAll(parent context.Context, conns []ConnCfg, parallel int, timeoutPerDB time.Duration) map[string]error {
	if parallel <= 0 {
		parallel = 6
	}
	sem := make(chan struct{}, parallel)
	type res struct {
		name string
		err  error
	}
	out := make(map[string]error, len(conns))
	ch := make(chan res, len(conns))

	for _, c := range conns {
		c := c
		sem <- struct{}{}
		go func() {
			defer func() { <-sem }()
			ctx, cancel := context.WithTimeout(parent, timeoutPerDB)
			defer cancel()
			err := PingOne(ctx, c)
			ch <- res{c.GetName(), err}
		}()
	}
	for range conns {
		r := <-ch
		out[r.name] = r.err
	}
	return out
}
