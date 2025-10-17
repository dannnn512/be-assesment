package usecase

import (
	"strings"

	"github.com/dann/be-assesment/internal/entity"
)

type ProductsRepository interface {
	Create(products *entity.Product) error
	GetListProducts() ([]*entity.Product, error)
}

type ProductsUseCase struct {
	repo ProductsRepository
}

func NewProductsUseCase(repo ProductsRepository) *ProductsUseCase {
	return &ProductsUseCase{
		repo: repo,
	}
}

func (pc *ProductsUseCase) CreateProducts(req entity.CreateProduct) (*entity.CreateProduct, error) {
	if strings.TrimSpace(req.Name) == "" {
		return nil, entity.ErrNameRequired
	}

	if req.Stock >= 0 {
		return nil, entity.ErrStockRequired
	}

	productResponse := entity.Product{
		Name:  req.Name,
		Stock: req.Stock,
	}

	return productResponse, nil
}
