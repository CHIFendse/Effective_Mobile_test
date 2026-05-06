package main

import (
	"database/sql"
	"log"
	"net/http"

	"effective_mobile_test/internal/config"
	"effective_mobile_test/internal/handler"
	"effective_mobile_test/internal/repository/postgres"
	"effective_mobile_test/internal/service"
	_ "github.com/lib/pq"
)

func main() {
    cfg := config.New()

    db, err := sql.Open("postgres", cfg.DBURL)
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()

    repo := postgres.NewSubscriptionRepo(db)
    svc := service.NewSubscriptionService(repo)
    hdl := handler.NewSubscriptionHandler(svc)

    mux := http.NewServeMux()
    mux.HandleFunc("/subscriptions", hdl.HandleSubscription) 
    mux.HandleFunc("/subscriptions/total", hdl.GetTotal)

    log.Printf("Server starting on port %s", cfg.Port)
    log.Fatal(http.ListenAndServe(":"+cfg.Port, mux))
}