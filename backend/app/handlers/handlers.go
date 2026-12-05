package handlers

import (
	"crypto/subtle"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"optech/backend/app/models"
	"optech/backend/app/notify"
	"optech/backend/app/payment"
	"optech/backend/app/store"
)

type API struct {
	Store *store.Store
	AdminUser string
	AdminPassword string
	Notify *notify.Mailer
	SMS *notify.SMS
	Payment *payment.Client
	track limiter
}

type limiter struct { mu sync.Mutex; hits map[string][]time.Time }

func (l *limiter) allow(ip string,n int,window time.Duration) bool {
	l.mu.Lock();defer l.mu.Unlock()
	if l.hits==nil { l.hits=map[string][]time.Time{} }
	cutoff:=time.Now().Add(-window);kept:=l.hits[ip][:0]
	for _,t:=range l.hits[ip] { if t.After(cutoff){kept=append(kept,t)} }
	if len(kept)>=n { l.hits[ip]=kept;return false }
	l.hits[ip]=append(kept,time.Now());return true
}

func (a *API) RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		user,pass,ok:=r.BasicAuth()
		good:=ok&&subtle.ConstantTimeCompare([]byte(user),[]byte(a.AdminUser))==1&&subtle.ConstantTimeCompare([]byte(pass),[]byte(a.AdminPassword))==1
		if !good { w.Header().Set("WWW-Authenticate",`Basic realm="Optech admin"`);http.Error(w,"Unauthorized",http.StatusUnauthorized);return }
		next.ServeHTTP(w,r)
	})
}

func (a *API) Routes() *http.ServeMux {
	mux:=http.NewServeMux()
	mux.HandleFunc("GET /api/products",a.listProducts)
	mux.HandleFunc("POST /api/orders",a.createOrder)
	mux.HandleFunc("GET /api/track",a.trackOrder)
	mux.HandleFunc("POST /api/payments/mpesa/callback",a.mpesaCallback)
	mux.Handle("GET /api/admin/orders",a.RequireAdmin(http.HandlerFunc(a.listOrders)))
	mux.Handle("POST /api/admin/orders/{id}/status",a.RequireAdmin(http.HandlerFunc(a.setStatus)))
	mux.Handle("GET /api/admin/products",a.RequireAdmin(http.HandlerFunc(a.adminProducts)))
	mux.Handle("POST /api/admin/products",a.RequireAdmin(http.HandlerFunc(a.saveProduct)))
	mux.Handle("PUT /api/admin/products/{id}",a.RequireAdmin(http.HandlerFunc(a.saveProduct)))
	mux.Handle("DELETE /api/admin/products/{id}",a.RequireAdmin(http.HandlerFunc(a.deleteProduct)))
	return mux
}

func writeJSON(w http.ResponseWriter,code int,v any){w.Header().Set("Content-Type","application/json");w.WriteHeader(code);_ = json.NewEncoder(w).Encode(v)}
func writeErr(w http.ResponseWriter,code int,msg string){writeJSON(w,code,map[string]string{"error":msg})}

func (a *API) listProducts(w http.ResponseWriter,r *http.Request){
	q:=r.URL.Query();maxP,_:=strconv.Atoi(q.Get("maxPrice"))
	writeJSON(w,http.StatusOK,a.Store.List(store.Filter{Text:q.Get("q"),Shape:q.Get("shape"),MaxPrice:maxP}))
}

