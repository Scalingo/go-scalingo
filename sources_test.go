package scalingo

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSourcesCreateResponseJSON(t *testing.T) {
	var response SourcesCreateResponse
	err := json.Unmarshal([]byte(`{
		"source": {
			"id": "2a74bbe3-5da8-473c-b2f6-293d3b52d64d",
			"upload_url": "https://example.com/upload",
			"expired_at": "2026-12-23T12:10:00Z"
		}
	}`), &response)
	require.NoError(t, err)
	require.NotNil(t, response.Source)
	assert.Equal(t, "2a74bbe3-5da8-473c-b2f6-293d3b52d64d", response.Source.ID)
	assert.Equal(t, "https://example.com/upload", response.Source.UploadURL)
	require.NotNil(t, response.Source.ExpiredAt)
	assert.Equal(t, time.Date(2026, 12, 23, 12, 10, 0, 0, time.UTC), *response.Source.ExpiredAt)
}

func TestSourcesCreateResponseJSONIgnoresLegacyDownloadURL(t *testing.T) {
	var response SourcesCreateResponse
	err := json.Unmarshal([]byte(`{
		"source": {
			"id": "2a74bbe3-5da8-473c-b2f6-293d3b52d64d",
			"upload_url": "https://example.com/upload",
			"download_url": "https://example.com/download"
		}
	}`), &response)
	require.NoError(t, err)
	require.NotNil(t, response.Source)

	assert.Equal(t, &Source{
		ID:        "2a74bbe3-5da8-473c-b2f6-293d3b52d64d",
		UploadURL: "https://example.com/upload",
	}, response.Source)
}
