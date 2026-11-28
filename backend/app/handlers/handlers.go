package handlers

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"optech/backend/app/notify"
	"strconv"
	"sync"
	"time"

	"optech/backend/app/models"
	"optech/backend/app/store"
)

type API struct {
	Store         *store.Store
	AdminUser     string
	AdminPassword string
	Notify        *notify.Mailer
	track         limiter
}

// limiter allows n requests per IP per window (protects order lookups).
type limiter struct {
	mu   sync.Mutex
	hits map[string][]time.Time
}

func (l *limiter) allow(ip string, n int, window time.Duration) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.hits == nil {
		l.hits = map[string][]time.Time{}
	}
	cutoff := time.Now().Add(-window)
	kept := l.hits[ip][:0]
	for _, t := range l.hits[ip] {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	if len(kept) >= n {
		l.hits[ip] = kept
		return false
	}
	l.hits[ip] = append(kept, time.Now())
	return true
}

// RequireAdmin protects a handler with HTTP Basic auth (username from ADMIN_USER).
func (a *API) RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		good := ok &&
			subtle.ConstantTimeCompare([]byte(user), []byte(a.AdminUser)) == 1 &&
			subtle.ConstantTimeCompare([]byte(pass), []byte(a.AdminPassword)) == 1
		if !good {
			w.Header().Set("WWW-Authenticate", `Basic realm="Optech admin"`)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (a *API) Routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/products", a.listProducts)
	mux.HandleFunc("POST /api/orders", a.createOrder)
	mux.HandleFunc("GET /api/track", a.trackOrder)
	mux.Handle("GET /api/admin/orders", a.RequireAdmin(http.HandlerFunc(a.listOrders)))
	mux.Handle("POST /api/admin/orders/{id}/status", a.RequireAdmin(http.HandlerFunc(a.setStatus)))
	return mux
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func (a *API) listProducts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	maxP, _ := strconv.Atoi(q.Get("maxPrice"))
	writeJSON(w, http.StatusOK, a.Store.List(store.Filter{Text: q.Get("q"), Shape: q.Get("shape"), MaxPrice: maxP}))
}

func (a *API) createOrder(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var o models.Order
	if err := json.NewDecoder(r.Body).Decode(&o); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	placed, err := a.Store.PlaceOrder(o)
	switch {
	case err == nil:
		if a.Notify != nil {
			go a.Notify.NewOrder(placed)
		}
		writeJSON(w, http.StatusCreated, placed)
	case errors.Is(err, store.ErrOutOfStock):
		writeErr(w, http.StatusConflict, err.Error())
	default:
		writeErr(w, http.StatusUnprocessableEntity, err.Error())
	}
}

func (a *API) listOrders(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.Store.Orders())
}

func (a *API) setStatus(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	var body struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	o, err := a.Store.SetStatus(id, body.Status)
	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, o)
	case errors.Is(err, store.ErrNotFound):
		writeErr(w, http.StatusNotFound, err.Error())
	default:
		writeErr(w, http.StatusUnprocessableEntity, err.Error())
	}
}

func (a *API) trackOrder(w http.ResponseWriter, r *http.Request) {
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		ip = r.RemoteAddr
	}
	if !a.track.allow(ip, 20, time.Minute) {
		writeErr(w, http.StatusTooManyRequests, "Too many attempts. Please wait a minute and try again.")
		return
	}
	id, _ := strconv.Atoi(r.URL.Query().Get("id"))
	o, ok := a.Store.Track(id, r.URL.Query().Get("phone"))
	if !ok {
		writeErr(w, http.StatusNotFound, "We couldn't find an order with that number and phone.")
		return
	}
	writeJSON(w, http.StatusOK, o)
}
