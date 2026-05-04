package handlers

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"

	"log/slog"

	"github.com/go-chi/chi/v5"

	"github.com/example/cookbook-backend/internal/domain"
	"github.com/example/cookbook-backend/internal/repo"
	"github.com/example/cookbook-backend/internal/usecase"
)

type App struct {
	uc  *usecase.Usecase
	log *slog.Logger
}

// helpers
func isValidURL(u string) bool {
	if u == "" {
		return false
	}
	_, err := url.ParseRequestURI(u)
	return err == nil
}

func isAllowedFlag(f string) bool {
	switch f {
	case "Веган", "Без глютена", "Без сахара":
		return true
	default:
		return false
	}
}

func isAllowedProductCategory(c string) bool {
	switch c {
	case "Замороженный", "Мясной", "Овощи", "Зелень", "Специи", "Крупы", "Консервы", "Жидкость", "Сладости":
		return true
	default:
		return false
	}
}

func isAllowedNeedCooking(n string) bool {
	switch n {
	case "Готовый к употреблению", "Полуфабрикат", "Требует приготовления":
		return true
	default:
		return false
	}
}

func isAllowedDishCategory(c string) bool {
	switch c {
	case "Десерт", "Первое", "Второе", "Напиток", "Салат", "Суп", "Перекус":
		return true
	default:
		return false
	}
}

func RegisterRoutes(r *chi.Mux, uc *usecase.Usecase, logger *slog.Logger) {
	a := &App{uc: uc, log: logger}
	r.Post("/api/products", a.CreateProduct)
	r.Get("/api/products", a.ListProducts)
	r.Get("/api/products/{id}", a.GetProduct)
	r.Put("/api/products/{id}", a.UpdateProduct)
	r.Delete("/api/products/{id}", a.DeleteProduct)

	r.Post("/api/dishes", a.CreateDish)
	r.Get("/api/dishes", a.ListDishes)
	r.Get("/api/dishes/{id}", a.GetDish)
	r.Put("/api/dishes/{id}", a.UpdateDish)
	r.Delete("/api/dishes/{id}", a.DeleteDish)
}

func (a *App) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var p domain.Product
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	// validate required fields
	if len(p.Name) < 2 {
		http.Error(w, "Имя слишком короткое", http.StatusBadRequest)
		return
	}
	if p.Category == "" {
		http.Error(w, "Категория обязательна", http.StatusBadRequest)
		return
	}
	if !isAllowedProductCategory(p.Category) {
		http.Error(w, "Неверная категория", http.StatusBadRequest)
		return
	}
	if p.NeedCooking == "" {
		http.Error(w, "Требуется указать необходимость приготовления", http.StatusBadRequest)
		return
	}
	if !isAllowedNeedCooking(p.NeedCooking) {
		http.Error(w, "Неверное значение необходимости приготовления", http.StatusBadRequest)
		return
	}
	if p.Calories < 0 {
		http.Error(w, "Калории должны быть >= 0", http.StatusBadRequest)
		return
	}
	if p.Proteins < 0 || p.Fats < 0 || p.Carbs < 0 {
		http.Error(w, "Значения КБЖУ должны быть >= 0", http.StatusBadRequest)
		return
	}
	if p.Proteins+p.Fats+p.Carbs > 100.0001 {
		http.Error(w, "Сумма КБЖУ > 100", http.StatusBadRequest)
		return
	}
	// photos validation (URLs, max 5)
	if len(p.Photos) > 5 {
		http.Error(w, "Максимум 5 фото разрешено", http.StatusBadRequest)
		return
	}
	for _, u := range p.Photos {
		if u == "" {
			continue
		}
		if !isValidURL(u) {
			http.Error(w, "Неверный URL фото", http.StatusBadRequest)
			return
		}
	}
	// flags validation
	for _, f := range p.Flags {
		if !isAllowedFlag(f) {
			http.Error(w, "Неверный флаг: "+f, http.StatusBadRequest)
			return
		}
	}

	if err := a.uc.Products().Create(&p); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

func (a *App) ListProducts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	var opts repo.ProductListOpts
	if c := q.Get("category"); c != "" {
		opts.Category = &c
	}
	if n := q.Get("need_cooking"); n != "" {
		opts.NeedCooking = &n
	}
	// support multiple flags: ?flags=Веган&flags=Без%20глютена
	for _, f := range q["flags"] {
		if f != "" {
			opts.Flags = append(opts.Flags, f)
		}
	}
	if s := q.Get("search"); s != "" {
		opts.Search = &s
	}
	opts.Sort = q.Get("sort")
	prods, err := a.uc.Products().List(opts)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(prods)
}

