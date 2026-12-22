package scalingo

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDeploymentsCreateParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params DeploymentsCreateParams
		want   string
	}{
		{
			name:   "send only the source ID for an uploaded archive",
			params: DeploymentsCreateParams{SourceID: "2a74bbe3-5da8-473c-b2f6-293d3b52d64d"},
			want:   `{"deployment":{"git_ref":null,"source_id":"2a74bbe3-5da8-473c-b2f6-293d3b52d64d"}}`,
		},
		{
			name:   "send only the source URL for a remote archive",
			params: DeploymentsCreateParams{SourceURL: "https://example.com/archive.tgz"},
			want:   `{"deployment":{"git_ref":null,"source_url":"https://example.com/archive.tgz"}}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(map[string]any{"deployment": tt.params})
			require.NoError(t, err)
			assert.JSONEq(t, tt.want, string(got))
		})
	}
}
