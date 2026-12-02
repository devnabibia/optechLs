package main

import (
	"log"
	"net/http"
	"os"

	"optech/backend/app/handlers"
	"optech/backend/app/notify"
	"optech/backend/app/store"
	"optech/backend/web"
)

func main() {
	user := os.Getenv("ADMIN_USER")
	if user == "" {
		user = "dennis"
	}
	pass := os.Getenv("ADMIN_PASSWORD")
	if pass == "" {
		log.Fatal("ADMIN_PASSWORD must be set to a strong, unique password before starting Optech")
	}
	api := &handlers.API{Store: store.New(), AdminUser: user, AdminPassword: pass, Notify: notify.FromEnv()}
	if api.Notify == nil {
		log.Println("Order email alerts are off (set SMTP_HOST, SMTP_USER, SMTP_PASS to turn on).")
	} else {
		log.Println("Order email alerts on, sending to", api.Notify.To)
	}
	mux := http.NewServeMux()
	mux.Handle("/api/", api.Routes())
	mux.Handle("/admin", api.RequireAdmin(web.AdminHandler()))
	mux.Handle("/", web.Handler())

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Println("Optech is running on port", port, "(orders: /admin)")
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
