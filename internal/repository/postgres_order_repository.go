package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/rcase31/clob/internal/domain"

	_ "github.com/jackc/pgx/v5/stdlib"
)

var ErrNotFoundDB = errors.New("order not found")

type PostgresOrderRepository struct {
	db *sql.DB
}

func NewPostgresOrderRepository(db *sql.DB) *PostgresOrderRepository {
	return &PostgresOrderRepository{db: db}
}

// EnsureSchema creates the orders table if it doesn't exist.
func (r *PostgresOrderRepository) EnsureSchema(ctx context.Context) error {
	_, err := r.db.ExecContext(ctx, `
        CREATE TABLE IF NOT EXISTS orders (
            id TEXT PRIMARY KEY,
            type TEXT,
            limit_price TEXT,
            quantity BIGINT,
            account_id TEXT,
            book_id TEXT,
            currency TEXT,
            status TEXT,
            created_at TIMESTAMPTZ,
            updated_at TIMESTAMPTZ
        )
    `)
	return err
}

func (r *PostgresOrderRepository) Save(ctx context.Context, o domain.Order) (domain.Order, error) {
	_, err := r.db.ExecContext(ctx, `
        INSERT INTO orders (id, type, limit_price, quantity, account_id, book_id, currency, status, created_at, updated_at)
        VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
    `, o.ID, string(o.Type), o.LimitPrice.String(), o.Quantity, o.AcountID, o.BookID, string(o.Currency), string(o.Status), o.CreatedAt, o.UpdatedAt)
	return o, err
}

func (r *PostgresOrderRepository) GetByID(ctx context.Context, id string) (domain.Order, error) {
	row := r.db.QueryRowContext(ctx, `
        SELECT id, type, limit_price, quantity, account_id, book_id, currency, status, created_at, updated_at
        FROM orders WHERE id = $1
    `, id)

	var o domain.Order
	err := row.Scan(&o.ID, &o.Type, &o.LimitPrice, &o.Quantity, &o.AcountID, &o.BookID, &o.Currency, &o.Status, &o.CreatedAt, &o.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Order{}, ErrNotFoundDB
		}
		return domain.Order{}, err
	}
	return o, nil
}

func (r *PostgresOrderRepository) Update(ctx context.Context, o domain.Order) (domain.Order, error) {
	res, err := r.db.ExecContext(ctx, `
        UPDATE orders SET type=$2, limit_price=$3, quantity=$4, account_id=$5, book_id=$6, currency=$7, status=$8, created_at=$9, updated_at=$10
        WHERE id=$1
    `, o.ID, string(o.Type), o.LimitPrice.String(), o.Quantity, o.AcountID, o.BookID, string(o.Currency), string(o.Status), o.CreatedAt, o.UpdatedAt)
	if err != nil {
		return domain.Order{}, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return domain.Order{}, err
	}
	if n == 0 {
		return domain.Order{}, ErrNotFoundDB
	}
	return o, nil
}

func (r *PostgresOrderRepository) Delete(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM orders WHERE id=$1`, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFoundDB
	}
	return nil
}
