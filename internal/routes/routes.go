package routes

import (
	"bank-api/internal/config"
	"bank-api/internal/handlers"
	"bank-api/internal/middleware"
	"github.com/gorilla/mux"
)

func New(h *handlers.Handler, cfg *config.Config) *mux.Router {
	r := mux.NewRouter()
	r.HandleFunc("/health", h.Health).Methods("GET")
	r.HandleFunc("/register", h.Register).Methods("POST")
	r.HandleFunc("/login", h.Login).Methods("POST")
	a := r.PathPrefix("/").Subrouter()
	a.Use(middleware.Auth(cfg.JWTSecret))
	a.HandleFunc("/accounts", h.CreateAccount).Methods("POST")
	a.HandleFunc("/accounts", h.GetAccounts).Methods("GET")
	a.HandleFunc("/accounts/deposit", h.Deposit).Methods("POST")
	a.HandleFunc("/transfer", h.Transfer).Methods("POST")
	a.HandleFunc("/cards", h.CreateCard).Methods("POST")
	a.HandleFunc("/cards", h.GetCards).Methods("GET")
	a.HandleFunc("/credits", h.CreateCredit).Methods("POST")
	a.HandleFunc("/credits/{creditId}/schedule", h.Schedule).Methods("GET")
	a.HandleFunc("/analytics", h.Analytics).Methods("GET")
	a.HandleFunc("/accounts/{accountId}/predict", h.Predict).Methods("GET")
	return r
}
