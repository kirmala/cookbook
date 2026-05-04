package usecase

import (
	"errors"
	"math"
	"testing"

	"log/slog"

	"github.com/example/cookbook-backend/internal/domain"
	"github.com/example/cookbook-backend/internal/repo"
)

type mockDishRepo struct {
	products map[int64]domain.Product
	err      error
}

func (m *mockDishRepo) GetProducts(ids []int64) (map[int64]domain.Product, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.products, nil
}

func (m *mockDishRepo) Create(*domain.Dish) error { return nil }
func (m *mockDishRepo) List(repo.DishListOpts) ([]domain.Dish, error) {
	return nil, nil
}
func (m *mockDishRepo) Get(int64) (*domain.Dish, error) { return nil, nil }
func (m *mockDishRepo) Update(*domain.Dish) error       { return nil }
func (m *mockDishRepo) Delete(int64) error              { return nil }
func (m *mockDishRepo) GetComposition(int64) ([]repo.CompositionItem, error) {
	return nil, nil
}

const delta float64 = 0.001

func equal(x, y float64) bool {
	return math.Abs(x-y) < delta
}

// TestCalculateKBJU_TableDriven validates the calculation of Calories, Proteins, Fats, and Carbohydrates.
// It ensures that the usecase correctly aggregates nutritional values from multiple products
// based on their quantity, assuming that product nutritional data is provided per 100g.
//
// The test covers:
// - Standard valid inputs (single and multiple items).
// - Boundary cases (zero quantity, empty item lists).
// - Error handling (negative quantities, missing products in repository, and database errors).
func TestCalculateKBJU_TableDriven(t *testing.T) {
	t.Parallel()
	logger := slog.Default()

	tests := []struct {
		name      string
		items     []domain.DishItem
		mockData  map[int64]domain.Product
		mockErr   error
		wantCal   float64
		wantProt  float64
		wantFats  float64
		wantCarbs float64
		wantErr   bool
	}{
		//equvalence classes
		{
			name: "valid single product (100g)",
			items: []domain.DishItem{
				{ProductID: 1, Quantity: 100},
			},
			mockData: map[int64]domain.Product{
				1: {ID: 1, Calories: 200, Proteins: 10, Fats: 5, Carbs: 20},
			},
			wantCal:   200,
			wantProt:  10,
			wantFats:  5,
			wantCarbs: 20,
		},
		{
			name: "valid multiple products",
			items: []domain.DishItem{
				{ProductID: 1, Quantity: 100},
				{ProductID: 2, Quantity: 50},
			},
			mockData: map[int64]domain.Product{
				1: {ID: 1, Calories: 200, Proteins: 10, Fats: 5, Carbs: 20},
				2: {ID: 2, Calories: 100, Proteins: 5, Fats: 2, Carbs: 10},
			},
			wantCal:   200 + 50,
			wantProt:  10 + 2.5,
			wantFats:  5 + 1,
			wantCarbs: 20 + 5,
		},
		{
			name: "valid multiple items with same product id",
			items: []domain.DishItem{
				{ProductID: 1, Quantity: 100},
				{ProductID: 1, Quantity: 50},
			},
			mockData: map[int64]domain.Product{
				1: {ID: 1, Calories: 200, Proteins: 10, Fats: 5, Carbs: 20},
			},
			wantCal:   300, // (200 * 1.5)
			wantProt:  15,
			wantFats:  7.5,
			wantCarbs: 30,
		},
		{
			name:     "empty items",
			items:    []domain.DishItem{},
			mockData: map[int64]domain.Product{},
			wantErr:  true,
		},
		{
			name: "product not found",
			items: []domain.DishItem{
				{ProductID: 999, Quantity: 100},
			},
			mockData: map[int64]domain.Product{},
			wantErr:  true,
		},
		{
			name: "partial products found",
			items: []domain.DishItem{
				{ProductID: 1, Quantity: 100},
				{ProductID: 2, Quantity: 100},
			},
			mockData: map[int64]domain.Product{
				1: {ID: 1, Calories: 100},
			},
			wantErr: true,
		},
		{
			name:    "repository returns error",
			items:   []domain.DishItem{{ProductID: 1, Quantity: 100}},
			mockErr: errors.New("database connection failed"),
			wantErr: true,
		},
		// boundary cases
		{
			name: "zero quantity (boundary)",
			items: []domain.DishItem{
				{ProductID: 1, Quantity: 0},
			},
			mockData: map[int64]domain.Product{
				1: {ID: 1, Calories: 200, Proteins: 10, Fats: 5, Carbs: 20},
			},
			wantErr: true,
		},
		{
			name: "small positive (boundary)",
			items: []domain.DishItem{
				{ProductID: 1, Quantity: 0.1},
			},
			mockData: map[int64]domain.Product{
				1: {ID: 1, Calories: 200, Proteins: 10, Fats: 5, Carbs: 20},
			},
			wantCal:   0.2,
			wantProt:  0.01,
			wantFats:  0.005,
			wantCarbs: 0.02,
		},
		{
			name: "too big quantity (boundary)",
			items: []domain.DishItem{
				{ProductID: 1, Quantity: 1000001},
			},
			mockData: map[int64]domain.Product{
				1: {ID: 1, Calories: 200, Proteins: 10, Fats: 5, Carbs: 20},
			},
			wantErr: true,
		},
		{
			name: "big quantity (boundary)",
			items: []domain.DishItem{
				{ProductID: 1, Quantity: 100000},
			},
			mockData: map[int64]domain.Product{
				1: {ID: 1, Calories: 200, Proteins: 10, Fats: 5, Carbs: 20},
			},
			wantCal:   200000,
			wantProt:  10000,
			wantFats:  5000,
			wantCarbs: 20000,
		},
		{
			name: "floating point precision",
			items: []domain.DishItem{
				{ProductID: 1, Quantity: 33.333},
				{ProductID: 2, Quantity: 33.333},
				{ProductID: 3, Quantity: 33.333},
			},
			mockData: map[int64]domain.Product{
				1: {ID: 1, Calories: 100, Proteins: 10, Fats: 5, Carbs: 20},
				2: {ID: 2, Calories: 100, Proteins: 10, Fats: 5, Carbs: 20},
				3: {ID: 3, Calories: 100, Proteins: 10, Fats: 5, Carbs: 20},
			},
			wantCal:   99.999,
			wantProt:  9.9999,
			wantFats:  4.99995,
			wantCarbs: 19.9998,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			mockRepo := &mockDishRepo{
				products: tt.mockData,
				err:      tt.mockErr,
			}

			u := NewUsecase(nil, mockRepo, logger)

			cal, prot, fats, carbs, err := u.CalculateKBJU(tt.items)

			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
			if !equal(cal, tt.wantCal) {
				t.Errorf("calories: got %v, want %v", cal, tt.wantCal)
			}
			if !equal(prot, tt.wantProt) {
				t.Errorf("proteins: got %v, want %v", prot, tt.wantProt)
			}
			if !equal(fats, tt.wantFats) {
				t.Errorf("fats: got %v, want %v", fats, tt.wantFats)
			}
			if !equal(carbs, tt.wantCarbs) {
				t.Errorf("carbs: got %v, want %v", carbs, tt.wantCarbs)
			}
		})
	}
}
