package store

import (
	"encoding/json"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	"optech/backend/app/models"
)

var (
	ErrInvalidOrder   = errors.New("name, phone, address and at least one item are required")
	ErrUnknownProduct = errors.New("unknown product")
	ErrOutOfStock     = errors.New("not enough stock")
	ErrNotFound       = errors.New("order not found")
	ErrBadStatus      = errors.New("status must be new, confirmed, delivered or cancelled")
	ErrFinal          = errors.New("a cancelled order cannot be changed")
	ErrPaidOrderCancellation = errors.New("a paid M-Pesa order cannot be cancelled before a refund is handled")
)

type Filter struct {
	Text, Shape string
	MaxPrice    int
}

type Store struct {
	mu       sync.Mutex
	products []models.Product
	orders   []models.Order
	file     string
	db       *sql.DB
}

func New() *Store {
	s := &Store{file: dataFile(), products: []models.Product{
		{ID: 1, Name: "Oval Metal Sunglasses, Black", Brand: "Optech", Shape: "oval", Color: "black", Price: 2500, Stock: 20, Detail: "Slim black metal frame with dark lenses and gold-tone temple detail.", Image: "/products/oval-black.jpg"},
		{ID: 2, Name: "Oval Metal Sunglasses, Gunmetal", Brand: "Optech", Shape: "oval", Color: "silver", Price: 2500, Stock: 15, Detail: "Gunmetal frame with smooth gradient lenses and silver-tone detail.", Image: "/products/oval-gunmetal.jpg"},
		{ID: 3, Name: "Chunky Round Frames, Clear Grey", Brand: "Optech", Shape: "round", Color: "clear", Price: 3000, Stock: 12, Detail: "Thick translucent acetate round frame with clear lenses. Comes with case.", Image: "/products/round-clear.jpg"},
		{ID: 4, Name: "Chunky Round Frames, Olive", Brand: "Optech", Shape: "round", Color: "tortoise", Price: 3000, Stock: 12, Detail: "Thick olive-amber acetate round frame with clear lenses. Comes with case.", Image: "/products/round-olive.jpg"},
		{ID: 5, Name: "Slim Rectangle Sunglasses, Black", Brand: "Optech", Shape: "rectangle", Color: "black", Price: 2200, Stock: 18, Detail: "Narrow black rectangle frame with dark lenses. Comes with case.", Image: "/products/rect-black.jpg"},
		{ID: 6, Name: "Slim Rectangle Sunglasses, Brown", Brand: "Optech", Shape: "rectangle", Color: "gold", Price: 2200, Stock: 5, Detail: "Brown rectangle frame with gold-tone accents and gradient lenses. Comes with case.", Image: "/products/rect-brown.jpg"},
	}}
	s.load()
	return s
}

func dataFile() string {
	if f := os.Getenv("DATA_FILE"); f != "" {
		return f
	}
	return "orders.json"
}

// load restores saved orders and re-applies their stock deductions.
func (s *Store) load() {
	data, err := os.ReadFile(s.file)
	if err != nil {
		return
	}
	if err := json.Unmarshal(data, &s.orders); err != nil {
		log.Println("could not read", s.file, ":", err)
		return
	}
	for idx := range s.orders {
		o := &s.orders[idx]
		if o.Status == "" {
			o.Status = "new"
		}
		if o.Status == "cancelled" {
			continue
		}
		for _, it := range o.Items {
			for i := range s.products {
				if s.products[i].ID == it.ProductID {
					s.products[i].Stock -= it.Qty
				}
			}
		}
	}
}

func (s *Store) save() {
	data, err := json.MarshalIndent(s.orders, "", "  ")
	if err == nil {
		tmp := s.file + ".tmp"
		if err = os.WriteFile(tmp, data, 0o600); err == nil {
			err = os.Rename(tmp, s.file)
		}
	}
	if err != nil {
		log.Println("could not save orders:", err)
	}
}

// SetPaymentRequest records the Daraja checkout ID so callbacks survive restarts.
func (s *Store) SetPaymentRequest(id int, checkoutID string) error {
	if s.db != nil { return s.pgSetPaymentRequest(id, checkoutID) }
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.orders {
		if s.orders[i].ID == id {
			s.orders[i].PaymentMethod = "mpesa"
			s.orders[i].PaymentStatus = "pending"
			s.orders[i].CheckoutRequestID = checkoutID
			s.save()
			return nil
		}
	}
	return ErrNotFound
}

