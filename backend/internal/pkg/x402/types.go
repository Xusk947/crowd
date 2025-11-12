package x402

import (
	"encoding/json"
	"time"
)

const (
	Version      = 1
	SchemeExact  = "exact"
	HeaderName   = "X-PAYMENT"
	StatusCode   = 402
	ErrorMessage = "X-PAYMENT header is required"
)

type PaymentRequirements struct {
	X402Version int              `json:"x402Version"`
	Error       string           `json:"error"`
	Accepts     []PaymentAccepts `json:"accepts"`
}

type PaymentAccepts struct {
	Scheme             string                 `json:"scheme"`
	Network            string                 `json:"network"`
	MaxAmountRequired  string                 `json:"maxAmountRequired"`
	Asset              string                 `json:"asset"`
	PayTo              string                 `json:"payTo"`
	Resource           string                 `json:"resource"`
	Description        string                 `json:"description"`
	MIMEType           string                 `json:"mimeType,omitempty"`
	OutputSchema       map[string]interface{} `json:"outputSchema,omitempty"`
	MaxTimeoutSeconds  int                    `json:"maxTimeoutSeconds"`
	Extra              map[string]interface{} `json:"extra,omitempty"`
}

type PaymentProof struct {
	X402Version int                    `json:"x402Version"`
	Scheme      string                 `json:"scheme"`
	Network     string                 `json:"network"`
	Payload     map[string]interface{} `json:"payload"`
}

type SolanaPaymentPayload struct {
	Transaction string `json:"transaction"`
}

type SettlementResponse struct {
	Status            string    `json:"status"`
	TransactionHash   string    `json:"transactionHash,omitempty"`
	SettledAt         time.Time `json:"settledAt,omitempty"`
	Error             string    `json:"error,omitempty"`
}

type FacilitatorVerifyRequest struct {
	X402Version int                    `json:"x402Version"`
	Scheme      string                 `json:"scheme"`
	Network     string                 `json:"network"`
	Payload     map[string]interface{} `json:"payload"`
	Resource    string                 `json:"resource"`
}

type FacilitatorVerifyResponse struct {
	Valid   bool   `json:"valid"`
	Error   string `json:"error,omitempty"`
	Message string `json:"message,omitempty"`
}

type FacilitatorSettleRequest struct {
	X402Version int                    `json:"x402Version"`
	Scheme      string                 `json:"scheme"`
	Network     string                 `json:"network"`
	Payload     map[string]interface{} `json:"payload"`
	Resource    string                 `json:"resource"`
}

type FacilitatorSettleResponse struct {
	Status          string `json:"status"`
	TransactionHash string `json:"transactionHash,omitempty"`
	Error           string `json:"error,omitempty"`
}

func ParsePaymentProof(headerValue string) (*PaymentProof, error) {
	var proof PaymentProof
	if err := json.Unmarshal([]byte(headerValue), &proof); err != nil {
		return nil, err
	}
	return &proof, nil
}

func (p *PaymentRequirements) ToJSON() ([]byte, error) {
	return json.Marshal(p)
}

func NewPaymentRequirements(network, amount, asset, payTo, resource, description string, timeoutSeconds int) *PaymentRequirements {
	return &PaymentRequirements{
		X402Version: Version,
		Error:       ErrorMessage,
		Accepts: []PaymentAccepts{
			{
				Scheme:            SchemeExact,
				Network:           network,
				MaxAmountRequired: amount,
				Asset:             asset,
				PayTo:             payTo,
				Resource:          resource,
				Description:       description,
				MaxTimeoutSeconds: timeoutSeconds,
				Extra:             make(map[string]interface{}),
			},
		},
	}
}
