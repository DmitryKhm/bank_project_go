package models

import "time"

type User struct {
	ID           string    `json:"id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}
type Account struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Currency  string    `json:"currency"`
	Balance   float64   `json:"balance"`
	CreatedAt time.Time `json:"created_at"`
}
type Card struct {
	ID            string    `json:"id"`
	UserID        string    `json:"user_id"`
	AccountID     string    `json:"account_id"`
	Number        string    `json:"number"`
	Expiry        string    `json:"expiry"`
	CVVHash       string    `json:"-"`
	HMACSignature string    `json:"-"`
	CreatedAt     time.Time `json:"created_at"`
}
type Transaction struct {
	ID            string    `json:"id"`
	UserID        string    `json:"user_id"`
	Type          string    `json:"type"`
	Description   string    `json:"description"`
	FromAccountID *string   `json:"from_account_id,omitempty"`
	ToAccountID   *string   `json:"to_account_id,omitempty"`
	Amount        float64   `json:"amount"`
	CreatedAt     time.Time `json:"created_at"`
}
type Credit struct {
	ID             string    `json:"id"`
	UserID         string    `json:"user_id"`
	AccountID      string    `json:"account_id"`
	Status         string    `json:"status"`
	Principal      float64   `json:"principal"`
	AnnualRate     float64   `json:"annual_rate"`
	MonthlyPayment float64   `json:"monthly_payment"`
	Months         int       `json:"months"`
	CreatedAt      time.Time `json:"created_at"`
}
type PaymentSchedule struct {
	ID             string     `json:"id"`
	CreditID       string     `json:"credit_id"`
	DueDate        time.Time  `json:"due_date"`
	Amount         float64    `json:"amount"`
	Paid           bool       `json:"paid"`
	PenaltyApplied bool       `json:"penalty_applied"`
	PaidAt         *time.Time `json:"paid_at,omitempty"`
}

type RegisterRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
type TokenResponse struct {
	Token string `json:"token"`
}
type CreateAccountRequest struct {
	Currency string `json:"currency"`
}
type MoneyRequest struct {
	AccountID string  `json:"account_id"`
	Amount    float64 `json:"amount"`
}
type TransferRequest struct {
	FromAccountID string  `json:"from_account_id"`
	ToAccountID   string  `json:"to_account_id"`
	Amount        float64 `json:"amount"`
}
type CreateCardRequest struct {
	AccountID string `json:"account_id"`
}
type CardResponse struct {
	ID        string    `json:"id"`
	AccountID string    `json:"account_id"`
	Number    string    `json:"number"`
	Expiry    string    `json:"expiry"`
	CreatedAt time.Time `json:"created_at"`
}
type CreateCreditRequest struct {
	AccountID string  `json:"account_id"`
	Principal float64 `json:"principal"`
	Months    int     `json:"months"`
}
type AnalyticsResponse struct {
	Income         float64 `json:"income"`
	Expense        float64 `json:"expense"`
	CreditLoad     float64 `json:"credit_load"`
	CurrentBalance float64 `json:"current_balance"`
}
type BalancePredictionResponse struct {
	AccountID        string  `json:"account_id"`
	Days             int     `json:"days"`
	PredictedBalance float64 `json:"predicted_balance"`
}
type ErrorResponse struct {
	Error string `json:"error"`
}
