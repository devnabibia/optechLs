package models

import "time"

type Product struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Brand  string `json:"brand"`
	Shape  string `json:"shape"`
	Color  string `json:"color"`
	Price  int    `json:"price"`
	Stock  int    `json:"stock"`
	Detail string `json:"description"`
	Image  string `json:"image"`
}

type OrderItem struct {
	ProductID int    `json:"productId"`
	Qty       int    `json:"qty"`
	Name      string `json:"name,omitempty"`
}

type Order struct {
	ID        int         `json:"id"`
	Name      string      `json:"name"`
	Phone     string      `json:"phone"`
	Address   string      `json:"address"`
	Items     []OrderItem `json:"items"`
	Total     int         `json:"total"`
	Status    string      `json:"status"`
	PaymentMethod string `json:"paymentMethod,omitempty"`
	PaymentStatus string `json:"paymentStatus,omitempty"`
	CheckoutRequestID string `json:"-"`
	MpesaReceipt string `json:"mpesaReceipt,omitempty"`
	CreatedAt time.Time   `json:"createdAt"`
}
