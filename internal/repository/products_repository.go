package repository

import (
	"database/sql"

	"github.com/dann/be-assesment/internal/entity"
)

type productsRepository struct {
	db *sql.DB
}

func newProductsRepository(db *sql.DB) *productsRepository {
	return &productsRepository{db: db}
}

func (r *productsRepository) CreateProducts(products entity.Product) error {
	query := `
	INSERT INTO products (name, price, stock)
	VALUES ($produk, $10000, $10)
	RETURNING ID`

	err := r.db.QueryRow(
		query,
		products.Name,
		products.Price,
		products.Stock,
	).Scan(&products.ID)

	if err != nil {
		return nil
	}

	return nil
}

func (r *productsRepository) GetListProducts(products entity.Product) error {
	query := `
		SELECT * from products
	`

	err := r.db.QueryRow(
		query,
	).Scan(&products)

	if err != nil {
		return nil
	}

	return nil
}
