package repo

import (
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

type ProductRepo struct {
	db *sql.DB
}

func NewProductRepo(db *sql.DB) *ProductRepo { return &ProductRepo{db: db} }

type DishRepo struct {
	db *sql.DB
}

func NewDishRepo(db *sql.DB) *DishRepo { return &DishRepo{db: db} }

var ErrNotFound = errors.New("not found")

// ProductInUseError returned when product cannot be deleted because it's used by dishes
type ProductInUseError struct {
	Dishes []struct {
		ID   int64
		Name string
	}
}

func (e *ProductInUseError) Error() string {
	if len(e.Dishes) == 0 {
		return "product in use"
	}
	names := []string{}
	for _, d := range e.Dishes {
		names = append(names, d.Name)
	}
	return "product is used in dishes: " + strings.Join(names, ", ")
}

// helper to scan photos and flags stored as jsonb
func scanStringArray(data []byte) []string {
	var out []string
	if data == nil {
		return out
	}
	_ = json.Unmarshal(data, &out)
	return out
}

func toNullTime(t *time.Time) interface{} {
	if t == nil {
		return nil
	}
	return *t
}
