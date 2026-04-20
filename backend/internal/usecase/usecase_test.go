package usecase

import (
	"errors"
	"reflect"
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

func TestCalculateKBJU_TableDriven(t *testing.T) {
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
			name:      "empty items",
			items:     []domain.DishItem{},
			mockData:  map[int64]domain.Product{},
			wantCal:   0,
			wantProt:  0,
			wantFats:  0,
			wantCarbs: 0,
		},
		{
			name: "zero quantity (boundary)",
			items: []domain.DishItem{
				{ProductID: 1, Quantity: 0},
			},
			mockData: map[int64]domain.Product{
				1: {ID: 1, Calories: 200, Proteins: 10, Fats: 5, Carbs: 20},
			},
			wantCal:   0,
			wantProt:  0,
			wantFats:  0,
			wantCarbs: 0,
		},
		{
			name: "small negative (boundary)",
			items: []domain.DishItem{
				{ProductID: 1, Quantity: -0.001},
			},
			mockData: map[int64]domain.Product{
				1: {ID: 1, Calories: 200, Proteins: 10, Fats: 5, Carbs: 20},
			},
			wantErr: true,
		},
		{
			name: "negative quantity",
			items: []domain.DishItem{
				{ProductID: 1, Quantity: -50},
			},
			mockData: map[int64]domain.Product{
				1: {ID: 1, Calories: 200, Proteins: 10, Fats: 5, Carbs: 20},
			},
			wantErr: true,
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
			name: "repo error",
			items: []domain.DishItem{
				{ProductID: 1, Quantity: 100},
			},
			mockErr: errors.New("db error"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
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

			got := []float64{cal, prot, fats, carbs}
			want := []float64{tt.wantCal, tt.wantProt, tt.wantFats, tt.wantCarbs}

			if !reflect.DeepEqual(got, want) {
				t.Errorf("got %v, want %v", got, want)
			}
		})
	}
}
