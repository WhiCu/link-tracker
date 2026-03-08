package main

import (
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/di"
	"go.uber.org/fx"
)

func main() {
	fx.New(di.ScrapperApp(true)).Run()
}
