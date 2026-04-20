package usecase

import (
	"io"
	"testing"

	"log/slog"

	"github.com/example/cookbook-backend/internal/domain"
	"github.com/example/cookbook-backend/internal/repo"
)

// mockDishRepo implements repo.DishRepository for testing CalculateKBJU
type mockDishRepo struct{}

func (m *mockDishRepo) Create(d *domain.Dish) error        { return nil }
func (m *mockDishRepo) Get(id int64) (*domain.Dish, error) { return nil, nil }
func (m *mockDishRepo) List() ([]domain.Dish, error)       { return nil, nil }
func (m *mockDishRepo) Update(d *domain.Dish) error        { return nil }
func (m *mockDishRepo) Delete(id int64) error              { return nil }
func (m *mockDishRepo) GetProducts(ids []int64) (map[int64]domain.Product, error) {
	// Return two products with known KBJU per 100g
	return map[int64]domain.Product{
		1: {ID: 1, Name: "P1", Calories: 100, Proteins: 10, Fats: 5, Carbs: 20},
		2: {ID: 2, Name: "P2", Calories: 200, Proteins: 20, Fats: 10, Carbs: 40},
	}, nil
}

// mockProductRepo minimal to satisfy constructor; not used in this test
type mockProductRepo struct{}

func (m *mockProductRepo) Create(p *domain.Product) error                           { return nil }
func (m *mockProductRepo) Get(id int64) (*domain.Product, error)                    { return nil, nil }
func (m *mockProductRepo) List(opts repo.ProductListOpts) ([]domain.Product, error) { return nil, nil }
func (m *mockProductRepo) Update(p *domain.Product) error                           { return nil }
func (m *mockProductRepo) Delete(id int64) error                                    { return nil }

func TestCalculateKBJU(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{}))
	uc := NewUsecase(&mockProductRepo{}, nil, logger)

	items := []domain.DishItem{
		{ProductID: 1, Quantity: 150}, // 1.5 * product1
		{ProductID: 2, Quantity: 50},  // 0.5 * product2
	}
	cal, prot, fats, carbs, err := uc.CalculateKBJU(items)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}

	// expected: calories = 100*1.5 + 200*0.5 = 150 + 100 = 250
	if cal != 250 {
		t.Fatalf("expected cal 250 got %v", cal)
	}
	// proteins: 10*1.5 + 20*0.5 = 15 + 10 = 25
	if prot != 25 {
		t.Fatalf("expected prot 25 got %v", prot)
	}
	// fats: 5*1.5 + 10*0.5 = 7.5 + 5 = 12.5
	if fats != 12.5 {
		t.Fatalf("expected fats 12.5 got %v", fats)
	}
	// carbs: 20*1.5 + 40*0.5 = 30 + 20 = 50
	if carbs != 50 {
		t.Fatalf("expected carbs 50 got %v", carbs)
	}
}
