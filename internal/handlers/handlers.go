package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"time"
	"log/slog"
)

type EmailPayload struct {
	To      string `json:"to"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

type ImagePayload struct {
	ImageURL string `json:"image_url"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
}

type ReportPayload struct {
	ReportType string `json:"report_type"`
	DateRange  string `json:"date_range"`
}

func SendEmail(ctx context.Context, payload []byte) error {
	var p EmailPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return fmt.Errorf("invalid payload: %w", err)
	}

	slog.Info("sending email", "to", p.To, "subject", p.Subject)
	time.Sleep(time.Duration(1+rand.Intn(2)) * time.Second)

	if rand.Float32() < 0.1 {
		return fmt.Errorf("email service temporarily unavailable")
	}

	slog.Info("email sent", "to", p.To)
	return nil
}

func ResizeImage(ctx context.Context, payload []byte) error {
	var p ImagePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return fmt.Errorf("invalid payload: %w", err)
	}

	slog.Info("resizing image", "url", p.ImageURL, "width", p.Width, "height", p.Height)
	time.Sleep(time.Duration(2+rand.Intn(3)) * time.Second)

	if p.Width > 5000 || p.Height > 5000 {
		return fmt.Errorf("dimensions too large: %dx%d", p.Width, p.Height)
	}

	slog.Info("image resized", "url", p.ImageURL)
	return nil
}

func GenerateReport(ctx context.Context, payload []byte) error {
	var p ReportPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return fmt.Errorf("invalid payload: %w", err)
	}

	slog.Info("generating report", "type", p.ReportType, "range", p.DateRange)
	time.Sleep(time.Duration(3+rand.Intn(5)) * time.Second)

	if rand.Float32() < 0.15 {
		return fmt.Errorf("report generation failed: data source unavailable")
	}

	slog.Info("report generated", "type", p.ReportType)
	return nil
}