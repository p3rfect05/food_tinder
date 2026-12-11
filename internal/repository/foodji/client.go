package foodji

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"

	"food_tinder/internal/dto"
)

const httpTimeout = 10 * time.Second

type Client struct {
	machineURL string
	httpClient *http.Client
}

func New(machineURL string) *Client {
	return &Client{
		machineURL: machineURL,
		httpClient: &http.Client{
			Timeout: httpTimeout,
		},
	}
}

type machineResponse struct {
	Status string `json:"status"`
	Data   struct {
		MachineProducts []struct {
			ID          uuid.UUID `json:"id"`
			Name        string    `json:"name"`
			Description string    `json:"description"`
		} `json:"machineProducts"`
	} `json:"data"`
}

func (c *Client) GetMachineProducts(ctx context.Context) ([]dto.Product, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.machineURL, nil)
	if err != nil {
		return nil, fmt.Errorf("GetMachineProducts create request | %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("GetMachineProducts do request | %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GetMachineProducts unexpected status code: %d", resp.StatusCode)
	}

	var payload machineResponse
	if err = json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("GetMachineProducts decode response | %w", err)
	}

	products := make([]dto.Product, 0, len(payload.Data.MachineProducts))
	for _, p := range payload.Data.MachineProducts {
		products = append(products, dto.Product{
			ID:          p.ID,
			Name:        p.Name,
			Description: p.Description,
		})
	}

	return products, nil
}
