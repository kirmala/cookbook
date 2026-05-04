package apitests

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDishLifecycle(t *testing.T) {
	cleanupDB(t, db)

	// Create product first
	product := createProduct(t, map[string]any{
		"name":         "Курица",
		"category":     "Мясной",
		"need_cooking": "Требует приготовления",
		"calories":     200.0,
		"proteins":     25.0,
		"fats":         10.0,
		"carbs":        0.0,
		"flags":        []string{"Без сахара"},
	})
	productID := int64(product["id"].(float64))

	// Create dish
	payload := map[string]any{
		"name":         "!второе Жареная курица",
		"portion_size": 150.0,
		"composition": []map[string]any{
			{"product_id": productID, "quantity": 150.0},
		},
		"flags": []string{"Без сахара"},
	}
	resp, body := request(t, http.MethodPost, "/api/dishes", payload)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(body))

	var created map[string]any
	require.NoError(t, json.Unmarshal(body, &created))
	id := int64(created["id"].(float64))
	assert.Equal(t, created["name"], "Жареная курица")
	assert.Equal(t, created["category"], "Второе") // Should set category based on macros
	assert.Greater(t, created["calories"], 0.0)    // Should calculate KBJU

	// Get
	resp, body = request(t, http.MethodGet, fmt.Sprintf("/api/dishes/%d", id), nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var fetched map[string]any
	require.NoError(t, json.Unmarshal(body, &fetched))
	assert.Equal(t, fetched["name"], "Жареная курица")
	assert.Equal(t, fetched["category"], "Второе") // Should set category based on macros
	assert.Greater(t, fetched["calories"], 0.0)    // Should calculate KBJU

	// Update
	updatePayload := map[string]any{
		"name":         "!второе Запеченная курица",
		"portion_size": 200.0,
		"composition": []map[string]any{
			{"product_id": productID, "quantity": 150.0},
		},
		"flags": []string{"Без сахара"},
	}
	resp, body = request(t, http.MethodPut, fmt.Sprintf("/api/dishes/%d", id), updatePayload)
	require.Equal(t, http.StatusNoContent, resp.StatusCode, string(body))

	// Get again to verify update
	resp, body = request(t, http.MethodGet, fmt.Sprintf("/api/dishes/%d", id), nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.NoError(t, json.Unmarshal(body, &fetched))
	assert.Equal(t, "Запеченная курица", fetched["name"])
	assert.Equal(t, 200.0, fetched["portion_size"])

	// Delete
	resp, body = request(t, http.MethodDelete, fmt.Sprintf("/api/dishes/%d", id), nil)
	require.Equal(t, http.StatusNoContent, resp.StatusCode)

	// Get after delete should fail
	resp, body = request(t, http.MethodGet, fmt.Sprintf("/api/dishes/%d", id), nil)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}

func TestDishValidation(t *testing.T) {
	cleanupDB(t, db)

	// Create product for composition
	product := createProduct(t, map[string]any{
		"name":         "Рис",
		"category":     "Крупы",
		"need_cooking": "Требует приготовления",
		"calories":     130.0,
		"proteins":     2.5,
		"fats":         0.5,
		"carbs":        28.0,
		"flags":        []string{"Веган", "Без глютена"},
	})
	productID := int64(product["id"].(float64))

	testCases := []struct {
		name       string
		payload    map[string]any
		wantStatus int
		wantError  string
	}{
		{
			name: "valid dish",
			payload: map[string]any{
				"name":         "Рисовая каша",
				"category":     "Первое",
				"portion_size": 200.0,
				"composition": []map[string]any{
					{"product_id": productID, "quantity": 50.0},
				},
			},
			wantStatus: http.StatusOK,
		},
		{
			name: "boundary portion_size zero", // первое невалидное (снизу)
			payload: map[string]any{
				"name":         "Пустота",
				"category":     "Салат",
				"portion_size": 0.0,
				"composition":  []map[string]any{{"product_id": productID, "quantity": 10.0}},
			},
			wantStatus: http.StatusBadRequest,
			wantError:  "Размер порции должен быть > 0",
		},
		{
			name: "boundary portion_size min",
			payload: map[string]any{
				"name":         "Маленькая порция",
				"category":     "Салат",
				"portion_size": 1.0,
				"composition": []map[string]any{
					{"product_id": productID, "quantity": 1.0},
				},
			},
			wantStatus: http.StatusOK,
		},
		{
			name: "boundary portion_size max limit",
			payload: map[string]any{
				"name":         "Максимальная порция",
				"category":     "Второе",
				"portion_size": 5000.0,
				"composition":  []map[string]any{{"product_id": productID, "quantity": 100.0}},
			},
			wantStatus: http.StatusOK,
		},
		{
			name: "boundary portion_size too large",
			payload: map[string]any{
				"name":         "Слишком большая порция",
				"category":     "Второе",
				"portion_size": 5000.1,
				"composition":  []map[string]any{{"product_id": productID, "quantity": 100.0}},
			},
			wantStatus: http.StatusBadRequest,
			wantError:  "Размер порции превышает максимум",
		},
		{
			name: "boundary quantity max valid",
			payload: map[string]any{
				"name":         "Максимальный ингредиент",
				"category":     "Второе",
				"portion_size": 100.0,
				"composition": []map[string]any{
					{"product_id": productID, "quantity": 1000000.0},
				},
			},
			wantStatus: http.StatusOK,
		},
		{
			name: "boundary quantity too large",
			payload: map[string]any{
				"name":         "Большая порция",
				"category":     "Второе",
				"portion_size": 100.0,
				"composition": []map[string]any{
					{"product_id": productID, "quantity": 1000000.1}, // > limit
				},
			},
			wantStatus: http.StatusBadRequest,
			wantError:  "Слишком большое количество",
		},
		{
			name: "boundary quantity min valid",
			payload: map[string]any{
				"name":         "Минимальный ингредиент",
				"category":     "Второе",
				"portion_size": 100.0,
				"composition": []map[string]any{
					{"product_id": productID, "quantity": 0.1},
				},
			},
			wantStatus: http.StatusOK,
		},
		{
			name: "boundary quantity zero",
			payload: map[string]any{
				"name":         "Рис без риса",
				"category":     "Второе",
				"portion_size": 100.0,
				"composition": []map[string]any{
					{"product_id": productID, "quantity": 0.0},
				},
			},
			wantStatus: http.StatusBadRequest,
			wantError:  "Количество должно быть > 0",
		},
		{
			name: "boundary empty composition",
			payload: map[string]any{
				"name":         "Пустое блюдо",
				"category":     "Салат",
				"portion_size": 100.0,
				"composition":  []map[string]any{},
			},
			wantStatus: http.StatusBadRequest,
			wantError:  "Состав обязателен",
		},
		{
			name: "equivalence invalid category",
			payload: map[string]any{
				"name":         "Блюдо",
				"category":     "Неверная категория",
				"portion_size": 100.0,
				"composition": []map[string]any{
					{"product_id": productID, "quantity": 50.0},
				},
			},
			wantStatus: http.StatusBadRequest,
			wantError:  "Неверная категория",
		},
		{
			name: "equivalence invalid product id",
			payload: map[string]any{
				"name":         "Блюдо",
				"category":     "Салат",
				"portion_size": 100.0,
				"composition": []map[string]any{
					{"product_id": 99999, "quantity": 50.0},
				},
			},
			wantStatus: http.StatusBadRequest,
			wantError:  "Продукт 99999 не найден",
		},
		{
			name: "equivalence negative portion",
			payload: map[string]any{
				"name": "Анти-еда", "category": "Салат",
				"portion_size": -10.0,
				"composition":  []map[string]any{{"product_id": productID, "quantity": 10.0}},
			},
			wantStatus: http.StatusBadRequest,
			wantError:  "Размер порции должен быть > 0",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			resp, body := request(t, http.MethodPost, "/api/dishes", tc.payload)
			assert.Equal(t, tc.wantStatus, resp.StatusCode, string(body))
			if tc.wantError != "" {
				assert.Contains(t, string(body), tc.wantError)
			}
		})
	}
}

