package apitests

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProductLifecycle(t *testing.T) {
	cleanupDB(t, db)

	// Create
	payload := map[string]any{
		"name":         "Тестовый продукт",
		"category":     "Овощи",
		"need_cooking": "Готовый к употреблению",
		"calories":     50.0,
		"proteins":     1.0,
		"fats":         0.5,
		"carbs":        10.0,
		"flags":        []string{"Веган"},
	}
	resp, body := request(t, http.MethodPost, "/api/products", payload)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(body))

	var created map[string]any
	require.NoError(t, json.Unmarshal(body, &created))
	id := int64(created["id"].(float64))
	assert.Equal(t, payload["name"], created["name"])

	// Get
	resp, body = request(t, http.MethodGet, fmt.Sprintf("/api/products/%d", id), nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var fetched map[string]any
	require.NoError(t, json.Unmarshal(body, &fetched))
	assert.Equal(t, id, int64(fetched["id"].(float64)))
	assert.Equal(t, payload["name"], fetched["name"])

	// Update
	updatePayload := map[string]any{
		"name":         "Обновленный продукт",
		"category":     "Овощи",
		"calories":     60.0,
		"need_cooking": "Готовый к употреблению",
	}
	resp, body = request(t, http.MethodPut, fmt.Sprintf("/api/products/%d", id), updatePayload)
	require.Equal(t, http.StatusNoContent, resp.StatusCode, string(body))

	// Get again to verify update
	resp, body = request(t, http.MethodGet, fmt.Sprintf("/api/products/%d", id), nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.NoError(t, json.Unmarshal(body, &fetched))
	assert.Equal(t, "Обновленный продукт", fetched["name"])
	assert.Equal(t, 60.0, fetched["calories"])

	// Delete
	resp, body = request(t, http.MethodDelete, fmt.Sprintf("/api/products/%d", id), nil)
	require.Equal(t, http.StatusNoContent, resp.StatusCode)

	// Get after delete should fail
	resp, body = request(t, http.MethodGet, fmt.Sprintf("/api/products/%d", id), nil)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}

func TestProductValidation(t *testing.T) {
	cleanupDB(t, db)

	testCases := []struct {
		name       string
		payload    map[string]any
		wantStatus int
		wantError  string
	}{
		{
			name: "valid product",
			payload: map[string]any{
				"name":         "Валидный продукт",
				"category":     "Овощи",
				"need_cooking": "Готовый к употреблению",
				"calories":     50.0,
				"proteins":     1.0,
				"fats":         0.5,
				"carbs":        10.0,
			},
			wantStatus: http.StatusOK,
		},
		{
			name: "boundary name min length",
			payload: map[string]any{
				"name":         "AB",
				"category":     "Овощи",
				"need_cooking": "Готовый к употреблению",
				"calories":     10.0,
				"proteins":     1.0,
				"fats":         0.0,
				"carbs":        1.0,
			},
			wantStatus: http.StatusOK,
		},
		{
			name: "boundary name too short",
			payload: map[string]any{
				"name":         "A",
				"category":     "Овощи",
				"need_cooking": "Готовый к употреблению",
				"calories":     10.0,
				"proteins":     1.0,
				"fats":         0.0,
				"carbs":        1.0,
			},
			wantStatus: http.StatusBadRequest,
			wantError:  "Имя слишком короткое",
		},
		{
			name: "boundary KBJU sum exactly 100",
			payload: map[string]any{
				"name":         "Максимум КБЖУ",
				"category":     "Овощи",
				"need_cooking": "Готовый к употреблению",
				"calories":     400.0,
				"proteins":     20.0,
				"fats":         30.0,
				"carbs":        50.0, // Итого 100г
			},
			wantStatus: http.StatusOK,
		},
		{
			name: "boundary KBJU sum too large",
			payload: map[string]any{
				"name":         "Продукт",
				"category":     "Овощи",
				"need_cooking": "Готовый к употреблению",
				"calories":     300.0,
				"proteins":     50.0,
				"fats":         40.0,
				"carbs":        20.1,
			},
			wantStatus: http.StatusBadRequest,
			wantError:  "Сумма КБЖУ > 100",
		},
		{
			name: "boundary photos max count",
			payload: map[string]any{
				"name":         "Продукт",
				"category":     "Овощи",
				"need_cooking": "Готовый к употреблению",
				"calories":     10.0,
				"proteins":     1.0,
				"fats":         0.0,
				"carbs":        1.0,
				"photos": []string{
					"https://example.com/1.jpg",
					"https://example.com/2.jpg",
					"https://example.com/3.jpg",
					"https://example.com/4.jpg",
					"https://example.com/5.jpg",
				},
			},
			wantStatus: http.StatusOK,
		},
		{
			name: "boundary photos too many",
			payload: map[string]any{
				"name":         "Много фото",
				"category":     "Овощи",
				"need_cooking": "Готовый к употреблению",
				"calories":     10.0,
				"proteins":     1.0,
				"fats":         0.0,
				"carbs":        1.0,
				"photos": []string{
					"1.jpg", "2.jpg", "3.jpg", "4.jpg", "5.jpg", "6.jpg",
				},
			},
			wantStatus: http.StatusBadRequest,
			wantError:  "Максимум 5 фото разрешено",
		},
		{
			name: "equivalence invalid category",
			payload: map[string]any{
				"name":         "Продукт",
				"category":     "Неверная категория",
				"need_cooking": "Готовый к употреблению",
				"calories":     10.0,
				"proteins":     1.0,
				"fats":         0.0,
				"carbs":        1.0,
			},
			wantStatus: http.StatusBadRequest,
			wantError:  "Неверная категория",
		},
		{
			name: "equivalence invalid need_cooking",
			payload: map[string]any{
				"name":         "Продукт",
				"category":     "Овощи",
				"need_cooking": "Неверное значение",
				"calories":     10.0,
				"proteins":     1.0,
				"fats":         0.0,
				"carbs":        1.0,
			},
			wantStatus: http.StatusBadRequest,
			wantError:  "Неверное значение необходимости приготовления",
		},
		{
			name: "equivalence invalid photo URL",
			payload: map[string]any{
				"name":         "Продукт",
				"category":     "Овощи",
				"need_cooking": "Готовый к употреблению",
				"calories":     10.0,
				"proteins":     1.0,
				"fats":         0.0,
				"carbs":        1.0,
				"photos":       []string{"not-a-url"},
			},
			wantStatus: http.StatusBadRequest,
			wantError:  "Неверный URL фото",
		},
		{
			name: "equivalence invalid flags",
			payload: map[string]any{
				"name":         "Продукт",
				"category":     "Овощи",
				"need_cooking": "Готовый к употреблению",
				"calories":     10.0,
				"proteins":     1.0,
				"fats":         0.0,
				"carbs":        1.0,
				"flags":        []string{"Неверный флаг"},
			},
			wantStatus: http.StatusBadRequest,
			wantError:  "Неверный флаг",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			resp, body := request(t, http.MethodPost, "/api/products", tc.payload)
			assert.Equal(t, tc.wantStatus, resp.StatusCode)
			if tc.wantError != "" {
				assert.Contains(t, string(body), tc.wantError)
			}
		})
	}
}

