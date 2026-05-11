package repositories

import (
	"bank-api/internal/models"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type Repository struct{ DB *sql.DB }

func New(db *sql.DB) *Repository { return &Repository{DB: db} }

func (r *Repository) UserExists(ctx context.Context, username, email string) (bool, error) {
	var exists bool
	err := r.DB.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE username=$1 OR email=$2)`, username, email).Scan(&exists)
	return exists, err
}
func (r *Repository) CreateUser(ctx context.Context, username, email, passwordHash string) (string, error) {
	var id string
	err := r.DB.QueryRowContext(ctx, `INSERT INTO users(username,email,password_hash) VALUES($1,$2,$3) RETURNING id`, username, email, passwordHash).Scan(&id)
	return id, err
}
func (r *Repository) GetUserByID(ctx context.Context, id string) (models.User, error) {
	var u models.User
	err := r.DB.QueryRowContext(ctx, `SELECT id,username,email,password_hash,created_at FROM users WHERE id=$1`, id).Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.CreatedAt)
	return u, err
}
func (r *Repository) GetUserByEmail(ctx context.Context, email string) (models.User, error) {
	var u models.User
	err := r.DB.QueryRowContext(ctx, `SELECT id,username,email,password_hash,created_at FROM users WHERE email=$1`, email).Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.CreatedAt)
	return u, err
}
func (r *Repository) CreateAccount(ctx context.Context, userID, currency string) (models.Account, error) {
	if currency == "" {
		currency = "RUB"
	}
	if currency != "RUB" {
		return models.Account{}, errors.New("only RUB is supported")
	}
	var a models.Account
	err := r.DB.QueryRowContext(ctx, `INSERT INTO accounts(user_id,currency) VALUES($1,$2) RETURNING id,user_id,balance,currency,created_at`, userID, currency).Scan(&a.ID, &a.UserID, &a.Balance, &a.Currency, &a.CreatedAt)
	return a, err
}
func (r *Repository) GetAccounts(ctx context.Context, userID string) ([]models.Account, error) {
	rows, err := r.DB.QueryContext(ctx, `SELECT id,user_id,balance,currency,created_at FROM accounts WHERE user_id=$1 ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Account
	for rows.Next() {
		var a models.Account
		if err := rows.Scan(&a.ID, &a.UserID, &a.Balance, &a.Currency, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
func (r *Repository) AccountBelongsToUser(ctx context.Context, tx *sql.Tx, accountID, userID string) (bool, error) {
	q := `SELECT EXISTS(SELECT 1 FROM accounts WHERE id=$1 AND user_id=$2)`
	var ok bool
	var err error
	if tx != nil {
		err = tx.QueryRowContext(ctx, q, accountID, userID).Scan(&ok)
	} else {
		err = r.DB.QueryRowContext(ctx, q, accountID, userID).Scan(&ok)
	}
	return ok, err
}
func (r *Repository) Deposit(ctx context.Context, userID, accountID string, amount float64) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	ok, err := r.AccountBelongsToUser(ctx, tx, accountID, userID)
	if err != nil || !ok {
		return errors.New("account not found or access denied")
	}
	_, err = tx.ExecContext(ctx, `UPDATE accounts SET balance=balance+$1 WHERE id=$2`, amount, accountID)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO transactions(to_account_id,user_id,type,amount,description) VALUES($1,$2,'deposit',$3,'balance top up')`, accountID, userID, amount)
	if err != nil {
		return err
	}
	return tx.Commit()
}
func (r *Repository) Transfer(ctx context.Context, userID, fromID, toID string, amount float64) error {
	tx, err := r.DB.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return err
	}
	defer tx.Rollback()
	ok, err := r.AccountBelongsToUser(ctx, tx, fromID, userID)
	if err != nil || !ok {
		return errors.New("source account not found or access denied")
	}
	var balance float64
	if err = tx.QueryRowContext(ctx, `SELECT balance FROM accounts WHERE id=$1 FOR UPDATE`, fromID).Scan(&balance); err != nil {
		return err
	}
	if balance < amount {
		return errors.New("insufficient funds")
	}
	res, err := tx.ExecContext(ctx, `UPDATE accounts SET balance=balance+$1 WHERE id=$2`, amount, toID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return errors.New("destination account not found")
	}
	_, err = tx.ExecContext(ctx, `UPDATE accounts SET balance=balance-$1 WHERE id=$2`, amount, fromID)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO transactions(from_account_id,to_account_id,user_id,type,amount,description) VALUES($1,$2,$3,'transfer',$4,'money transfer')`, fromID, toID, userID, amount)
	if err != nil {
		return err
	}
	return tx.Commit()
}
func (r *Repository) CreateCard(ctx context.Context, userID, accountID, number, expiry, cvvHash, hmacSig, pgpKey string) (models.Card, error) {
	var c models.Card
	err := r.DB.QueryRowContext(ctx, `INSERT INTO cards(user_id,account_id,encrypted_number,encrypted_expiry,cvv_hash,hmac_signature) VALUES($1,$2,pgp_sym_encrypt($3,$7),pgp_sym_encrypt($4,$7),$5,$6) RETURNING id,user_id,account_id,pgp_sym_decrypt(encrypted_number,$7),pgp_sym_decrypt(encrypted_expiry,$7),cvv_hash,hmac_signature,created_at`, userID, accountID, number, expiry, cvvHash, hmacSig, pgpKey).Scan(&c.ID, &c.UserID, &c.AccountID, &c.Number, &c.Expiry, &c.CVVHash, &c.HMACSignature, &c.CreatedAt)
	return c, err
}
func (r *Repository) GetCards(ctx context.Context, userID, pgpKey string) ([]models.Card, error) {
	rows, err := r.DB.QueryContext(ctx, `SELECT id,user_id,account_id,pgp_sym_decrypt(encrypted_number,$2),pgp_sym_decrypt(encrypted_expiry,$2),cvv_hash,hmac_signature,created_at FROM cards WHERE user_id=$1 ORDER BY created_at DESC`, userID, pgpKey)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Card
	for rows.Next() {
		var c models.Card
		if err := rows.Scan(&c.ID, &c.UserID, &c.AccountID, &c.Number, &c.Expiry, &c.CVVHash, &c.HMACSignature, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
func (r *Repository) CreateCredit(ctx context.Context, userID, accountID string, principal, rate, monthly float64, months int) (models.Credit, error) {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return models.Credit{}, err
	}
	defer tx.Rollback()
	ok, err := r.AccountBelongsToUser(ctx, tx, accountID, userID)
	if err != nil || !ok {
		return models.Credit{}, errors.New("account not found or access denied")
	}
	var c models.Credit
	err = tx.QueryRowContext(ctx, `INSERT INTO credits(user_id,account_id,principal,annual_rate,months,monthly_payment) VALUES($1,$2,$3,$4,$5,$6) RETURNING id,user_id,account_id,principal,annual_rate,months,monthly_payment,status,created_at`, userID, accountID, principal, rate, months, monthly).Scan(&c.ID, &c.UserID, &c.AccountID, &c.Principal, &c.AnnualRate, &c.Months, &c.MonthlyPayment, &c.Status, &c.CreatedAt)
	if err != nil {
		return c, err
	}
	for i := 1; i <= months; i++ {
		_, err = tx.ExecContext(ctx, `INSERT INTO payment_schedules(credit_id,due_date,amount) VALUES($1,$2,$3)`, c.ID, time.Now().AddDate(0, i, 0), monthly)
		if err != nil {
			return c, err
		}
	}
	_, err = tx.ExecContext(ctx, `UPDATE accounts SET balance=balance+$1 WHERE id=$2`, principal, accountID)
	if err != nil {
		return c, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO transactions(to_account_id,user_id,type,amount,description) VALUES($1,$2,'credit',$3,'credit issued')`, accountID, userID, principal)
	if err != nil {
		return c, err
	}
	return c, tx.Commit()
}
func (r *Repository) GetSchedule(ctx context.Context, userID, creditID string) ([]models.PaymentSchedule, error) {
	rows, err := r.DB.QueryContext(ctx, `SELECT ps.id,ps.credit_id,ps.due_date,ps.amount,ps.paid,ps.penalty_applied,ps.paid_at FROM payment_schedules ps JOIN credits c ON c.id=ps.credit_id WHERE ps.credit_id=$1 AND c.user_id=$2 ORDER BY ps.due_date`, creditID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.PaymentSchedule
	for rows.Next() {
		var p models.PaymentSchedule
		if err := rows.Scan(&p.ID, &p.CreditID, &p.DueDate, &p.Amount, &p.Paid, &p.PenaltyApplied, &p.PaidAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
func (r *Repository) Analytics(ctx context.Context, userID string) (map[string]float64, error) {
	res := map[string]float64{"income": 0, "expense": 0, "credit_load": 0, "current_balance": 0}
	_ = r.DB.QueryRowContext(ctx, `SELECT COALESCE(SUM(balance),0) FROM accounts WHERE user_id=$1`, userID).Scan(&res["current_balance"])
	_ = r.DB.QueryRowContext(ctx, `SELECT COALESCE(SUM(amount),0) FROM transactions WHERE user_id=$1 AND type IN ('deposit','credit') AND created_at >= date_trunc('month', now())`, userID).Scan(&res["income"])
	_ = r.DB.QueryRowContext(ctx, `SELECT COALESCE(SUM(amount),0) FROM transactions WHERE user_id=$1 AND type IN ('transfer','payment') AND created_at >= date_trunc('month', now())`, userID).Scan(&res["expense"])
	_ = r.DB.QueryRowContext(ctx, `SELECT COALESCE(SUM(monthly_payment),0) FROM credits WHERE user_id=$1 AND status='active'`, userID).Scan(&res["credit_load"])
	return res, nil
}
func (r *Repository) PredictBalance(ctx context.Context, userID, accountID string, days int) (float64, error) {
	var balance, planned float64
	err := r.DB.QueryRowContext(ctx, `SELECT balance FROM accounts WHERE id=$1 AND user_id=$2`, accountID, userID).Scan(&balance)
	if err != nil {
		return 0, err
	}
	_ = r.DB.QueryRowContext(ctx, `SELECT COALESCE(SUM(ps.amount),0) FROM payment_schedules ps JOIN credits c ON c.id=ps.credit_id WHERE c.account_id=$1 AND c.user_id=$2 AND ps.paid=false AND ps.due_date <= CURRENT_DATE + ($3 || ' days')::interval`, accountID, userID, days).Scan(&planned)
	return balance - planned, nil
}
func (r *Repository) ProcessDuePayments(ctx context.Context) (int, error) {
	tx, err := r.DB.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, `SELECT ps.id,c.account_id,c.user_id,ps.amount,ps.penalty_applied FROM payment_schedules ps JOIN credits c ON c.id=ps.credit_id WHERE ps.paid=false AND ps.due_date <= CURRENT_DATE FOR UPDATE`)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	type due struct {
		sid, acc, userID string
		amount           float64
		penaltyApplied   bool
	}
	var items []due
	for rows.Next() {
		var d due
		if err := rows.Scan(&d.sid, &d.acc, &d.userID, &d.amount, &d.penaltyApplied); err != nil {
			return 0, err
		}
		items = append(items, d)
	}
	count := 0
	for _, d := range items {
		var bal float64
		if err := tx.QueryRowContext(ctx, `SELECT balance FROM accounts WHERE id=$1 FOR UPDATE`, d.acc).Scan(&bal); err != nil {
			return count, err
		}
		amt := d.amount
		if bal < amt && !d.penaltyApplied {
			amt = amt * 1.10
			_, _ = tx.ExecContext(ctx, `UPDATE payment_schedules SET penalty_applied=true, amount=$1 WHERE id=$2`, amt, d.sid)
			continue
		}
		if bal >= amt {
			_, err = tx.ExecContext(ctx, `UPDATE accounts SET balance=balance-$1 WHERE id=$2`, amt, d.acc)
			if err != nil {
				return count, err
			}
			_, err = tx.ExecContext(ctx, `UPDATE payment_schedules SET paid=true, paid_at=now() WHERE id=$1`, d.sid)
			if err != nil {
				return count, err
			}
			_, err = tx.ExecContext(ctx, `INSERT INTO transactions(from_account_id,user_id,type,amount,description) VALUES($1,$2,'payment',$3,'credit payment')`, d.acc, d.userID, amt)
			if err != nil {
				return count, err
			}
			count++
		}
	}
	return count, tx.Commit()
}
func FormatPQError(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("database error: %w", err)
}
