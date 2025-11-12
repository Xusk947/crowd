package x402

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type FacilitatorClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewFacilitatorClient(baseURL string) *FacilitatorClient {
	return &FacilitatorClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *FacilitatorClient) Verify(ctx context.Context, proof *PaymentProof, resource string) (*FacilitatorVerifyResponse, error) {
	req := FacilitatorVerifyRequest{
		X402Version: proof.X402Version,
		Scheme:      proof.Scheme,
		Network:     proof.Network,
		Payload:     proof.Payload,
		Resource:    resource,
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal verify request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/verify", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create verify request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send verify request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read verify response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("facilitator verify failed with status %d: %s", resp.StatusCode, string(respBody))
	}

	var verifyResp FacilitatorVerifyResponse
	if err := json.Unmarshal(respBody, &verifyResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal verify response: %w", err)
	}

	return &verifyResp, nil
}

func (c *FacilitatorClient) Settle(ctx context.Context, proof *PaymentProof, resource string) (*FacilitatorSettleResponse, error) {
	req := FacilitatorSettleRequest{
		X402Version: proof.X402Version,
		Scheme:      proof.Scheme,
		Network:     proof.Network,
		Payload:     proof.Payload,
		Resource:    resource,
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal settle request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/settle", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create settle request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send settle request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read settle response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("facilitator settle failed with status %d: %s", resp.StatusCode, string(respBody))
	}

	var settleResp FacilitatorSettleResponse
	if err := json.Unmarshal(respBody, &settleResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal settle response: %w", err)
	}

	return &settleResp, nil
}

func (c *FacilitatorClient) GetSupportedNetworks(ctx context.Context) ([]string, error) {
	httpReq, err := http.NewRequestWithContext(ctx, "GET", c.baseURL+"/supported", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create supported request: %w", err)
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send supported request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read supported response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("facilitator supported failed with status %d: %s", resp.StatusCode, string(respBody))
	}

	var supportedResp struct {
		Networks []string `json:"networks"`
	}
	if err := json.Unmarshal(respBody, &supportedResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal supported response: %w", err)
	}

	return supportedResp.Networks, nil
}
