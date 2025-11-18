package payments

import (
    "bytes"
    "encoding/json"
    "fmt"
    "net/http"
    "time"
)

type PaystackClient struct {
    SecretKey string
    BaseURL   string
    HTTP      *http.Client
}

func NewPaystackClient(secret string) *PaystackClient {
    return &PaystackClient{SecretKey: secret, BaseURL: "https://api.paystack.co", HTTP: &http.Client{Timeout: 30 * time.Second}}
}

type InitializeTxnRequest struct {
    Email    string `json:"email"`
    Amount   int64  `json:"amount"`
    Currency string `json:"currency"`
    Reference string `json:"reference"`
}

type InitializeTxnResponse struct {
    Status  bool   `json:"status"`
    Message string `json:"message"`
    Data    struct {
        AuthorizationURL string `json:"authorization_url"`
        AccessCode       string `json:"access_code"`
        Reference        string `json:"reference"`
    } `json:"data"`
}

func (c *PaystackClient) InitializeTransaction(req *InitializeTxnRequest) (*InitializeTxnResponse, error) {
    body, _ := json.Marshal(req)
    httpReq, _ := http.NewRequest("POST", c.BaseURL+"/transaction/initialize", bytes.NewReader(body))
    httpReq.Header.Set("Content-Type", "application/json")
    httpReq.Header.Set("Authorization", "Bearer "+c.SecretKey)
    resp, err := c.HTTP.Do(httpReq)
    if err != nil { return nil, err }
    defer resp.Body.Close()
    var out InitializeTxnResponse
    if err := json.NewDecoder(resp.Body).Decode(&out); err != nil { return nil, err }
    if !out.Status { return nil, fmt.Errorf(out.Message) }
    return &out, nil
}

type ChargeMobileMoneyRequest struct {
    Email       string `json:"email"`
    Amount      int64  `json:"amount"`
    Currency    string `json:"currency"`
    Reference   string `json:"reference"`
    MobileMoney struct {
        Phone    string `json:"phone"`
        Provider string `json:"provider"`
    } `json:"mobile_money"`
}

type ChargeResponse struct {
    Status  bool   `json:"status"`
    Message string `json:"message"`
    Data    json.RawMessage `json:"data"`
}

func (c *PaystackClient) ChargeMobileMoney(req *ChargeMobileMoneyRequest) (*ChargeResponse, error) {
    body, _ := json.Marshal(req)
    httpReq, _ := http.NewRequest("POST", c.BaseURL+"/charge", bytes.NewReader(body))
    httpReq.Header.Set("Content-Type", "application/json")
    httpReq.Header.Set("Authorization", "Bearer "+c.SecretKey)
    resp, err := c.HTTP.Do(httpReq)
    if err != nil { return nil, err }
    defer resp.Body.Close()
    var out ChargeResponse
    if err := json.NewDecoder(resp.Body).Decode(&out); err != nil { return nil, err }
    if !out.Status { return nil, fmt.Errorf(out.Message) }
    return &out, nil
}