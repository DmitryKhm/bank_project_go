package handlers

import (
	"bank-api/internal/middleware"
	"bank-api/internal/models"
	"bank-api/internal/services"
	"bank-api/internal/utils"
	"encoding/json"
	"github.com/gorilla/mux"
	"net/http"
	"strconv"
)

type Handler struct{ S *services.Service }

func New(s *services.Service) *Handler    { return &Handler{S: s} }
func decode(r *http.Request, v any) error { return json.NewDecoder(r.Body).Decode(v) }
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest
	if err := decode(r, &req); err != nil {
		utils.Error(w, 400, "invalid json")
		return
	}
	id, err := h.S.Register(r.Context(), req)
	if err != nil {
		utils.Error(w, 400, err.Error())
		return
	}
	utils.JSON(w, 201, map[string]string{"id": id})
}
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := decode(r, &req); err != nil {
		utils.Error(w, 400, "invalid json")
		return
	}
	t, err := h.S.Login(r.Context(), req)
	if err != nil {
		utils.Error(w, 401, err.Error())
		return
	}
	utils.JSON(w, 200, models.TokenResponse{Token: t})
}
func (h *Handler) CreateAccount(w http.ResponseWriter, r *http.Request) {
	var req models.CreateAccountRequest
	if err := decode(r, &req); err != nil {
		utils.Error(w, 400, "invalid json")
		return
	}
	a, err := h.S.CreateAccount(r.Context(), middleware.UserID(r), req)
	if err != nil {
		utils.Error(w, 400, err.Error())
		return
	}
	utils.JSON(w, 201, a)
}
func (h *Handler) GetAccounts(w http.ResponseWriter, r *http.Request) {
	a, err := h.S.GetAccounts(r.Context(), middleware.UserID(r))
	if err != nil {
		utils.Error(w, 500, err.Error())
		return
	}
	utils.JSON(w, 200, a)
}
func (h *Handler) Deposit(w http.ResponseWriter, r *http.Request) {
	var req models.MoneyRequest
	if err := decode(r, &req); err != nil {
		utils.Error(w, 400, "invalid json")
		return
	}
	if err := h.S.Deposit(r.Context(), middleware.UserID(r), req); err != nil {
		utils.Error(w, 400, err.Error())
		return
	}
	utils.JSON(w, 200, map[string]string{"status": "ok"})
}
func (h *Handler) Transfer(w http.ResponseWriter, r *http.Request) {
	var req models.TransferRequest
	if err := decode(r, &req); err != nil {
		utils.Error(w, 400, "invalid json")
		return
	}
	if err := h.S.Transfer(r.Context(), middleware.UserID(r), req); err != nil {
		utils.Error(w, 400, err.Error())
		return
	}
	utils.JSON(w, 200, map[string]string{"status": "ok"})
}
func (h *Handler) CreateCard(w http.ResponseWriter, r *http.Request) {
	var req models.CreateCardRequest
	if err := decode(r, &req); err != nil {
		utils.Error(w, 400, "invalid json")
		return
	}
	c, err := h.S.CreateCard(r.Context(), middleware.UserID(r), req)
	if err != nil {
		utils.Error(w, 400, err.Error())
		return
	}
	utils.JSON(w, 201, c)
}
func (h *Handler) GetCards(w http.ResponseWriter, r *http.Request) {
	c, err := h.S.GetCards(r.Context(), middleware.UserID(r))
	if err != nil {
		utils.Error(w, 500, err.Error())
		return
	}
	utils.JSON(w, 200, c)
}
func (h *Handler) CreateCredit(w http.ResponseWriter, r *http.Request) {
	var req models.CreateCreditRequest
	if err := decode(r, &req); err != nil {
		utils.Error(w, 400, "invalid json")
		return
	}
	c, err := h.S.CreateCredit(r.Context(), middleware.UserID(r), req)
	if err != nil {
		utils.Error(w, 400, err.Error())
		return
	}
	utils.JSON(w, 201, c)
}
func (h *Handler) Schedule(w http.ResponseWriter, r *http.Request) {
	s, err := h.S.GetSchedule(r.Context(), middleware.UserID(r), mux.Vars(r)["creditId"])
	if err != nil {
		utils.Error(w, 400, err.Error())
		return
	}
	utils.JSON(w, 200, s)
}
func (h *Handler) Analytics(w http.ResponseWriter, r *http.Request) {
	a, err := h.S.Analytics(r.Context(), middleware.UserID(r))
	if err != nil {
		utils.Error(w, 500, err.Error())
		return
	}
	utils.JSON(w, 200, a)
}
func (h *Handler) Predict(w http.ResponseWriter, r *http.Request) {
	days, _ := strconv.Atoi(r.URL.Query().Get("days"))
	if days == 0 {
		days = 30
	}
	bal, err := h.S.Predict(r.Context(), middleware.UserID(r), mux.Vars(r)["accountId"], days)
	if err != nil {
		utils.Error(w, 400, err.Error())
		return
	}
	utils.JSON(w, 200, models.BalancePredictionResponse{AccountID: mux.Vars(r)["accountId"], Days: days, PredictedBalance: bal})
}
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	utils.JSON(w, 200, map[string]string{"status": "ok"})
}
