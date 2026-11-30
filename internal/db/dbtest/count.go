package dbtest

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync/atomic"

	"github.com/jackc/pgx/v5"
)

// Penghitung query untuk test performa (cek N+1, D-228). Pool aplikasi buatan
// NewPool selalu memasang queryCounter; ia hanya menghitung bila ctx query
// dibuat dengan CountQueries, jadi test lain tidak terpengaruh.

type counterKey struct{}

// CountQueries memberi ctx yang query-nya dihitung, beserta penghitungnya.
// Satu query atau satu batch dihitung satu kali (satu perjalanan ke database).
func CountQueries(ctx context.Context) (context.Context, *atomic.Int64) {
	n := new(atomic.Int64)
	return context.WithValue(ctx, counterKey{}, n), n
}

// queryCounter adalah tracer pgx untuk query biasa dan batch.
type queryCounter struct{}

func add(ctx context.Context) {
	if n, ok := ctx.Value(counterKey{}).(*atomic.Int64); ok {
		n.Add(1)
	}
}

func (queryCounter) TraceQueryStart(ctx context.Context, _ *pgx.Conn, d pgx.TraceQueryStartData) context.Context {
	add(ctx)
	if os.Getenv("REVIOTEN_TRACE_SQL") != "" && ctx.Value(counterKey{}) != nil {
		line := strings.TrimSpace(d.SQL)
		if i := strings.Index(line, "\n"); i > 0 {
			line = line[:i]
		}
		fmt.Fprintln(os.Stderr, "SQL", line)
	}
	return ctx
}

func (queryCounter) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

func (queryCounter) TraceBatchStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceBatchStartData) context.Context {
	add(ctx)
	return ctx
}

func (queryCounter) TraceBatchQuery(context.Context, *pgx.Conn, pgx.TraceBatchQueryData) {}

func (queryCounter) TraceBatchEnd(context.Context, *pgx.Conn, pgx.TraceBatchEndData) {}
