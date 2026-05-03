package domain_test

import (
	"encoding/json"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
)

func TestLinkUpdate_MarshalUnmarshal(t *testing.T) {
	testURL := url.URL{Scheme: "https", Host: "github.com"}

	original, err := domain.NewLinkUpdate(1, testURL, "update 1", []int64{123})
	require.NoError(t, err)

	data, err := json.Marshal(original)
	require.NoError(t, err)

	var decoded domain.LinkUpdate
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)

	assert.Equal(t, original, decoded)
}
