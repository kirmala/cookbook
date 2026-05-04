package repo

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/example/cookbook-backend/internal/domain"
)

func (r *DishRepo) Create(d *domain.Dish) error {
	photos, _ := json.Marshal(d.Photos)
	flags, _ := json.Marshal(d.Flags)
	comp, _ := json.Marshal(d.Composition)
	now := time.Now().UTC()
	err := r.db.QueryRow(`
        INSERT INTO dishes (name, photos, calories, proteins, fats, carbs, composition, portion_size, category, flags, manual_kbju, created_at)
        VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12) RETURNING id, created_at
    `, d.Name, photos, d.Calories, d.Proteins, d.Fats, d.Carbs, comp, d.PortionSize, d.Category, flags, d.ManualKBJU, now).Scan(&d.ID, &d.CreatedAt)
	if err != nil {
		return err
	}
	// insert dish_items
	for _, it := range d.Composition {
		if _, err := r.db.Exec(`INSERT INTO dish_items (dish_id, product_id, quantity) VALUES ($1,$2,$3)`, d.ID, it.ProductID, it.Quantity); err != nil {
			return err
		}
	}
	return nil
}

func (r *DishRepo) Get(id int64) (*domain.Dish, error) {
	row := r.db.QueryRow(`SELECT id,name,photos,calories,proteins,fats,carbs,composition,portion_size,category,flags,manual_kbju,created_at,updated_at FROM dishes WHERE id=$1`, id)
	var d domain.Dish
	var photosData, flagsData, compData []byte
	var updated sql.NullTime
	if err := row.Scan(&d.ID, &d.Name, &photosData, &d.Calories, &d.Proteins, &d.Fats, &d.Carbs, &compData, &d.PortionSize, &d.Category, &flagsData, &d.ManualKBJU, &d.CreatedAt, &updated); err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	json.Unmarshal(photosData, &d.Photos)
	json.Unmarshal(flagsData, &d.Flags)
	json.Unmarshal(compData, &d.Composition)
	if updated.Valid {
		t := updated.Time
		d.UpdatedAt = &t
	}
	return &d, nil
}

type DishListOpts struct {
	Category *string
	Flags    []string
	Search   *string
}

func (r *DishRepo) List(opts DishListOpts) ([]domain.Dish, error) {
	where := []string{"1=1"}
	args := []interface{}{}
	i := 1
	if opts.Category != nil {
		where = append(where, fmt.Sprintf("category=$%d", i))
		args = append(args, *opts.Category)
		i++
	}
	for _, f := range opts.Flags {
		where = append(where, fmt.Sprintf("flags @> $%d", i))
		b, _ := json.Marshal([]string{f})
		args = append(args, b)
		i++
	}
	if opts.Search != nil {
		where = append(where, fmt.Sprintf("LOWER(name) LIKE $%d", i))
		args = append(args, "%"+strings.ToLower(*opts.Search)+"%")
		i++
	}

	q := fmt.Sprintf("SELECT id,name,photos,calories,proteins,fats,carbs,composition,portion_size,category,flags,manual_kbju,created_at,updated_at FROM dishes WHERE %s ORDER BY name", strings.Join(where, " AND "))
	rows, err := r.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Dish
	for rows.Next() {
		var d domain.Dish
		var photosData, flagsData, compData []byte
		var updated sql.NullTime
		if err := rows.Scan(&d.ID, &d.Name, &photosData, &d.Calories, &d.Proteins, &d.Fats, &d.Carbs, &compData, &d.PortionSize, &d.Category, &flagsData, &d.ManualKBJU, &d.CreatedAt, &updated); err != nil {
			return nil, err
		}
		json.Unmarshal(photosData, &d.Photos)
		json.Unmarshal(flagsData, &d.Flags)
		json.Unmarshal(compData, &d.Composition)
		if updated.Valid {
			t := updated.Time
			d.UpdatedAt = &t
		}
		out = append(out, d)
	}
	return out, nil
}

// GetComposition returns composition items with product details for a dish
func (r *DishRepo) GetComposition(dishID int64) ([]CompositionItem, error) {
	q := `SELECT p.id,p.name,p.photos,p.calories,p.proteins,p.fats,p.carbs,p.composition,p.category,p.need_cooking,p.flags,di.quantity FROM products p JOIN dish_items di ON p.id=di.product_id WHERE di.dish_id=$1`
	rows, err := r.db.Query(q, dishID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CompositionItem
	for rows.Next() {
		var p domain.Product
		var photosData, flagsData []byte
		var comp sql.NullString
		var qty float64
		if err := rows.Scan(&p.ID, &p.Name, &photosData, &p.Calories, &p.Proteins, &p.Fats, &p.Carbs, &comp, &p.Category, &p.NeedCooking, &flagsData, &qty); err != nil {
			return nil, err
		}
		p.Photos = scanStringArray(photosData)
		p.Flags = scanStringArray(flagsData)
		if comp.Valid {
			cs := comp.String
			p.Composition = &cs
		}
		out = append(out, CompositionItem{Product: p, Quantity: qty})
	}
	return out, nil
}

func (r *DishRepo) Update(d *domain.Dish) error {
	photos, _ := json.Marshal(d.Photos)
	flags, _ := json.Marshal(d.Flags)
	comp, _ := json.Marshal(d.Composition)
	now := time.Now().UTC()
	res, err := r.db.Exec(`UPDATE dishes SET name=$1,photos=$2,calories=$3,proteins=$4,fats=$5,carbs=$6,composition=$7,portion_size=$8,category=$9,flags=$10,manual_kbju=$11,updated_at=$12 WHERE id=$13`, d.Name, photos, d.Calories, d.Proteins, d.Fats, d.Carbs, comp, d.PortionSize, d.Category, flags, d.ManualKBJU, now, d.ID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	// replace dish_items
	if _, err := r.db.Exec("DELETE FROM dish_items WHERE dish_id=$1", d.ID); err != nil {
		return err
	}
	for _, it := range d.Composition {
		if _, err := r.db.Exec(`INSERT INTO dish_items (dish_id, product_id, quantity) VALUES ($1,$2,$3)`, d.ID, it.ProductID, it.Quantity); err != nil {
			return err
		}
	}
	return nil
}

func (r *DishRepo) Delete(id int64) error {
	if _, err := r.db.Exec("DELETE FROM dish_items WHERE dish_id=$1", id); err != nil {
		return err
	}
	res, err := r.db.Exec("DELETE FROM dishes WHERE id=$1", id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// helper to fetch product KBJU for composition calculation
func (r *DishRepo) GetProducts(ids []int64) (map[int64]domain.Product, error) {
	out := map[int64]domain.Product{}
	if len(ids) == 0 {
		return out, nil
	}
	q := fmt.Sprintf("SELECT id,name,calories,proteins,fats,carbs FROM products WHERE id IN (%s)", placeholders(len(ids)))
	args := make([]interface{}, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	rows, err := r.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var p domain.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Calories, &p.Proteins, &p.Fats, &p.Carbs); err != nil {
			return nil, err
		}
		out[p.ID] = p
	}
	return out, nil
}

func placeholders(n int) string {
	s := make([]string, n)
	for i := 1; i <= n; i++ {
		s[i-1] = fmt.Sprintf("$%d", i)
	}
	return stringsJoin(s, ",")
}

func stringsJoin(a []string, sep string) string {
	out := ""
	for i, s := range a {
		if i > 0 {
			out += sep
		}
		out += s
	}
	return out
}
