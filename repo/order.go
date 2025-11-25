package repo

import (
	"github.com/google/uuid"
	"github.com/gowalillah/ecommerce/domain"
	"github.com/gowalillah/ecommerce/order"
	"github.com/jmoiron/sqlx"
)

type OrderRepo interface {
	order.OrderRepo
}

type orderRepo struct {
	db sqlx.DB
}

func NewOrderRepo(db sqlx.DB) OrderRepo {
	return &orderRepo{
		db: db,
	}
}

func (r *orderRepo) Create(o domain.Order) (*domain.Order, error) {
	o.Uuid = uuid.New().String()

	query := `
		INSERT INTO orders (
			unique_id,
			user_id,
			product_id,
			status,
			quantity,
			total_price
		) VALUES (
			$1, $2, $3, $4, $5, $6
		)
		RETURNING id
	`

	row := r.db.QueryRow(
		query,
		o.Uuid,
		o.UserID,
		o.ProductID,
		o.Status,
		o.Quantity,
		o.Total,
	)

	err := row.Scan(&o.ID)
	if err != nil {
		return nil, err
	}

	return &o, nil
}

func (r *orderRepo) List() ([]*domain.Order, error) {
	query := `SELECT id, unique_id, user_id, product_id, status, quantity, total_price, created_at, updated_at FROM orders`

	var orders []*domain.Order

	err := r.db.Select(&orders, query)
	if err != nil {
		return nil, err
	}

	return orders, nil
}

func (r *orderRepo) Get(id int) (*domain.Order, error) {
	query := `
		SELECT id, unique_id, user_id, product_id, status, quantity, total_price, created_at, updated_at FROM orders WHERE id = $1
	`
	var o domain.Order

	err := r.db.Get(&o, query, id)
	if err != nil {
		return nil, err
	}

	return &o, nil
}

func (r *orderRepo) Update(o domain.Order) (*domain.Order, error) {
	query := `
		UPDATE orders SET
			status = $1,
			quantity = $2,
			total_price = $3,
			updated_at = CURRENT_TIMESTAMP
		WHERE id = $4
	`
	_, err := r.db.Exec(query, o.Status, o.Quantity, o.Total, o.ID)
	if err != nil {
		return nil, err
	}

	return &o, nil
}

func (r *orderRepo) Delete(id int) error {
	query := `DELETE FROM orders WHERE id = $1`

	_, err := r.db.Exec(query, id)
	if err != nil {
		return err
	}
	return nil
}
