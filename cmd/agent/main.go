package main

import (
	"fmt"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/di"
	"go.uber.org/fx"
)

func main() {
	var graph fx.DotGraph
	app := fx.New(
		di.AgentApp(),
		fx.Populate(&graph),
	)
	fmt.Println("=== DOT GRAPH START ===")
	fmt.Println(string(graph))
	fmt.Println("=== DOT GRAPH END ===")
	app.Run()
}
