package repo

import "github.com/example/cookbook-backend/internal/domain"

// ProductRepository defines methods used by the application to manage products.
type ProductRepository interface {
	Create(p *domain.Product) error
	Get(id int64) (*domain.Product, error)
	List(opts ProductListOpts) ([]domain.Product, error)
	Update(p *domain.Product) error
	Delete(id int64) error
}

// DishRepository defines methods used by the application to manage dishes.
type DishRepository interface {
	Create(d *domain.Dish) error
	Get(id int64) (*domain.Dish, error)
	List(opts DishListOpts) ([]domain.Dish, error)
	Update(d *domain.Dish) error
	Delete(id int64) error
	// GetProducts returns products by ids with fields necessary for KBJU calculation.
	GetProducts(ids []int64) (map[int64]domain.Product, error)
	// GetComposition returns composition entries with product details.
	GetComposition(dishID int64) ([]CompositionItem, error)
}

// CompositionItem couples a product with its quantity in a dish composition.
type CompositionItem struct {
	Product  domain.Product
	Quantity float64
}
