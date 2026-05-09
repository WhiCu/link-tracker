package transport

import (
	"net/http"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
)

func NewClient(cfg config.ClientConfig) (*http.Client, error) {
	return &http.Client{
		Timeout:   cfg.Timeout,
		Transport: newResilientTransport(cfg, nil),
	}, nil
}
