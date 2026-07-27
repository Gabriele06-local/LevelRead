package handlers

import (
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/levelread/backend/internal/groq"
	"github.com/levelread/backend/internal/kv"
	"github.com/levelread/backend/internal/ratelimit"
	"github.com/levelread/backend/internal/rss"
)

var validLevels = map[string]bool{
	"A1-A2": true, "B1": true, "B1-B2": true,
	"C1": true, "C1-C2": true, "C2": true,
}

var validLengths = map[string]bool{
	"short": true, "long": true,
}

type GenerateRequest struct {
	Level  string `json:"level"`
	Topic  string `json:"topic"`
	IsNews bool   `json:"isNews"`
	Length string `json:"length"`
}

type GenerateResponse struct {
	Title        string `json:"title"`
	Text         string `json:"text"`
	Level        string `json:"level"`
	Source       string `json:"source"`
	Fallback     bool   `json:"fallback,omitempty"`
	CefrVerified bool   `json:"cefrVerified"`
}

type Handler struct {
	rl     *ratelimit.RateLimiter
	groq   *groq.Client
	rss    *rss.Fetcher
}

func New(rl *ratelimit.RateLimiter, kvClient *kv.Client) *Handler {
	return &Handler{
		rl:   rl,
		groq: groq.New(),
		rss:  rss.NewFetcher(kvClient),
	}
}

func (h *Handler) Generate(c *fiber.Ctx) error {
	start := time.Now()

	var req GenerateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid_request_body"})
	}

	if !validLevels[req.Level] {
		return c.Status(400).JSON(fiber.Map{"error": "invalid_level"})
	}
	if !validLengths[req.Length] {
		return c.Status(400).JSON(fiber.Map{"error": "invalid_length"})
	}
	if len(req.Topic) > 200 {
		return c.Status(400).JSON(fiber.Map{"error": "topic_too_long"})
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

	var rssContext string
	var source string
	fallback := false

	if req.IsNews {
		items, err := h.rss.Fetch()
		if err != nil {
			slog.Warn("rss fetch failed, using generic topic", "error", err)
			fallback = true
		} else if len(items) > 0 {
			item := items[0]
			rssContext = item.Title + ". " + item.Description
			source = item.Link
		}
	}

	resp, err := h.groq.Generate(req.Level, req.Topic, req.Length, rssContext)
	if err != nil {
		slog.Error("groq generation failed", "error", err)
		return c.Status(502).JSON(fiber.Map{"error": "generation_failed"})
	}

	slog.Info("generate_request",
		"cefr_level", req.Level,
		"topic", req.Topic,
		"is_news", req.IsNews,
		"length", req.Length,
		"latency_ms", time.Since(start).Milliseconds(),
		"success", true,
	)

	return c.JSON(GenerateResponse{
		Title:        resp.Title,
		Text:         resp.Text,
		Level:        req.Level,
		Source:       source,
		Fallback:     fallback,
		CefrVerified: true,
	})
}
