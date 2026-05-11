package services

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"time"

	"bank-api/internal/config"
	"bank-api/internal/models"
	"bank-api/internal/repositories"
	"bank-api/internal/utils"
	"github.com/beevik/etree"
	"github.com/sirupsen/logrus"
	gomail "gopkg.in/gomail.v2"
)

type Service struct {
	Repo *repositories.Repository
	Cfg  *config.Config
	Log  *logrus.Logger
}

func New(r *repositories.Repository, c *config.Config, l *logrus.Logger) *Service {
	return &Service{Repo: r, Cfg: c, Log: l}
}
func (s *Service) Register(ctx context.Context, req models.RegisterRequest) (string, error) {
	if req.Username == "" {
		return "", errors.New("username required")
	}
	if err := utils.ValidateEmail(req.Email); err != nil {
		return "", err
	}
	if err := utils.ValidatePassword(req.Password); err != nil {
		return "", err
	}
	exists, err := s.Repo.UserExists(ctx, req.Username, req.Email)
	if err != nil {
		return "", err
	}
	if exists {
		return "", errors.New("username or email already exists")
	}
	h, err := utils.HashPassword(req.Password)
	if err != nil {
		return "", err
	}
	return s.Repo.CreateUser(ctx, req.Username, req.Email, h)
}
func (s *Service) Login(ctx context.Context, req models.LoginRequest) (string, error) {
	u, err := s.Repo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		return "", errors.New("invalid credentials")
	}
	if err := utils.CheckPassword(u.PasswordHash, req.Password); err != nil {
		return "", errors.New("invalid credentials")
	}
	return utils.GenerateJWT(u.ID, s.Cfg.JWTSecret)
}
func (s *Service) CreateAccount(ctx context.Context, userID string, req models.CreateAccountRequest) (models.Account, error) {
	return s.Repo.CreateAccount(ctx, userID, req.Currency)
}
func (s *Service) GetAccounts(ctx context.Context, userID string) ([]models.Account, error) {
	return s.Repo.GetAccounts(ctx, userID)
}
func (s *Service) Deposit(ctx context.Context, userID string, req models.MoneyRequest) error {
	if err := utils.ValidateAmount(req.Amount); err != nil {
		return err
	}
	if err := s.Repo.Deposit(ctx, userID, req.AccountID, req.Amount); err != nil {
		return err
	}
	s.notifyPayment(ctx, userID, req.Amount)
	return nil
}
func (s *Service) Transfer(ctx context.Context, userID string, req models.TransferRequest) error {
	if err := utils.ValidateAmount(req.Amount); err != nil {
		return err
	}
	if req.FromAccountID == req.ToAccountID {
		return errors.New("accounts must be different")
	}
	if err := s.Repo.Transfer(ctx, userID, req.FromAccountID, req.ToAccountID, req.Amount); err != nil {
		return err
	}
	s.notifyPayment(ctx, userID, req.Amount)
	return nil
}
func (s *Service) CreateCard(ctx context.Context, userID string, req models.CreateCardRequest) (models.CardResponse, error) {
	ok, err := s.Repo.AccountBelongsToUser(ctx, nil, req.AccountID, userID)
	if err != nil || !ok {
		return models.CardResponse{}, errors.New("account not found or access denied")
	}
	number, err := utils.GenerateLuhnCardNumber()
	if err != nil {
		return models.CardResponse{}, err
	}
	expiry := utils.GenerateExpiry()
	cvv, err := utils.GenerateCVV()
	if err != nil {
		return models.CardResponse{}, err
	}
	cvvHash, err := utils.HashCVV(cvv)
	if err != nil {
		return models.CardResponse{}, err
	}
	sig := utils.ComputeHMAC(number+expiry, []byte(s.Cfg.CardHMACSecret))
	c, err := s.Repo.CreateCard(ctx, userID, req.AccountID, number, expiry, cvvHash, sig, s.Cfg.CardPGPKey)
	if err != nil {
		return models.CardResponse{}, err
	}
	return models.CardResponse{ID: c.ID, AccountID: c.AccountID, Number: c.Number, Expiry: c.Expiry, CreatedAt: c.CreatedAt}, nil
}
func (s *Service) GetCards(ctx context.Context, userID string) ([]models.CardResponse, error) {
	cards, err := s.Repo.GetCards(ctx, userID, s.Cfg.CardPGPKey)
	if err != nil {
		return nil, err
	}
	out := []models.CardResponse{}
	for _, c := range cards {
		if !utils.VerifyHMAC(c.Number+c.Expiry, c.HMACSignature, []byte(s.Cfg.CardHMACSecret)) {
			return nil, errors.New("card integrity check failed")
		}
		out = append(out, models.CardResponse{ID: c.ID, AccountID: c.AccountID, Number: c.Number, Expiry: c.Expiry, CreatedAt: c.CreatedAt})
	}
	return out, nil
}
func (s *Service) CreateCredit(ctx context.Context, userID string, req models.CreateCreditRequest) (models.Credit, error) {
	if req.Principal <= 0 || req.Months <= 0 {
		return models.Credit{}, errors.New("principal and months must be positive")
	}
	rate, err := s.GetCentralBankRate(ctx)
	if err != nil {
		s.Log.Warnf("CBR unavailable, fallback rate used: %v", err)
		rate = 21.0
	}
	monthly := annuity(req.Principal, rate, req.Months)
	return s.Repo.CreateCredit(ctx, userID, req.AccountID, req.Principal, rate, monthly, req.Months)
}
func annuity(p, annual float64, months int) float64 {
	m := annual / 100 / 12
	return math.Round((p*m*math.Pow(1+m, float64(months))/(math.Pow(1+m, float64(months))-1))*100) / 100
}
func (s *Service) GetSchedule(ctx context.Context, userID, creditID string) ([]models.PaymentSchedule, error) {
	return s.Repo.GetSchedule(ctx, userID, creditID)
}
func (s *Service) Analytics(ctx context.Context, userID string) (map[string]float64, error) {
	return s.Repo.Analytics(ctx, userID)
}
func (s *Service) Predict(ctx context.Context, userID, accountID string, days int) (float64, error) {
	if days < 1 || days > 365 {
		return 0, errors.New("days must be between 1 and 365")
	}
	return s.Repo.PredictBalance(ctx, userID, accountID, days)
}
func (s *Service) ProcessDuePayments(ctx context.Context) (int, error) {
	return s.Repo.ProcessDuePayments(ctx)
}

