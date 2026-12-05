package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"sort"
	"strings"
	"time"

	"optech/backend/app/models"
)

// NewPostgres initializes the PostgreSQL schema and seeds the catalogue.
// Existing product stock is never overwritten on restart.
func NewPostgres(db *sql.DB) (*Store, error) {
	if db == nil {
		return nil, errors.New("postgres database connection is required")
	}
	s := &Store{db: db, products: initialProducts()}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	schema := []string{
		`CREATE TABLE IF NOT EXISTS products (
			id INTEGER PRIMARY KEY,
			name TEXT NOT NULL,
			brand TEXT NOT NULL,
			shape TEXT NOT NULL,
			color TEXT NOT NULL,
			price INTEGER NOT NULL CHECK (price >= 0),
			stock INTEGER NOT NULL CHECK (stock >= 0),
			detail TEXT NOT NULL DEFAULT '',
			image TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE TABLE IF NOT EXISTS orders (
			id BIGSERIAL PRIMARY KEY,
			name TEXT NOT NULL,
			phone TEXT NOT NULL,
			address TEXT NOT NULL,
			total INTEGER NOT NULL CHECK (total >= 0),
			status TEXT NOT NULL DEFAULT 'new',
			payment_method TEXT NOT NULL DEFAULT '',
			payment_status TEXT NOT NULL DEFAULT '',
			checkout_request_id TEXT NOT NULL DEFAULT '',
			mpesa_receipt TEXT NOT NULL DEFAULT '',
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS order_items (
			id BIGSERIAL PRIMARY KEY,
			order_id BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
			product_id INTEGER NOT NULL REFERENCES products(id),
			name TEXT NOT NULL,
			qty INTEGER NOT NULL CHECK (qty > 0)
		)`,
		`ALTER TABLE orders ADD COLUMN IF NOT EXISTS payment_method TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE orders ADD COLUMN IF NOT EXISTS payment_status TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE orders ADD COLUMN IF NOT EXISTS checkout_request_id TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE orders ADD COLUMN IF NOT EXISTS mpesa_receipt TEXT NOT NULL DEFAULT ''`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_orders_checkout_request_id ON orders(checkout_request_id) WHERE checkout_request_id <> ''`,
		`CREATE INDEX IF NOT EXISTS idx_orders_created_at ON orders(created_at DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_order_items_order_id ON order_items(order_id)`,
	}
	for _, statement := range schema {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			return nil, fmt.Errorf("initialize Optech database: %w", err)
		}
	}
	for _, p := range s.products {
		_, err := db.ExecContext(ctx, `INSERT INTO products
			(id,name,brand,shape,color,price,stock,detail,image)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) ON CONFLICT (id) DO NOTHING`,
			p.ID, p.Name, p.Brand, p.Shape, p.Color, p.Price, p.Stock, p.Detail, p.Image)
		if err != nil {
			return nil, fmt.Errorf("seed product %d: %w", p.ID, err)
		}
	}
	return s, nil
}

func initialProducts() []models.Product {
	return []models.Product{
		{ID: 1, Name: "Oval Metal Sunglasses, Black", Brand: "Optech", Shape: "oval", Color: "black", Price: 2500, Stock: 20, Detail: "Slim black metal frame with dark lenses and gold-tone temple detail.", Image: "/products/oval-black.jpg"},
		{ID: 2, Name: "Oval Metal Sunglasses, Gunmetal", Brand: "Optech", Shape: "oval", Color: "silver", Price: 2500, Stock: 15, Detail: "Gunmetal frame with smooth gradient lenses and silver-tone detail.", Image: "/products/oval-gunmetal.jpg"},
		{ID: 3, Name: "Chunky Round Frames, Clear Grey", Brand: "Optech", Shape: "round", Color: "clear", Price: 3000, Stock: 12, Detail: "Thick translucent acetate round frame with clear lenses. Comes with case.", Image: "/products/round-clear.jpg"},
		{ID: 4, Name: "Chunky Round Frames, Olive", Brand: "Optech", Shape: "round", Color: "tortoise", Price: 3000, Stock: 12, Detail: "Thick olive-amber acetate round frame with clear lenses. Comes with case.", Image: "/products/round-olive.jpg"},
		{ID: 5, Name: "Slim Rectangle Sunglasses, Black", Brand: "Optech", Shape: "rectangle", Color: "black", Price: 2200, Stock: 18, Detail: "Narrow black rectangle frame with dark lenses. Comes with case.", Image: "/products/rect-black.jpg"},
		{ID: 6, Name: "Slim Rectangle Sunglasses, Brown", Brand: "Optech", Shape: "rectangle", Color: "gold", Price: 2200, Stock: 5, Detail: "Brown rectangle frame with gold-tone accents and gradient lenses. Comes with case.", Image: "/products/rect-brown.jpg"},
	}
}

func (s *Store) pgList(f Filter) []models.Product {
	q := `SELECT id,name,brand,shape,color,price,stock,detail,image FROM products WHERE 1=1`
	args := []any{}
	if f.Text != "" {
		args = append(args, "%"+strings.ToLower(f.Text)+"%")
		q += fmt.Sprintf(" AND LOWER(name || ' ' || brand || ' ' || color) LIKE $%d", len(args))
	}
	if f.Shape != "" {
		args = append(args, strings.ToLower(f.Shape))
		q += fmt.Sprintf(" AND LOWER(shape) = $%d", len(args))
	}
	if f.MaxPrice > 0 {
		args = append(args, f.MaxPrice)
		q += fmt.Sprintf(" AND price <= $%d", len(args))
	}
	q += " ORDER BY id"
	rows, err := s.db.Query(q, args...)
	if err != nil {
		log.Println("list products:", err)
		return []models.Product{}
	}
	defer rows.Close()
	out := []models.Product{}
	for rows.Next() {
		var p models.Product
		if err := rows.Scan(&p.ID,&p.Name,&p.Brand,&p.Shape,&p.Color,&p.Price,&p.Stock,&p.Detail,&p.Image); err != nil {
			log.Println("scan product:", err)
			return []models.Product{}
		}
		out = append(out,p)
	}
	if err := rows.Err(); err != nil { log.Println("read products:",err); return []models.Product{} }
	return out
}

func (s *Store) pgPlaceOrder(o models.Order) (models.Order, error) {
	if strings.TrimSpace(o.Name)=="" || strings.TrimSpace(o.Phone)=="" || strings.TrimSpace(o.Address)=="" || len(o.Items)==0 {
		return o, ErrInvalidOrder
	}
	want := map[int]int{}
	for _, it := range o.Items { want[it.ProductID] += it.Qty }
	ids := make([]int,0,len(want))
	for id, qty := range want { if qty < 1 { return o, ErrOutOfStock }; ids=append(ids,id) }
	sort.Ints(ids)

	tx, err := s.db.Begin()
	if err != nil { return o, err }
	defer tx.Rollback()
	total := 0
	names := map[int]string{}
	for _, id := range ids {
		var name string
		var price, stock int
		err := tx.QueryRow(`SELECT name,price,stock FROM products WHERE id=$1 FOR UPDATE`,id).Scan(&name,&price,&stock)
		if errors.Is(err,sql.ErrNoRows) { return o,ErrUnknownProduct }
		if err != nil { return o,err }
		qty := want[id]
		if qty > stock { return o,fmt.Errorf("%w for %s",ErrOutOfStock,name) }
		if _,err=tx.Exec("UPDATE products SET stock=stock-$1 WHERE id=$2",qty,id); err!=nil { return o,err }
		total += price*qty
		names[id]=name
	}
	o.Total,o.Status,o.CreatedAt = total,"new",time.Now().UTC()
	err=tx.QueryRow(`INSERT INTO orders(name,phone,address,total,status,payment_method,payment_status,created_at)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id`,o.Name,o.Phone,o.Address,o.Total,o.Status,o.PaymentMethod,o.PaymentStatus,o.CreatedAt).Scan(&o.ID)
	if err!=nil { return o,err }
	o.Items=[]models.OrderItem{}
	for _,id:=range ids {
		item:=models.OrderItem{ProductID:id,Qty:want[id],Name:names[id]}
		if _,err=tx.Exec("INSERT INTO order_items(order_id,product_id,name,qty) VALUES($1,$2,$3,$4)",o.ID,item.ProductID,item.Name,item.Qty); err!=nil { return o,err }
		o.Items=append(o.Items,item)
	}
	if err=tx.Commit(); err!=nil { return o,err }
	return o,nil
}

func (s *Store) pgSetStatus(id int,status string) (models.Order,error) {
	switch status { case "new","confirmed","delivered","cancelled": default: return models.Order{},ErrBadStatus }
	tx,err:=s.db.Begin()
	if err!=nil { return models.Order{},err }
	defer tx.Rollback()
	var current, paymentStatus string
	err=tx.QueryRow("SELECT status,payment_status FROM orders WHERE id=$1 FOR UPDATE",id).Scan(&current,&paymentStatus)
	if errors.Is(err,sql.ErrNoRows) { return models.Order{},ErrNotFound }
	if err!=nil { return models.Order{},err }
	if current=="cancelled" {
		if status=="cancelled" { return s.pgOrderByIDTx(tx,id) }
		return models.Order{},ErrFinal
	}
	if status=="cancelled" && paymentStatus=="paid" {
		return models.Order{},ErrPaidOrderCancellation
	}
	if status=="cancelled" {
		rows,e:=tx.Query("SELECT product_id,qty FROM order_items WHERE order_id=$1",id)
		if e!=nil { return models.Order{},e }
		type stockRestore struct{id,qty int}
		var restore []stockRestore
		for rows.Next(){var x stockRestore; if e=rows.Scan(&x.id,&x.qty);e!=nil{rows.Close();return models.Order{},e};restore=append(restore,x)}
		e=rows.Err(); rows.Close(); if e!=nil{return models.Order{},e}
		for _,x:=range restore { if _,e=tx.Exec("UPDATE products SET stock=stock+$1 WHERE id=$2",x.qty,x.id);e!=nil{return models.Order{},e} }
	}
	if _,err=tx.Exec("UPDATE orders SET status=$1 WHERE id=$2",status,id);err!=nil{return models.Order{},err}
	if err=tx.Commit();err!=nil{return models.Order{},err}
	return s.pgOrderByID(id)
}

func (s *Store) pgOrderByIDTx(tx *sql.Tx,id int)(models.Order,error){
	var o models.Order
	err:=tx.QueryRow("SELECT id,name,phone,address,total,status,created_at,payment_method,payment_status,checkout_request_id,mpesa_receipt FROM orders WHERE id=$1",id).Scan(&o.ID,&o.Name,&o.Phone,&o.Address,&o.Total,&o.Status,&o.CreatedAt,&o.PaymentMethod,&o.PaymentStatus,&o.CheckoutRequestID,&o.MpesaReceipt)
	if err!=nil{return o,err}
	o.Items=pgItems(tx,id)
	return o,nil
}

func pgItems(q interface{ Query(string,...any)(*sql.Rows,error) },id int) []models.OrderItem {
	rows,err:=q.Query("SELECT product_id,qty,name FROM order_items WHERE order_id=$1 ORDER BY id",id)
	if err!=nil { log.Println("load order items:",err); return []models.OrderItem{} }
	defer rows.Close()
	out:=[]models.OrderItem{}
	for rows.Next(){var it models.OrderItem;if err:=rows.Scan(&it.ProductID,&it.Qty,&it.Name);err!=nil{log.Println("scan order item:",err);return []models.OrderItem{}};out=append(out,it)}
	return out
}

func (s *Store) pgOrderByID(id int)(models.Order,error){
	var o models.Order
	err:=s.db.QueryRow("SELECT id,name,phone,address,total,status,created_at,payment_method,payment_status,checkout_request_id,mpesa_receipt FROM orders WHERE id=$1",id).Scan(&o.ID,&o.Name,&o.Phone,&o.Address,&o.Total,&o.Status,&o.CreatedAt,&o.PaymentMethod,&o.PaymentStatus,&o.CheckoutRequestID,&o.MpesaReceipt)
	if err!=nil{return o,err}
	o.Items=pgItems(s.db,id)
	return o,nil
}

func (s *Store) pgOrders() []models.Order {
	rows,err:=s.db.Query("SELECT id,name,phone,address,total,status,created_at,payment_method,payment_status,checkout_request_id,mpesa_receipt FROM orders ORDER BY created_at DESC,id DESC")
	if err!=nil{log.Println("list orders:",err);return []models.Order{}}
	defer rows.Close()
	out:=[]models.Order{}
	for rows.Next(){
		var o models.Order
		if err:=rows.Scan(&o.ID,&o.Name,&o.Phone,&o.Address,&o.Total,&o.Status,&o.CreatedAt,&o.PaymentMethod,&o.PaymentStatus,&o.CheckoutRequestID,&o.MpesaReceipt);err!=nil{log.Println("scan order:",err);return []models.Order{}}
		o.Items=pgItems(s.db,o.ID)
		out=append(out,o)
	}
	if err:=rows.Err();err!=nil{log.Println("read orders:",err);return []models.Order{}}
	return out
}

func (s *Store) pgTrack(id int,phone string)(models.Order,bool){
	o,err:=s.pgOrderByID(id)
	if err!=nil || len(last9(phone))<9 || last9(o.Phone)!=last9(phone){return models.Order{},false}
	return models.Order{ID:o.ID,Items:o.Items,Total:o.Total,Status:o.Status,PaymentMethod:o.PaymentMethod,PaymentStatus:o.PaymentStatus,MpesaReceipt:o.MpesaReceipt,CreatedAt:o.CreatedAt},true
}

func (s *Store) pgSetPaymentRequest(id int, checkoutID string) error {
	_, err := s.db.Exec("UPDATE orders SET payment_method='mpesa', payment_status='pending', checkout_request_id=$1 WHERE id=$2", checkoutID, id)
	return err
}

func (s *Store) pgCompletePayment(checkoutID string, success bool, receipt string) (models.Order, bool, error) {
	tx, err := s.db.Begin()
	if err != nil { return models.Order{}, false, err }
	defer tx.Rollback()
	var o models.Order
	err = tx.QueryRow(`SELECT id,name,phone,address,total,status,created_at,payment_method,payment_status,checkout_request_id,mpesa_receipt
		FROM orders WHERE checkout_request_id=$1 FOR UPDATE`, checkoutID).
		Scan(&o.ID,&o.Name,&o.Phone,&o.Address,&o.Total,&o.Status,&o.CreatedAt,&o.PaymentMethod,&o.PaymentStatus,&o.CheckoutRequestID,&o.MpesaReceipt)
	if errors.Is(err,sql.ErrNoRows) { return models.Order{},false,ErrNotFound }
	if err != nil { return models.Order{},false,err }
	if o.PaymentStatus == "paid" { return o,false,nil }
	if o.Status == "cancelled" { return o,false,ErrFinal }
	if success {
		_,err=tx.Exec("UPDATE orders SET payment_status='paid',mpesa_receipt=$1 WHERE id=$2",receipt,o.ID)
		o.PaymentStatus="paid";o.MpesaReceipt=receipt
	} else {
		_,err=tx.Exec("UPDATE orders SET payment_status='failed' WHERE id=$1",o.ID)
		o.PaymentStatus="failed"
	}
	if err != nil { return models.Order{},false,err }
	if err=tx.Commit();err!=nil{return models.Order{},false,err}
	o.Items=pgItems(s.db,o.ID)
	return o,true,nil
}

