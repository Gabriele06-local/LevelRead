package handlers

import (
	"github.com/gofiber/fiber/v2"
)

type ExplainRequest struct {
	Text  string `json:"text"`
	Level string `json:"level"`
	Lang  string `json:"lang"`
}

type ExplainResponse struct {
	Explanation string `json:"explanation"`
	Translation string `json:"translation"`
}

func (h *Handler) Explain(c *fiber.Ctx) error {
	var req ExplainRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid_request_body"})
	}
	if req.Text == "" || len(req.Text) > 500 {
		return c.Status(400).JSON(fiber.Map{"error": "invalid_text"})
	}
	if req.Lang == "" {
		req.Lang = "it"
	}

	clientIP := c.IP()
	if forwarded := c.Get("X-Forwarded-For"); forwarded != "" {
		clientIP = forwarded
	}
	if !h.rl.Allow(clientIP) {
		return c.Status(429).JSON(fiber.Map{
			"error":            "rate_limited",
			"retryAfterSeconds": 1,
		})
	}

	resp, err := h.groq.Explain(req.Text, req.Level, req.Lang)
	if err != nil {
		return c.Status(502).JSON(fiber.Map{"error": "explanation_failed"})
	}

	return c.JSON(ExplainResponse{
		Explanation: resp.Explanation,
		Translation: resp.Translation,
	})
}