func TestDishFiltering(t *testing.T) {
	cleanupDB(t, db)

	// Create products
	veganProduct := createProduct(t, map[string]any{
		"name":         "Тофу",
		"category":     "Мясной",
		"need_cooking": "Готовый к употреблению",
		"calories":     120.0,
		"proteins":     8.0,
		"fats":         6.0,
		"carbs":        3.0,
		"flags":        []string{"Веган", "Без глютена"},
	})
	nonVeganProduct := createProduct(t, map[string]any{
		"name":         "Курица",
		"category":     "Мясной",
		"need_cooking": "Требует приготовления",
		"calories":     200.0,
		"proteins":     25.0,
		"fats":         10.0,
		"carbs":        0.0,
		"flags":        []string{"Без сахара"},
	})

	// Create dishes
	dishes := []map[string]any{
		{
			"name":         "салат Тофу",
			"category":     "Салат",
			"portion_size": 150.0,
			"composition": []map[string]any{
				{"product_id": int64(veganProduct["id"].(float64)), "quantity": 100.0},
			},
			"flags": []string{"Веган"},
		},
		{
			"name":         "Куриный суп",
			"category":     "Суп",
			"portion_size": 250.0,
			"composition": []map[string]any{
				{"product_id": int64(nonVeganProduct["id"].(float64)), "quantity": 150.0},
			},
			"flags": []string{"Без сахара"},
		},
	}

	var createdIDs []int64
	for _, d := range dishes {
		resp, body := request(t, http.MethodPost, "/api/dishes", d)
		require.Equal(t, http.StatusOK, resp.StatusCode)
		var created map[string]any
		require.NoError(t, json.Unmarshal(body, &created))
		createdIDs = append(createdIDs, int64(created["id"].(float64)))
	}

	// Test category filter
	resp, body := request(t, http.MethodGet, "/api/dishes?category=Салат", nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var filtered []map[string]any
	require.NoError(t, json.Unmarshal(body, &filtered))
	assert.Len(t, filtered, 1)
	assert.Equal(t, "салат Тофу", filtered[0]["name"])

	// Test flags filter
	resp, body = request(t, http.MethodGet, "/api/dishes?flags=Веган", nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.NoError(t, json.Unmarshal(body, &filtered))
	assert.Len(t, filtered, 1)
	assert.Equal(t, "салат Тофу", filtered[0]["name"])

	// Test search
	resp, body = request(t, http.MethodGet, "/api/dishes?search=салат", nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.NoError(t, json.Unmarshal(body, &filtered))
	assert.Len(t, filtered, 1)
	assert.Equal(t, "салат Тофу", filtered[0]["name"])

	// Test combined filters
	resp, body = request(t, http.MethodGet, "/api/dishes?category=Салат&flags=Веган&search=тофу", nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.NoError(t, json.Unmarshal(body, &filtered))
	assert.Len(t, filtered, 1)
	assert.Equal(t, "салат Тофу", filtered[0]["name"])
}

func TestDishBusinessRules(t *testing.T) {
	cleanupDB(t, db)

	// Create dish with mixed products to test flag filtering
	veganProduct := createProduct(t, map[string]any{
		"name":         "Тофу",
		"category":     "Мясной",
		"need_cooking": "Готовый к употреблению",
		"calories":     120.0,
		"proteins":     8.0,
		"fats":         6.0,
		"carbs":        3.0,
		"flags":        []string{"Веган", "Без глютена", "Без сахара"},
	})
	veganID := int64(veganProduct["id"].(float64))

	nonVeganProduct := createProduct(t, map[string]any{
		"name":         "Курица",
		"category":     "Мясной",
		"need_cooking": "Требует приготовления",
		"calories":     200.0,
		"proteins":     25.0,
		"fats":         10.0,
		"carbs":        0.0,
		"flags":        []string{"Без сахара"},
	})
	nonVeganID := int64(nonVeganProduct["id"].(float64))

	// Create dish with mixed products
	dishPayload := map[string]any{
		"name":         "Микс салат",
		"category":     "Салат",
		"portion_size": 200.0,
		"composition": []map[string]any{
			{"product_id": veganID, "quantity": 100.0},
			{"product_id": nonVeganID, "quantity": 100.0},
		},
		"flags": []string{"Веган", "Без глютена", "Без сахара"}, // Request all flags
	}

	resp, body := request(t, http.MethodPost, "/api/dishes", dishPayload)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(body))

	var created map[string]any
	require.NoError(t, json.Unmarshal(body, &created))
	dishID := int64(created["id"].(float64))

	// Get the dish and check flags - should only have Без сахара
	resp, body = request(t, http.MethodGet, fmt.Sprintf("/api/dishes/%d", dishID), nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var fetched map[string]any
	require.NoError(t, json.Unmarshal(body, &fetched))
	flags := fetched["flags"].([]any)
	assert.Len(t, flags, 1)
	assert.Equal(t, "Без сахара", flags[0])
}
