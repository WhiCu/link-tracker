package main

import (
	"flag"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/di"
	"go.uber.org/fx"
)

var (
	grpc  = flag.Bool("grpc", false, "")
	kafka = flag.Bool("kafka", false, "")
)

func main() {
	flag.Parse()
	fx.New(di.ScrapperApp(*grpc, *kafka)).Run()
}
