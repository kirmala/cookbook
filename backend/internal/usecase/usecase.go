package usecase

import (
	"errors"
	"fmt"
	"strings"

	"log/slog"

	"github.com/example/cookbook-backend/internal/domain"
	"github.com/example/cookbook-backend/internal/repo"
)

type Usecase struct {
	products repo.ProductRepository
	dishes   repo.DishRepository
	logger   *slog.Logger
}

// NewUsecase accepts repository interfaces (not concrete implementations) to allow easy mocking in tests.
func NewUsecase(p repo.ProductRepository, d repo.DishRepository, logger *slog.Logger) *Usecase {
	return &Usecase{products: p, dishes: d, logger: logger}
}

// Products returns the product repository interface for handlers to call.
func (u *Usecase) Products() repo.ProductRepository { return u.products }
func (u *Usecase) Dishes() repo.DishRepository      { return u.dishes }

var macroMap = map[string]string{
	"!десерт":  "Десерт",
	"!первое":  "Первое",
	"!второе":  "Второе",
	"!напиток": "Напиток",
	"!салат":   "Салат",
	"!суп":     "Суп",
	"!перекус": "Перекус",
}

func (u *Usecase) ParseMacros(name string, formCategory *string) (string, string) {
	// returns cleanedName, category
	lower := strings.ToLower(name)
	for macro, cat := range macroMap {
		if strings.Contains(lower, macro) {
			cleaned := strings.ReplaceAll(name, macro, "")
			cleaned = strings.TrimSpace(cleaned)
			if formCategory != nil && *formCategory != "" {
				return cleaned, *formCategory
			}
			return cleaned, cat
		}
	}
	if formCategory != nil {
		return name, *formCategory
	}
	return name, ""
}

const quantityLimit float64 = 1000000

func (u *Usecase) CalculateKBJU(items []domain.DishItem) (cal, prot, fats, carbs float64, err error) {
	ids := []int64{}
	if len(items) == 0 {
		return 0, 0, 0, 0, errors.New("empty items")
	}
	for _, it := range items {
		ids = append(ids, it.ProductID)
	}
	prods, err := u.dishes.GetProducts(ids)
	if err != nil {
		return 0, 0, 0, 0, err
	}
	for _, it := range items {
		p, ok := prods[it.ProductID]
		if !ok {
			return 0, 0, 0, 0, fmt.Errorf("Продукт %d не найден", it.ProductID)
		}
		if it.Quantity <= 0 {
			return 0, 0, 0, 0, fmt.Errorf("Количество должно быть > 0")
		}
		if it.Quantity > quantityLimit {
			return 0, 0, 0, 0, errors.New("Слишком большое количество")
		}
		factor := it.Quantity / 100.0
		cal += p.Calories * factor
		prot += p.Proteins * factor
		fats += p.Fats * factor
		carbs += p.Carbs * factor
	}
	return
}

func (u *Usecase) CheckDishFlags(items []domain.DishItem) ([]string, map[string]bool, error) {
	// returns allowed flags and map indicating if each flag is allowed
	ids := []int64{}
	for _, it := range items {
		ids = append(ids, it.ProductID)
	}
	prods, err := u.dishes.GetProducts(ids)
	if err != nil {
		return nil, nil, err
	}
	allowed := map[string]bool{"Веган": true, "Без глютена": true, "Без сахара": true}
	for _, it := range items {
		p, ok := prods[it.ProductID]
		if !ok {
			return nil, nil, fmt.Errorf("product %d not found", it.ProductID)
		}
		// fetch flags from DB product table - simplified: we don't have flags here; assume repo.Get returns only kbju
		// For safety, assume not allowed unless flagged. So we'll query product row again via products repo Get
		prodFull, err := u.products.Get(p.ID)
		if err != nil {
			return nil, nil, err
		}
		has := map[string]bool{}
		for _, f := range prodFull.Flags {
			has[f] = true
		}
		if !has["Веган"] {
			allowed["Веган"] = false
		}
		if !has["Без глютена"] {
			allowed["Без глютена"] = false
		}
		if !has["Без сахара"] {
			allowed["Без сахара"] = false
		}
	}
	keys := []string{}
	for k := range allowed {
		keys = append(keys, k)
	}
	return keys, allowed, nil
}