func (a *App) GetProduct(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, _ := strconv.ParseInt(idStr, 10, 64)
	p, err := a.uc.Products().Get(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

func (a *App) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, _ := strconv.ParseInt(idStr, 10, 64)
	var p domain.Product
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	p.ID = id
	if p.Name == "" || len(p.Name) < 2 {
		http.Error(w, "Имя слишком короткое", http.StatusBadRequest)
		return
	}
	if p.Category == "" {
		http.Error(w, "Категория обязательна", http.StatusBadRequest)
		return
	}
	if !isAllowedProductCategory(p.Category) {
		http.Error(w, "Неверная категория", http.StatusBadRequest)
		return
	}
	if p.NeedCooking == "" {
		http.Error(w, "Требуется указать необходимость приготовления", http.StatusBadRequest)
		return
	}
	if !isAllowedNeedCooking(p.NeedCooking) {
		http.Error(w, "Неверное значение необходимости приготовления", http.StatusBadRequest)
		return
	}
	if p.Proteins < 0 || p.Fats < 0 || p.Carbs < 0 {
		http.Error(w, "Значения КБЖУ должны быть >= 0", http.StatusBadRequest)
		return
	}
	if p.Proteins+p.Fats+p.Carbs > 100.0001 {
		http.Error(w, "Сумма КБЖУ > 100", http.StatusBadRequest)
		return
	}
	if len(p.Photos) > 5 {
		http.Error(w, "Максимум 5 фото разрешено", http.StatusBadRequest)
		return
	}
	for _, u := range p.Photos {
		if u == "" {
			continue
		}
		if !isValidURL(u) {
			http.Error(w, "Неверный URL фото", http.StatusBadRequest)
			return
		}
	}
	for _, f := range p.Flags {
		if !isAllowedFlag(f) {
			http.Error(w, "Неверный флаг: "+f, http.StatusBadRequest)
			return
		}
	}
	if err := a.uc.Products().Update(&p); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *App) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, _ := strconv.ParseInt(idStr, 10, 64)
	if err := a.uc.Products().Delete(id); err != nil {
		// detect product in use
		if pie, ok := err.(*repo.ProductInUseError); ok {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]interface{}{"error": "Продукт используется", "dishes": pie.Dishes})
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Dishes
func (a *App) CreateDish(w http.ResponseWriter, r *http.Request) {
	var d domain.Dish
	if err := json.NewDecoder(r.Body).Decode(&d); err != nil {
		http.Error(w, "Ошибка декодирования: "+err.Error(), http.StatusBadRequest)
		return
	}

	// --- 1. Базовая валидация структуры (BVA: min/max) ---
	if len(d.Name) < 2 {
		http.Error(w, "Имя слишком короткое", http.StatusBadRequest)
		return
	}
	if len(d.Composition) == 0 {
		http.Error(w, "Состав обязателен", http.StatusBadRequest)
		return
	}
	// Лимит на порцию (например, 5000г)
	if d.PortionSize <= 0 {
		http.Error(w, "Размер порции должен быть > 0", http.StatusBadRequest)
		return
	}
	if d.PortionSize > 5000 {
		http.Error(w, "Размер порции превышает максимум", http.StatusBadRequest)
		return
	}

	// --- 2. Валидация состава (BVA: quantity) ---
	for _, item := range d.Composition {
		if item.Quantity <= 0 {
			http.Error(w, "Количество должно быть > 0", http.StatusBadRequest)
			return
		}
		if item.Quantity > 1000000 {
			http.Error(w, "Слишком большое количество", http.StatusBadRequest)
			return
		}
	}

	// --- 3. Фото и URL (EP: formats) ---
	if len(d.Photos) > 5 {
		http.Error(w, "Максимум 5 фото разрешено", http.StatusBadRequest)
		return
	}
	for _, u := range d.Photos {
		if u != "" && !isValidURL(u) {
			http.Error(w, "Неверный URL фото", http.StatusBadRequest)
			return
		}
	}

	// --- 4. Категории и макросы ---
	cleaned, cat := a.uc.ParseMacros(d.Name, &d.Category)
	d.Name = cleaned
	if cat != "" {
		d.Category = cat
	}
	if !isAllowedDishCategory(d.Category) {
		http.Error(w, "Неверная категория блюда", http.StatusBadRequest)
		return
	}

	// --- 5. Бизнес-логика КБЖУ ---
	if !d.ManualKBJU {
		// CalculateKBJU внутри должен проверить наличие продуктов в БД (EP: Not Found)
		cal, prot, fats, carbs, err := a.uc.CalculateKBJU(d.Composition)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		d.Calories, d.Proteins, d.Fats, d.Carbs = cal, prot, fats, carbs
	} else {
		// Если ввод ручной, проверяем на отрицательные числа
		if d.Proteins < 0 || d.Fats < 0 || d.Carbs < 0 {
			http.Error(w, "КБЖУ не могут быть отрицательными", http.StatusBadRequest)
			return
		}
	}

	// --- 6. Флаги (EP: Allowed list) ---
	_, allowed, err := a.uc.CheckDishFlags(d.Composition)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	finalFlags := []string{}
	for _, f := range d.Flags {
		if allowed[f] {
			finalFlags = append(finalFlags, f)
		}
	}
	d.Flags = finalFlags

	// --- 7. Сохранение ---
	if err := a.uc.Dishes().Create(&d); err != nil {
		http.Error(w, "Ошибка сохранения", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(d)
}


func (a *App) ListDishes(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	var opts repo.DishListOpts
	if c := q.Get("category"); c != "" {
		opts.Category = &c
	}
	for _, f := range q["flags"] {
		if f != "" {
			opts.Flags = append(opts.Flags, f)
		}
	}
	if s := q.Get("search"); s != "" {
		opts.Search = &s
	}
	ds, err := a.uc.Dishes().List(opts)
	
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ds)
}

func (a *App) GetDish(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, _ := strconv.ParseInt(idStr, 10, 64)
	d, err := a.uc.Dishes().Get(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	// fetch composition with product details
	comp, err := a.uc.Dishes().GetComposition(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	// build response
	type CompItem struct {
		Product  domain.Product `json:"product"`
		Quantity float64        `json:"quantity"`
	}
	out := map[string]interface{}{
		"id":           d.ID,
		"name":         d.Name,
		"photos":       d.Photos,
		"calories":     d.Calories,
		"proteins":     d.Proteins,
		"fats":         d.Fats,
		"carbs":        d.Carbs,
		"portion_size": d.PortionSize,
		"category":     d.Category,
		"flags":        d.Flags,
		"created_at":   d.CreatedAt,
		"updated_at":   d.UpdatedAt,
	}
	items := []CompItem{}
	for _, ci := range comp {
		items = append(items, CompItem{Product: ci.Product, Quantity: ci.Quantity})
	}
	out["composition"] = items
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}

func (a *App) UpdateDish(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, _ := strconv.ParseInt(idStr, 10, 64)
	var d domain.Dish
	if err := json.NewDecoder(r.Body).Decode(&d); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	d.ID = id
	// validate
	if d.Name == "" || len(d.Name) < 2 {
		http.Error(w, "Имя слишком короткое", http.StatusBadRequest)
		return
	}
	if len(d.Composition) == 0 {
		http.Error(w, "Состав обязателен", http.StatusBadRequest)
		return
	}
	if d.PortionSize <= 0 {
		http.Error(w, "Размер порции должен быть > 0", http.StatusBadRequest)
		return
	}
	// macros
	cleaned, cat := a.uc.ParseMacros(d.Name, &d.Category)
	d.Name = cleaned
	if cat != "" {
		d.Category = cat
	}
	if !isAllowedDishCategory(d.Category) {
		http.Error(w, "Неверная категория блюда", http.StatusBadRequest)
		return
	}
	// recalc KBJU only if not manual
	if !d.ManualKBJU {
		cal, prot, fats, carbs, err := a.uc.CalculateKBJU(d.Composition)
		if err == nil {
			d.Calories = cal
			d.Proteins = prot
			d.Fats = fats
			d.Carbs = carbs
		}
	}
	// per-100g check
	if d.PortionSize > 0 {
		per100prot := (d.Proteins / d.PortionSize) * 100.0
		per100fats := (d.Fats / d.PortionSize) * 100.0
		per100carbs := (d.Carbs / d.PortionSize) * 100.0
		if per100prot+per100fats+per100carbs > 100.0001 {
			http.Error(w, "Сумма КБЖУ на 100г > 100", http.StatusBadRequest)
			return
		}
	}
	_, allowed, err := a.uc.CheckDishFlags(d.Composition)
	if err == nil {
		finalFlags := []string{}
		for _, f := range d.Flags {
			if allowed[f] {
				finalFlags = append(finalFlags, f)
			}
		}
		d.Flags = finalFlags
	}
	if err := a.uc.Dishes().Update(&d); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *App) DeleteDish(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, _ := strconv.ParseInt(idStr, 10, 64)
	if err := a.uc.Dishes().Delete(id); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
