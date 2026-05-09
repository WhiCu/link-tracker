package main

import (
	"flag"
	"fmt"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/di"
	"go.uber.org/fx"
)

var (
	grpc  = flag.Bool("grpc", false, "")
	kafka = flag.Bool("kafka", false, "")
)

func main() {
	flag.Parse()
	var graph fx.DotGraph
	app := fx.New(
		di.ScrapperApp(*grpc, *kafka),
		fx.Populate(&graph),
	)
	fmt.Println("=== DOT GRAPH START ===")
	fmt.Println(string(graph))
	fmt.Println("=== DOT GRAPH END ===")
	app.Run()
}