func (s *Service) GetCentralBankRate(ctx context.Context) (float64, error) {
	body := fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?><soap12:Envelope xmlns:soap12="http://www.w3.org/2003/05/soap-envelope"><soap12:Body><KeyRate xmlns="http://web.cbr.ru/"><fromDate>%s</fromDate><ToDate>%s</ToDate></KeyRate></soap12:Body></soap12:Envelope>`, time.Now().AddDate(0, 0, -30).Format("2006-01-02"), time.Now().Format("2006-01-02"))
	req, err := http.NewRequestWithContext(ctx, "POST", "https://www.cbr.ru/DailyInfoWebServ/DailyInfo.asmx", bytes.NewBufferString(body))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/soap+xml; charset=utf-8")
	req.Header.Set("SOAPAction", "http://web.cbr.ru/KeyRate")
	client := http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, err
	}
	doc := etree.NewDocument()
	if err := doc.ReadFromBytes(raw); err != nil {
		return 0, err
	}
	els := doc.FindElements("//diffgram/KeyRate/KR")
	if len(els) == 0 {
		return 0, errors.New("key rate not found")
	}
	rateEl := els[0].FindElement("./Rate")
	if rateEl == nil {
		return 0, errors.New("rate tag not found")
	}
	var rate float64
	if _, err := fmt.Sscanf(rateEl.Text(), "%f", &rate); err != nil {
		return 0, err
	}
	return rate + 5, nil
}
func (s *Service) SendPaymentEmail(to string, amount float64) error {
	if s.Cfg.SMTPUser == "" {
		return nil
	}
	m := gomail.NewMessage()
	m.SetHeader("From", s.Cfg.SMTPFrom)
	m.SetHeader("To", to)
	m.SetHeader("Subject", "Платеж успешно проведен")
	m.SetBody("text/html", fmt.Sprintf(`<h1>Спасибо за оплату!</h1><p>Сумма: <strong>%.2f RUB</strong></p>`, amount))
	d := gomail.NewDialer(s.Cfg.SMTPHost, s.Cfg.SMTPPort, s.Cfg.SMTPUser, s.Cfg.SMTPPass)
	d.TLSConfig = &tls.Config{ServerName: s.Cfg.SMTPHost, InsecureSkipVerify: false}
	return d.DialAndSend(m)
}
func (s *Service) notifyPayment(ctx context.Context, userID string, amount float64) {
	user, err := s.Repo.GetUserByID(ctx, userID)
	if err != nil {
		s.Log.Warnf("payment email skipped: %v", err)
		return
	}
	if err := s.SendPaymentEmail(user.Email, amount); err != nil {
		s.Log.Warnf("payment email failed: %v", err)
	}
}