func (a *API) createOrder(w http.ResponseWriter,r *http.Request){
	r.Body=http.MaxBytesReader(w,r.Body,1<<20)
	var o models.Order
	if err:=json.NewDecoder(r.Body).Decode(&o);err!=nil{writeErr(w,http.StatusBadRequest,"invalid JSON");return}
	if o.PaymentMethod=="" { o.PaymentMethod="cash_on_delivery" }
	if o.PaymentMethod!="mpesa"&&o.PaymentMethod!="cash_on_delivery" { writeErr(w,http.StatusBadRequest,"unsupported payment method");return }
	if o.PaymentMethod=="mpesa"&&a.Payment==nil { writeErr(w,http.StatusServiceUnavailable,"M-Pesa checkout is not configured yet. Please choose pay on delivery or contact the shop.");return }
	placed,err:=a.Store.PlaceOrder(o)
	if err!=nil {
		if errors.Is(err,store.ErrOutOfStock){writeErr(w,http.StatusConflict,err.Error())}else{writeErr(w,http.StatusUnprocessableEntity,err.Error())}
		return
	}
	if placed.PaymentMethod=="mpesa" {
		ctx,cancel:=context.WithTimeout(r.Context(),25*time.Second)
		stk,stkErr:=a.Payment.STKPush(ctx,placed.Phone,placed.Total,placed.ID)
		cancel()
		if stkErr!=nil { _,_ = a.Store.SetStatus(placed.ID,"cancelled");writeErr(w,http.StatusBadGateway,"We could not start the M-Pesa prompt. Please try again or choose pay on delivery.");return }
		if err=a.Store.SetPaymentRequest(placed.ID,stk.CheckoutRequestID);err!=nil { writeErr(w,http.StatusInternalServerError,"Payment was initiated but could not be linked to the order. Contact the shop with order number "+strconv.Itoa(placed.ID));return }
		placed.PaymentStatus="pending"
		if a.SMS!=nil { go a.SMS.Send(placed.Phone,fmt.Sprintf("Optech: approve the M-Pesa prompt on your phone to pay KES %d for order #%d.",placed.Total,placed.ID)) }
	}
	if a.Notify!=nil { go a.Notify.NewOrder(placed) }
	if a.SMS!=nil&&placed.PaymentMethod!="mpesa" { go a.SMS.OrderReceived(placed.Name,placed.Phone,placed.ID,placed.Total) }
	writeJSON(w,http.StatusCreated,map[string]any{"id":placed.ID,"total":placed.Total,"status":placed.Status,"paymentMethod":placed.PaymentMethod,"paymentStatus":placed.PaymentStatus,"message":map[bool]string{true:"M-Pesa prompt sent. Enter your PIN on your phone to complete payment.",false:"Order received. We will contact you to confirm delivery."}[placed.PaymentMethod=="mpesa"]})
}

func (a *API) mpesaCallback(w http.ResponseWriter,r *http.Request){
	type item struct{Name string `json:"Name"`;Value any `json:"Value"`}
	var payload struct{Body struct{Callback struct{CheckoutRequestID string `json:"CheckoutRequestID"`;ResultCode int `json:"ResultCode"`;ResultDesc string `json:"ResultDesc"`;Metadata struct{Items []item `json:"Item"`} `json:"CallbackMetadata"`} `json:"stkCallback"`} `json:"Body"`}
	if err:=json.NewDecoder(http.MaxBytesReader(w,r.Body,1<<20)).Decode(&payload);err!=nil{writeJSON(w,http.StatusOK,map[string]string{"Result":"accepted"});return}
	cb:=payload.Body.Callback
	if cb.CheckoutRequestID==""{writeJSON(w,http.StatusOK,map[string]string{"Result":"accepted"});return}
	if cb.ResultCode!=0 {
		o,changed,err:=a.Store.CompletePayment(cb.CheckoutRequestID,false,"")
		if err==nil&&changed {
			_,_ = a.Store.SetStatus(o.ID,"cancelled")
			if a.SMS!=nil { go a.SMS.OrderStatus(o.Phone,o.ID,"cancelled (M-Pesa payment not completed)") }
		}
		writeJSON(w,http.StatusOK,map[string]string{"Result":"accepted"});return
	}
	var amount int
	var receipt,phone string
	for _,it:=range cb.Metadata.Items {
		switch it.Name {
		case "Amount": switch v:=it.Value.(type){case float64:amount=int(v);case string:amount,_=strconv.Atoi(v)}
		case "MpesaReceiptNumber": receipt=fmt.Sprint(it.Value)
		case "PhoneNumber": switch v:=it.Value.(type){case float64:phone=strconv.FormatInt(int64(v),10);case string:phone=v;default:phone=fmt.Sprint(v)}
		}
	}
	var matched *models.Order
	for _,o:=range a.Store.Orders(){if o.CheckoutRequestID==cb.CheckoutRequestID{copy:=o;matched=&copy;break}}
	if matched==nil||amount!=matched.Total||digits(phone)!=digits(matched.Phone)||receipt=="" {
		writeJSON(w,http.StatusOK,map[string]string{"Result":"accepted"});return
	}
	o,changed,err:=a.Store.CompletePayment(cb.CheckoutRequestID,true,receipt)
	if err==nil&&changed&&a.SMS!=nil{go a.SMS.PaymentConfirmed(o.Phone,o.ID,receipt)}
	writeJSON(w,http.StatusOK,map[string]string{"Result":"accepted"})
}