func TestProductFiltering(t *testing.T) {
	cleanupDB(t, db)

	// Create test products
	products := []map[string]any{
		{
			"name":         "Морковь",
			"category":     "Овощи",
			"need_cooking": "Готовый к употреблению",
			"calories":     40.0,
			"proteins":     1.0,
			"fats":         0.2,
			"carbs":        9.0,
			"flags":        []string{"Веган", "Без сахара"},
		},
		{
			"name":         "Стейк",
			"category":     "Мясной",
			"need_cooking": "Требует приготовления",
			"calories":     250.0,
			"proteins":     25.0,
			"fats":         15.0,
			"carbs":        0.0,
			"flags":        []string{"Без сахара"},
		},
		{
			"name":         "Молоко",
			"category":     "Жидкость",
			"need_cooking": "Готовый к употреблению",
			"calories":     60.0,
			"proteins":     3.0,
			"fats":         3.0,
			"carbs":        5.0,
			"flags":        []string{"Веган"}, // assuming milk can be plant-based
		},
	}

	var createdIDs []int64
	for _, p := range products {
		resp, body := request(t, http.MethodPost, "/api/products", p)
		require.Equal(t, http.StatusOK, resp.StatusCode)
		var created map[string]any
		require.NoError(t, json.Unmarshal(body, &created))
		createdIDs = append(createdIDs, int64(created["id"].(float64)))
	}

	// Test category filter
	resp, body := request(t, http.MethodGet, "/api/products?category=Овощи", nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var filtered []map[string]any
	require.NoError(t, json.Unmarshal(body, &filtered))
	assert.Len(t, filtered, 1)
	assert.Equal(t, "Морковь", filtered[0]["name"])

	// Test flags filter
	resp, body = request(t, http.MethodGet, "/api/products?flags=Веган", nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.NoError(t, json.Unmarshal(body, &filtered))
	assert.Len(t, filtered, 2) // Морковь and Молоко

	// Test search
	resp, body = request(t, http.MethodGet, "/api/products?search=мор", nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.NoError(t, json.Unmarshal(body, &filtered))
	assert.Len(t, filtered, 1)
	assert.Equal(t, "Морковь", filtered[0]["name"])

	// Test combined filters
	resp, body = request(t, http.MethodGet, "/api/products?category=Овощи&flags=Веган&search=мор", nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.NoError(t, json.Unmarshal(body, &filtered))
	assert.Len(t, filtered, 1)
	assert.Equal(t, "Морковь", filtered[0]["name"])
}

func TestProductBusinessRules(t *testing.T) {
	cleanupDB(t, db)

	// Create product
	product := createProduct(t, map[string]any{
		"name":         "Морковь",
		"category":     "Овощи",
		"need_cooking": "Готовый к употреблению",
		"calories":     40.0,
		"proteins":     1.0,
		"fats":         0.2,
		"carbs":        9.0,
		"flags":        []string{"Веган"},
	})
	productID := int64(product["id"].(float64))

	// Create dish using the product
	dish := createDish(t, map[string]any{
		"name":         "Салат",
		"category":     "Салат",
		"portion_size": 100.0,
		"composition": []map[string]any{
			{"product_id": productID, "quantity": 50.0},
		},
		"flags": []string{"Веган"},
	})

	// Try to delete product - should fail
	resp, body := request(t, http.MethodDelete, fmt.Sprintf("/api/products/%d", productID), nil)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	var errResp map[string]any
	require.NoError(t, json.Unmarshal(body, &errResp))
	assert.Equal(t, "Продукт используется", errResp["error"])
	if dishes, ok := errResp["dishes"].([]any); ok {
		assert.Len(t, dishes, 1)
		assert.Equal(t, dish["id"], dishes[0].(map[string]any)["ID"])
	}

	// Verify product still exists
	resp, body = request(t, http.MethodGet, fmt.Sprintf("/api/products/%d", productID), nil)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// Verify dish still exists
	dishID := int64(dish["id"].(float64))
	resp, body = request(t, http.MethodGet, fmt.Sprintf("/api/dishes/%d", dishID), nil)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}
