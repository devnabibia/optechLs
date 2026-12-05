package store

import (
	"errors"
	"testing"

	"optech/backend/app/models"
)

func TestSaveProductRejectsInvalidCatalogueEntry(t *testing.T) {
	s:=&Store{}
	_,err:=s.SaveProduct(models.Product{})
	if !errors.Is(err,ErrInvalidProduct) { t.Fatalf("expected ErrInvalidProduct, got %v",err) }
}

func TestProductManagementRequiresPostgres(t *testing.T) {
	s:=&Store{}
	valid:=models.Product{Name:"Frame",Brand:"Optech",Shape:"round",Color:"black",Price:2500,Stock:4}
	if _,err:=s.SaveProduct(valid);!errors.Is(err,ErrCatalogDatabaseRequired) { t.Fatalf("expected database requirement, got %v",err) }
	if _,err:=s.AdminProducts();!errors.Is(err,ErrCatalogDatabaseRequired) { t.Fatalf("expected database requirement, got %v",err) }
	if err:=s.DeleteProduct(1);!errors.Is(err,ErrCatalogDatabaseRequired) { t.Fatalf("expected database requirement, got %v",err) }
}

func TestCancelledOrderCannotReceivePayment(t *testing.T) {
	s:=&Store{orders:[]models.Order{{ID:1,Status:"cancelled",PaymentStatus:"pending",CheckoutRequestID:"checkout-1"}}}
	_,changed,err:=s.CompletePayment("checkout-1",true,"ABC123")
	if changed { t.Fatal("cancelled order must not be marked paid") }
	if !errors.Is(err,ErrFinal) { t.Fatalf("expected ErrFinal, got %v",err) }
}

func TestPaidOrderCannotBeCancelled(t *testing.T) {
	s:=&Store{orders:[]models.Order{{ID:1,Status:"confirmed",PaymentStatus:"paid"}}}
	_,err:=s.SetStatus(1,"cancelled")
	if !errors.Is(err,ErrPaidOrderCancellation) { t.Fatalf("expected ErrPaidOrderCancellation, got %v",err) }
}
