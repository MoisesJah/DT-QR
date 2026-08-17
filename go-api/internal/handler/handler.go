package handler

import (
	"github.com/gofiber/fiber/v2"

	"qr-api/internal/auth"
	"qr-api/internal/client"
	"qr-api/internal/config"
	"qr-api/internal/qr"
)

type Handler struct {
	cfg        config.Config
	issuer     *auth.TokenIssuer
	nodeClient *client.NodeClient
}

func New(cfg config.Config, issuer *auth.TokenIssuer, nodeClient *client.NodeClient) *Handler {
	return &Handler{cfg: cfg, issuer: issuer, nodeClient: nodeClient}
}

type tokenRequest struct {
	ClientID     string `json:"clientId"`
	ClientSecret string `json:"clientSecret"`
}

type tokenResponse struct {
	Token string `json:"token"`
}

func (h *Handler) IssueToken(c *fiber.Ctx) error {
	var req tokenRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}

	if req.ClientID != h.cfg.ClientID || req.ClientSecret != h.cfg.ClientSecret {
		return fiber.NewError(fiber.StatusUnauthorized, "invalid credentials")
	}

	token, err := h.issuer.Issue(req.ClientID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to issue token")
	}

	return c.JSON(tokenResponse{Token: token})
}

type qrRequest struct {
	Matrix [][]float64 `json:"matrix"`
}

type qrResponse struct {
	Q          [][]float64                   `json:"q"`
	R          [][]float64                   `json:"r"`
	Statistics *client.StatisticsResponse     `json:"statistics"`
}

func (h *Handler) DecomposeQR(c *fiber.Ctx) error {
	var req qrRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}

	result, err := qr.Decompose(req.Matrix)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	stats, err := h.nodeClient.ComputeStatistics(c.Get("Authorization"), map[string][][]float64{
		"q": result.Q,
		"r": result.R,
	})
	if err != nil {
		return fiber.NewError(fiber.StatusBadGateway, "statistics service unavailable: "+err.Error())
	}

	return c.JSON(qrResponse{Q: result.Q, R: result.R, Statistics: stats})
}
