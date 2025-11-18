package payment

import (
    "context"
    "crypto/hmac"
    "crypto/sha512"
    "encoding/hex"
    "encoding/json"
    "fmt"
    "time"
    "github.com/North-Pixels-Labs/quick-bite/internal/config"
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/repositories"
    "github.com/North-Pixels-Labs/quick-bite/internal/payments"
    "github.com/google/uuid"
)

type PaymentService struct {
    cfg         *config.Config
    orderRepo   *repositories.OrderRepository
    paymentRepo *repositories.PaymentRepository
    client      *payments.PaystackClient
}

func NewPaymentService(cfg *config.Config, orderRepo *repositories.OrderRepository, paymentRepo *repositories.PaymentRepository) *PaymentService {
    client := payments.NewPaystackClient(cfg.Paystack.SecretKey)
    return &PaymentService{cfg: cfg, orderRepo: orderRepo, paymentRepo: paymentRepo, client: client}
}

type InitiatePaymentRequest struct {
    Type     string `json:"type"` // mobile_money, card
    Provider string `json:"provider"` // paystack
    PhoneNumber *string `json:"phone_number,omitempty"`
    Network     *string `json:"network,omitempty"`
}

type InitiatePaymentResponse struct {
    Payment *models.Payment `json:"payment"`
}

func (s *PaymentService) InitiatePayment(ctx context.Context, orderID uuid.UUID, customerID uuid.UUID, req *InitiatePaymentRequest) (*InitiatePaymentResponse, error) {
    order, err := s.orderRepo.FindByID(orderID)
    if err != nil { return nil, err }
    // Create method on-the-fly (for demo; production should reuse stored methods)
    pm := &models.PaymentMethod{UserID: customerID, Type: req.Type, Provider: req.Provider, PhoneNumber: req.PhoneNumber, Network: req.Network, IsDefault: false, IsActive: true}
    if err := s.paymentRepo.CreateMethod(pm); err != nil { return nil, err }

    p := &models.Payment{OrderID: order.ID, PaymentMethodID: pm.ID, Amount: order.TotalAmount, Currency: "GHS", Status: "pending"}
    if err := s.paymentRepo.CreatePayment(p); err != nil { return nil, err }

    ref := fmt.Sprintf("QB-PAY-%d", time.Now().UnixNano())
    p.ProviderTransactionID = &ref
    _ = s.paymentRepo.UpdatePayment(p)
    amountInBase := order.TotalAmount * 100
    if req.Type == "card" {
        initReq := &payments.InitializeTxnRequest{Email: order.CustomerID.String()+"@quickbite.local", Amount: amountInBase, Currency: "GHS", Reference: ref}
        if _, err := s.client.InitializeTransaction(initReq); err != nil { return nil, err }
        p.Status = "processing"
        p.ProcessedAt = ptrTime(time.Now())
        _ = s.paymentRepo.UpdatePayment(p)
    } else {
        mmReq := &payments.ChargeMobileMoneyRequest{Email: order.CustomerID.String()+"@quickbite.local", Amount: amountInBase, Currency: "GHS", Reference: ref}
        if req.PhoneNumber != nil { mmReq.MobileMoney.Phone = *req.PhoneNumber }
        if req.Network != nil { mmReq.MobileMoney.Provider = *req.Network }
        if _, err := s.client.ChargeMobileMoney(mmReq); err != nil { return nil, err }
        p.Status = "processing"
        p.ProcessedAt = ptrTime(time.Now())
        _ = s.paymentRepo.UpdatePayment(p)
    }
    return &InitiatePaymentResponse{Payment: p}, nil
}

func ptrTime(t time.Time) *time.Time { return &t }
func (s *PaymentService) HandlePaystackWebhook(ctx context.Context, body []byte, signature string) error {
    mac := hmac.New(sha512.New, []byte(s.cfg.Paystack.SecretKey))
    mac.Write(body)
    expected := hex.EncodeToString(mac.Sum(nil))
    if signature != expected { return fmt.Errorf("invalid signature") }
    var payload struct {
        Event string `json:"event"`
        Data  struct {
            Reference string `json:"reference"`
            Status    string `json:"status"`
            ID        int64  `json:"id"`
        } `json:"data"`
    }
    if err := json.Unmarshal(body, &payload); err != nil { return err }
    p, err := s.paymentRepo.FindByProviderReference(payload.Data.Reference)
    if err != nil { return err }
    switch payload.Data.Status {
    case "success", "successful":
        p.Status = "successful"
    case "failed", "error":
        p.Status = "failed"
    default:
        p.Status = payload.Data.Status
    }
    p.ProcessedAt = ptrTime(time.Now())
    return s.paymentRepo.UpdatePayment(p)
}