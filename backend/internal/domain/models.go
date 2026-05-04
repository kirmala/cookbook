package domain

import "time"

type Product struct {
	ID          int64      `json:"id"`
	Name        string     `json:"name"`
	Photos      []string   `json:"photos"`
	Calories    float64    `json:"calories"` // per 100g
	Proteins    float64    `json:"proteins"` // per 100g
	Fats        float64    `json:"fats"`     // per 100g
	Carbs       float64    `json:"carbs"`    // per 100g
	Composition *string    `json:"composition,omitempty"`
	Category    string     `json:"category"`
	NeedCooking string     `json:"need_cooking"`
	Flags       []string   `json:"flags"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   *time.Time `json:"updated_at,omitempty"`
}

type DishItem struct {
	ProductID int64   `json:"product_id"`
	Quantity  float64 `json:"quantity"` // grams per portion
}

type Dish struct {
	ID          int64      `json:"id"`
	Name        string     `json:"name"`
	Photos      []string   `json:"photos"`
	Calories    float64    `json:"calories"` // per portion
	Proteins    float64    `json:"proteins"`
	Fats        float64    `json:"fats"`
	Carbs       float64    `json:"carbs"`
	Composition []DishItem `json:"composition"`
	PortionSize float64    `json:"portion_size"`
	Category    string     `json:"category"`
	Flags       []string   `json:"flags"`
	ManualKBJU  bool       `json:"manual_kbju"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   *time.Time `json:"updated_at,omitempty"`
}