func digits(v string)string{var b strings.Builder;for _,r:=range v{if r>='0'&&r<='9'{b.WriteRune(r)}};d:=b.String();if len(d)>9{return d[len(d)-9:]};return d}

func (a *API) listOrders(w http.ResponseWriter,r *http.Request){writeJSON(w,http.StatusOK,a.Store.Orders())}

func (a *API) setStatus(w http.ResponseWriter,r *http.Request){
	id,_:=strconv.Atoi(r.PathValue("id"))
	var body struct{Status string `json:"status"`}
	if err:=json.NewDecoder(r.Body).Decode(&body);err!=nil{writeErr(w,http.StatusBadRequest,"invalid JSON");return}
	o,err:=a.Store.SetStatus(id,body.Status)
	switch{
	case err==nil:
		if a.Notify!=nil{go a.Notify.OrderStatus(o)}
		if a.SMS!=nil{go a.SMS.OrderStatus(o.Phone,o.ID,o.Status)}
		writeJSON(w,http.StatusOK,o)
	case errors.Is(err,store.ErrNotFound):writeErr(w,http.StatusNotFound,err.Error())
	default:writeErr(w,http.StatusUnprocessableEntity,err.Error())
	}
}

func (a *API) trackOrder(w http.ResponseWriter,r *http.Request){
	ip,_,err:=net.SplitHostPort(r.RemoteAddr);if err!=nil{ip=r.RemoteAddr}
	if !a.track.allow(ip,20,time.Minute){writeErr(w,http.StatusTooManyRequests,"Too many attempts. Please wait a minute and try again.");return}
	id,_:=strconv.Atoi(r.URL.Query().Get("id"));o,ok:=a.Store.Track(id,r.URL.Query().Get("phone"))
	if !ok{writeErr(w,http.StatusNotFound,"We couldn't find an order with that number and phone.");return}
	writeJSON(w,http.StatusOK,o)
}


// adminProducts returns the catalogue, including stock, to authenticated staff.
func (a *API) adminProducts(w http.ResponseWriter,r *http.Request) {
	products,err:=a.Store.AdminProducts()
	if err!=nil { writeErr(w,http.StatusServiceUnavailable,err.Error());return }
	writeJSON(w,http.StatusOK,products)
}

func (a *API) saveProduct(w http.ResponseWriter,r *http.Request) {
	r.Body=http.MaxBytesReader(w,r.Body,1<<20)
	var p models.Product
	if err:=json.NewDecoder(r.Body).Decode(&p);err!=nil { writeErr(w,http.StatusBadRequest,"invalid product JSON");return }
	if r.Method==http.MethodPut {
		id,err:=strconv.Atoi(r.PathValue("id"))
		if err!=nil||id<=0 { writeErr(w,http.StatusBadRequest,"invalid product ID");return }
		p.ID=id
	}
	saved,err:=a.Store.SaveProduct(p)
	switch {
	case err==nil:
		code:=http.StatusOK
		if r.Method==http.MethodPost { code=http.StatusCreated }
		writeJSON(w,code,saved)
	case errors.Is(err,store.ErrInvalidProduct):
		writeErr(w,http.StatusUnprocessableEntity,err.Error())
	case errors.Is(err,store.ErrCatalogDatabaseRequired):
		writeErr(w,http.StatusServiceUnavailable,err.Error())
	case errors.Is(err,store.ErrUnknownProduct):
		writeErr(w,http.StatusNotFound,err.Error())
	default:
		writeErr(w,http.StatusInternalServerError,"could not save product")
	}
}

func (a *API) deleteProduct(w http.ResponseWriter,r *http.Request) {
	id,err:=strconv.Atoi(r.PathValue("id"))
	if err!=nil||id<=0 { writeErr(w,http.StatusBadRequest,"invalid product ID");return }
	err=a.Store.DeleteProduct(id)
	switch {
	case err==nil: writeJSON(w,http.StatusOK,map[string]string{"message":"product deleted"})
	case errors.Is(err,store.ErrUnknownProduct): writeErr(w,http.StatusNotFound,err.Error())
	case errors.Is(err,store.ErrProductInUse): writeErr(w,http.StatusConflict,err.Error())
	case errors.Is(err,store.ErrCatalogDatabaseRequired): writeErr(w,http.StatusServiceUnavailable,err.Error())
	default: writeErr(w,http.StatusInternalServerError,"could not delete product")
	}
}
