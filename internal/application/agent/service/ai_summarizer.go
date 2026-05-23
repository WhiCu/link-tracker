package service

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
)

const (
	aiTemperature = 0.3
)

// AISummarizer использует Ollama через Genkit для суммаризации.
type AISummarizer struct {
	g         *genkit.Genkit
	model     ai.Model
	Threshold int
	prompt    string
	log       *slog.Logger
}

func NewAISummarizer(g *genkit.Genkit, model ai.Model, threshold int, log *slog.Logger) *AISummarizer {
	return &AISummarizer{
		g:         g,
		model:     model,
		Threshold: threshold,
		log:       log,
		prompt: fmt.Sprintf(`
You are a professional text summarizer. Your task is to summarize the provided update concisely in 2-3 sentences.

RULES (follow strictly):
- Output ONLY the summarized plain text.
- There may be several topics, you should briefly describe each one.
- Do not add any prefixes like "Summary:".
- Do not use markdown formatting (no bold, no italics).
- Preserve the core meaning and key facts from the original text.
- Respond in the same language as the input text.
- The summary must be concise and MUST NOT exceed approximately %d characters in length.
`, threshold),
	}
}

func (s *AISummarizer) Summarize(ctx context.Context, text string) string {
	if len(text) <= s.Threshold {
		s.log.Debug("AI summarization skipped", "text", text)
		return text
	}
	systemPrompt := ai.NewSystemMessage(ai.NewTextPart(s.prompt))

	userPrompt := ai.NewUserMessage(ai.NewTextPart(text))

	response, err := genkit.GenerateText(ctx, s.g,
		ai.WithModel(s.model),
		ai.WithMessages(systemPrompt, userPrompt),
		ai.WithConfig(&ai.GenerationCommonConfig{
			Temperature: aiTemperature,
		}),
	)
	if err != nil {
		s.log.Error("AI summarization failed", "error", err)
		return text[:s.Threshold] + "..."
	}

	s.log.Debug("AI summarization successful", "original_length", len(text), "summary_length", len(response))
	return response
}
