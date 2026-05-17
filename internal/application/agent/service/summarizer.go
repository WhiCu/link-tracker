package service

import "context"

type Summarizer interface {
	Summarize(ctx context.Context, text string) (string, error)
}

type StubSummarizer struct {
	Threshold int
}

func NewStubSummarizer(threshold int) *StubSummarizer {
	return &StubSummarizer{Threshold: threshold}
}

func (s *StubSummarizer) Summarize(_ context.Context, text string) (string, error) {
	return text[:s.Threshold] + "...", nil
}
