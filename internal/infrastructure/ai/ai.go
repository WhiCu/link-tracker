package ai

import (
	"context"
	"fmt"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
	"github.com/firebase/genkit/go/plugins/ollama"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
)

func New(ctx context.Context, cfg config.AIConfig) (*genkit.Genkit, ai.Model, error) {
	if !cfg.Enable {
		return nil, nil, nil
	}

	ollamaPlugin := &ollama.Ollama{
		ServerAddress: cfg.ServerURL,
		Timeout:       cfg.TimeoutSec,
	}

	g := genkit.Init(ctx, genkit.WithPlugins(ollamaPlugin))

	model := ollamaPlugin.DefineModel(
		g,
		ollama.ModelDefinition{
			Name: cfg.Model,
			Type: "chat",
		},
		&ai.ModelOptions{
			Supports: &ai.ModelSupports{
				Multiturn:  true,
				SystemRole: true,
				Tools:      false,
				Media:      false,
			},
		},
	)

	if model == nil {
		return nil, nil, fmt.Errorf("failed to define ollama model %q", cfg.Model)
	}

	return g, model, nil
}
