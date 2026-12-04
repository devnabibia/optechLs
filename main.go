package main

import (
	"log"
	"context"
	"database/sql"
	"time"

	_ "github.com/lib/pq"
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
	var dataStore *store.Store
	if dsn := os.Getenv("DATABASE_URL"); dsn != "" {
		db, err := sql.Open("postgres", dsn)
		if err != nil { log.Fatal("open PostgreSQL connection: ", err) }
		db.SetMaxOpenConns(10)
		db.SetMaxIdleConns(5)
		db.SetConnMaxLifetime(30 * time.Minute)
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		err = db.PingContext(ctx)
		cancel()
		if err != nil { log.Fatal("connect to PostgreSQL: ", err) }
		dataStore, err = store.NewPostgres(db)
		if err != nil { log.Fatal("initialize PostgreSQL store: ", err) }
		log.Println("PostgreSQL persistence enabled.")
	} else {
		dataStore = store.New()
		log.Println("DATABASE_URL is not set; using local JSON order storage.")
	}
	api := &handlers.API{Store: dataStore, AdminUser: user, AdminPassword: pass, Notify: notify.FromEnv()}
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
