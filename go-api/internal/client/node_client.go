package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type StatisticsRequest struct {
	Matrices map[string][][]float64 `json:"matrices"`
}

type MatrixDiagonalInfo struct {
	Name       string `json:"name"`
	IsDiagonal bool   `json:"isDiagonal"`
}

type StatisticsResponse struct {
	Max         float64               `json:"max"`
	Min         float64               `json:"min"`
	Average     float64               `json:"average"`
	Sum         float64               `json:"sum"`
	Diagonal    []MatrixDiagonalInfo  `json:"diagonal"`
	AnyDiagonal bool                  `json:"anyDiagonal"`
}

type NodeClient struct {
	baseURL string
	http    *http.Client
}

func NewNodeClient(baseURL string) *NodeClient {
	return &NodeClient{
		baseURL: baseURL,
		http:    &http.Client{Timeout: 10 * time.Second},
	}
}

func (c *NodeClient) ComputeStatistics(authHeader string, matrices map[string][][]float64) (*StatisticsResponse, error) {
	payload, err := json.Marshal(StatisticsRequest{Matrices: matrices})
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest(http.MethodPost, c.baseURL+"/api/v1/statistics", bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", authHeader)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("statistics API returned status %d: %s", resp.StatusCode, string(body))
	}

	var result StatisticsResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	return &result, nil
}
