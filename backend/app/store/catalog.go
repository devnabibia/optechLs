package store

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"optech/backend/app/models"
)

var (
	ErrInvalidProduct = errors.New("product name, brand, shape, colour, valid price and stock are required")
	ErrCatalogDatabaseRequired = errors.New("product management requires the configured PostgreSQL database")
	ErrProductInUse = errors.New("this product is referenced by an order and cannot be deleted")
)

func (s *Store) AdminProducts() ([]models.Product, error) {
	if s.db == nil { return nil, ErrCatalogDatabaseRequired }
	rows, err := s.db.Query("SELECT id,name,brand,shape,color,price,stock,detail,image FROM products ORDER BY id")
	if err != nil { return nil, err }
	defer rows.Close()
	out := []models.Product{}
	for rows.Next() {
		var p models.Product
		if err := rows.Scan(&p.ID,&p.Name,&p.Brand,&p.Shape,&p.Color,&p.Price,&p.Stock,&p.Detail,&p.Image); err != nil { return nil, err }
		out = append(out,p)
	}
	return out, rows.Err()
}

func (s *Store) SaveProduct(p models.Product) (models.Product, error) {
	p.Name=strings.TrimSpace(p.Name); p.Brand=strings.TrimSpace(p.Brand)
	p.Shape=strings.ToLower(strings.TrimSpace(p.Shape)); p.Color=strings.ToLower(strings.TrimSpace(p.Color))
	p.Detail=strings.TrimSpace(p.Detail); p.Image=strings.TrimSpace(p.Image)
	if p.Name=="" || p.Brand=="" || p.Shape=="" || p.Color=="" || p.Price<=0 || p.Stock<0 { return p,ErrInvalidProduct }
	if p.Image=="" { p.Image="/products/rect-black.jpg" }
	if s.db==nil { return p,ErrCatalogDatabaseRequired }
	if p.ID>0 {
		result,err:=s.db.Exec("UPDATE products SET name=$1,brand=$2,shape=$3,color=$4,price=$5,stock=$6,detail=$7,image=$8 WHERE id=$9",
			p.Name,p.Brand,p.Shape,p.Color,p.Price,p.Stock,p.Detail,p.Image,p.ID)
		if err!=nil{return p,err}
		n,err:=result.RowsAffected();if err!=nil{return p,err};if n==0{return p,sql.ErrNoRows}
		return p,nil
	}
	tx,err:=s.db.Begin();if err!=nil{return p,err};defer tx.Rollback()
	var lock int
	if err=tx.QueryRow("SELECT pg_advisory_xact_lock(987654321)").Scan(&lock);err!=nil{return p,err}
	if err=tx.QueryRow("SELECT COALESCE(MAX(id),0)+1 FROM products").Scan(&p.ID);err!=nil{return p,err}
	_,err=tx.Exec("INSERT INTO products(id,name,brand,shape,color,price,stock,detail,image) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)",
		p.ID,p.Name,p.Brand,p.Shape,p.Color,p.Price,p.Stock,p.Detail,p.Image)
	if err!=nil{return p,err}
	if err=tx.Commit();err!=nil{return p,err}
	return p,nil
}

func (s *Store) DeleteProduct(id int) error {
	if id<=0{return ErrUnknownProduct}
	if s.db==nil{return ErrCatalogDatabaseRequired}
	result,err:=s.db.Exec("DELETE FROM products WHERE id=$1",id)
	if err!=nil {
		// Historical order items intentionally retain their product foreign key.
		if strings.Contains(strings.ToLower(err.Error()),"foreign key") { return ErrProductInUse }
		return fmt.Errorf("delete product: %w",err)
	}
	n,err:=result.RowsAffected();if err!=nil{return err};if n==0{return ErrUnknownProduct}
	return nil
}
