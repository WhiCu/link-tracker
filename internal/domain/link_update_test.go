package domain_test

import (
	"encoding/json"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
)

func TestLinkUpdate_MarshalUnmarshal(t *testing.T) {
	testURL := url.URL{Scheme: "https", Host: "github.com"}

	original, err := domain.NewLink(1, testURL, []string{"tag1", "tag2"}, []string{"flag1"}, time.Time{})
	require.NoError(t, err)

	data, err := json.Marshal(original)
	require.NoError(t, err)

	var decoded domain.Link
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)

	assert.Equal(t, original, decoded)
}
