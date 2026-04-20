package repo

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/example/cookbook-backend/internal/domain"
)

func (r *ProductRepo) Create(p *domain.Product) error {
	photos, _ := json.Marshal(p.Photos)
	flags, _ := json.Marshal(p.Flags)
	now := time.Now().UTC()
	err := r.db.QueryRow(`
        INSERT INTO products (name, photos, calories, proteins, fats, carbs, composition, category, need_cooking, flags, created_at)
        VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) RETURNING id, created_at
    `, p.Name, photos, p.Calories, p.Proteins, p.Fats, p.Carbs, p.Composition, p.Category, p.NeedCooking, flags, now).Scan(&p.ID, &p.CreatedAt)
	return err
}

func (r *ProductRepo) Get(id int64) (*domain.Product, error) {
	row := r.db.QueryRow(`SELECT id,name,photos,calories,proteins,fats,carbs,composition,category,need_cooking,flags,created_at,updated_at FROM products WHERE id=$1`, id)
	var p domain.Product
	var photosData, flagsData []byte
	var updated sql.NullTime
	if err := row.Scan(&p.ID, &p.Name, &photosData, &p.Calories, &p.Proteins, &p.Fats, &p.Carbs, &p.Composition, &p.Category, &p.NeedCooking, &flagsData, &p.CreatedAt, &updated); err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	p.Photos = scanStringArray(photosData)
	p.Flags = scanStringArray(flagsData)
	if updated.Valid {
		t := updated.Time
		p.UpdatedAt = &t
	}
	return &p, nil
}

type ProductListOpts struct {
	Category    *string
	NeedCooking *string
	Flags       []string
	Search      *string
	Sort        string
}

func (r *ProductRepo) List(opts ProductListOpts) ([]domain.Product, error) {
	where := []string{"1=1"}
	args := []interface{}{}
	i := 1
	if opts.Category != nil {
		where = append(where, fmt.Sprintf("category=$%d", i))
		args = append(args, *opts.Category)
		i++
	}
	if opts.NeedCooking != nil {
		where = append(where, fmt.Sprintf("need_cooking=$%d", i))
		args = append(args, *opts.NeedCooking)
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

	order := "name"
	switch opts.Sort {
	case "calories":
		order = "calories"
	case "proteins":
		order = "proteins"
	case "fats":
		order = "fats"
	case "carbs":
		order = "carbs"
	}

	q := fmt.Sprintf("SELECT id,name,photos,calories,proteins,fats,carbs,composition,category,need_cooking,flags,created_at,updated_at FROM products WHERE %s ORDER BY %s", strings.Join(where, " AND "), order)
	rows, err := r.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Product
	for rows.Next() {
		var p domain.Product
		var photosData, flagsData []byte
		var updated sql.NullTime
		if err := rows.Scan(&p.ID, &p.Name, &photosData, &p.Calories, &p.Proteins, &p.Fats, &p.Carbs, &p.Composition, &p.Category, &p.NeedCooking, &flagsData, &p.CreatedAt, &updated); err != nil {
			return nil, err
		}
		p.Photos = scanStringArray(photosData)
		p.Flags = scanStringArray(flagsData)
		if updated.Valid {
			t := updated.Time
			p.UpdatedAt = &t
		}
		out = append(out, p)
	}
	return out, nil
}

func (r *ProductRepo) Update(p *domain.Product) error {
	photos, _ := json.Marshal(p.Photos)
	flags, _ := json.Marshal(p.Flags)
	now := time.Now().UTC()
	res, err := r.db.Exec(`UPDATE products SET name=$1,photos=$2,calories=$3,proteins=$4,fats=$5,carbs=$6,composition=$7,category=$8,need_cooking=$9,flags=$10,updated_at=$11 WHERE id=$12`, p.Name, photos, p.Calories, p.Proteins, p.Fats, p.Carbs, p.Composition, p.Category, p.NeedCooking, flags, now, p.ID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *ProductRepo) Delete(id int64) error {
	// check usage in dish_items and gather dish names
	rows, err := r.db.Query(`SELECT d.id, d.name FROM dishes d JOIN dish_items di ON d.id=di.dish_id WHERE di.product_id=$1`, id)
	if err != nil {
		return err
	}
	defer rows.Close()
	var used []struct {
		ID   int64
		Name string
	}
	for rows.Next() {
		var did int64
		var name string
		if err := rows.Scan(&did, &name); err != nil {
			return err
		}
		used = append(used, struct {
			ID   int64
			Name string
		}{ID: did, Name: name})
	}
	if len(used) > 0 {
		return &ProductInUseError{Dishes: used}
	}
	res, err := r.db.Exec("DELETE FROM products WHERE id=$1", id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}