// CompletePayment applies a verified Daraja callback exactly once.
func (s *Store) CompletePayment(checkoutID string, success bool, receipt string) (models.Order, bool, error) {
	if s.db != nil { return s.pgCompletePayment(checkoutID, success, receipt) }
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.orders {
		o := &s.orders[i]
		if o.CheckoutRequestID == checkoutID {
			if o.PaymentStatus == "paid" { return *o, false, nil }
			if o.Status == "cancelled" { return *o, false, ErrFinal }
			if success { o.PaymentStatus = "paid"; o.MpesaReceipt = receipt } else { o.PaymentStatus = "failed" }
			s.save()
			return *o, true, nil
		}
	}
	return models.Order{}, false, ErrNotFound
}

// Orders returns all orders, newest first.
func (s *Store) Orders() []models.Order {
	if s.db != nil { return s.pgOrders() }
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]models.Order, len(s.orders))
	for i, o := range s.orders {
		out[len(s.orders)-1-i] = o
	}
	return out
}

func (s *Store) List(f Filter) []models.Product {
	if s.db != nil { return s.pgList(f) }
	s.mu.Lock()
	defer s.mu.Unlock()
	text, shape := strings.ToLower(f.Text), strings.ToLower(f.Shape)
	out := []models.Product{}
	for _, p := range s.products {
		hay := strings.ToLower(p.Name + " " + p.Brand + " " + p.Color)
		if (text == "" || strings.Contains(hay, text)) &&
			(shape == "" || p.Shape == shape) &&
			(f.MaxPrice == 0 || p.Price <= f.MaxPrice) {
			out = append(out, p)
		}
	}
	return out
}

// PlaceOrder validates everything first, then applies, so a failed order changes nothing.
// Prices always come from the store, never from the client.
func (s *Store) PlaceOrder(o models.Order) (models.Order, error) {
	if s.db != nil { return s.pgPlaceOrder(o) }
	if o.Name == "" || o.Phone == "" || o.Address == "" || len(o.Items) == 0 {
		return o, ErrInvalidOrder
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	want := map[int]int{}
	for _, it := range o.Items {
		want[it.ProductID] += it.Qty
	}
	total := 0
	for id, qty := range want {
		idx := -1
		for i, p := range s.products {
			if p.ID == id {
				idx = i
			}
		}
		if idx < 0 {
			return o, ErrUnknownProduct
		}
		p := s.products[idx]
		if qty < 1 || qty > p.Stock {
			return o, fmt.Errorf("%w for %s", ErrOutOfStock, p.Name)
		}
		total += p.Price * qty
	}
	for id, qty := range want {
		for i := range s.products {
			if s.products[i].ID == id {
				s.products[i].Stock -= qty
			}
		}
	}
	for i, it := range o.Items {
		for _, p := range s.products {
			if p.ID == it.ProductID {
				o.Items[i].Name = p.Name
			}
		}
	}
	o.ID, o.Total, o.CreatedAt, o.Status = len(s.orders)+1, total, time.Now(), "new"
	s.orders = append(s.orders, o)
	s.save()
	return o, nil
}

// SetStatus moves an order between new, confirmed, delivered and cancelled.
// Cancelling puts the frames back in stock; a cancelled order is final.
func (s *Store) SetStatus(id int, status string) (models.Order, error) {
	if s.db != nil { return s.pgSetStatus(id, status) }
	switch status {
	case "new", "confirmed", "delivered", "cancelled":
	default:
		return models.Order{}, ErrBadStatus
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.orders {
		o := &s.orders[i]
		if o.ID != id {
			continue
		}
		if o.Status == "cancelled" {
			if status == "cancelled" {
				return *o, nil
			}
			return *o, ErrFinal
		}
		if status == "cancelled" && o.PaymentStatus == "paid" {
			return *o, ErrPaidOrderCancellation
		}
		if status == "cancelled" {
			for _, it := range o.Items {
				for j := range s.products {
					if s.products[j].ID == it.ProductID {
						s.products[j].Stock += it.Qty
					}
				}
			}
		}
		o.Status = status
		s.save()
		return *o, nil
	}
	return models.Order{}, ErrNotFound
}

func last9(s string) string {
	d := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		if s[i] >= '0' && s[i] <= '9' {
			d = append(d, s[i])
		}
	}
	if len(d) > 9 {
		d = d[len(d)-9:]
	}
	return string(d)
}

// Track finds an order by number and phone (any format: 0711..., +254711...).
// It returns only what a customer should see, never the address or phone.
func (s *Store) Track(id int, phone string) (models.Order, bool) {
	if s.db != nil { return s.pgTrack(id, phone) }
	p := last9(phone)
	if len(p) < 9 {
		return models.Order{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, o := range s.orders {
		if o.ID == id && last9(o.Phone) == p {
			return models.Order{ID: o.ID, Items: o.Items, Total: o.Total, Status: o.Status, PaymentMethod: o.PaymentMethod, PaymentStatus: o.PaymentStatus, MpesaReceipt: o.MpesaReceipt, CreatedAt: o.CreatedAt}, true
		}
	}
	return models.Order{}, false
}
