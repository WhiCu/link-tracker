package service

import "context"

type StubSummarizer struct {
	Threshold int
}

func NewStubSummarizer(threshold int) *StubSummarizer {
	return &StubSummarizer{Threshold: threshold}
}

func (s *StubSummarizer) Summarize(_ context.Context, text string) string {
	if len(text) <= s.Threshold {
		return text
	}
	return text[:s.Threshold] + "..."
}
