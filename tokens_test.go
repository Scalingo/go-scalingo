package scalingo

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTokensClient_TokenDelete(t *testing.T) {
	tests := map[string]struct {
		responseStatus int
		expectedError  string
	}{
		"it should delete the token": {
			responseStatus: http.StatusNoContent,
		},
		"it should return an error if the token does not exist": {
			responseStatus: http.StatusNotFound,
			expectedError:  "delete token",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			ctx := t.Context()

			authServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodDelete, r.Method)
				assert.Equal(t, "/v1/tokens/token-id", r.URL.Path)
				w.WriteHeader(test.responseStatus)
			}))
			defer authServer.Close()

			client, err := New(ctx, ClientConfig{
				AuthEndpoint:         authServer.URL,
				StaticTokenGenerator: NewStaticTokenGenerator("static-token"),
			})
			require.NoError(t, err)

			err = client.TokenDelete(ctx, "token-id")
			if test.expectedError != "" {
				require.ErrorContains(t, err, test.expectedError)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestTokensClient_TokenRevoke(t *testing.T) {
	tests := map[string]struct {
		responseStatus int
		expectedError  string
	}{
		"it should revoke the token": {
			responseStatus: http.StatusNoContent,
		},
		"it should return an error if the token is not active or not owned": {
			responseStatus: http.StatusNotFound,
			expectedError:  "revoke token",
		},
		"it should return an error if the user is not authenticated": {
			responseStatus: http.StatusUnauthorized,
			expectedError:  "revoke token",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			ctx := t.Context()

			authServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodPatch, r.Method)
				assert.Equal(t, "/v1/tokens/token-id/revoke", r.URL.Path)
				w.WriteHeader(test.responseStatus)
			}))
			defer authServer.Close()

			client, err := New(ctx, ClientConfig{
				AuthEndpoint:         authServer.URL,
				StaticTokenGenerator: NewStaticTokenGenerator("static-token"),
			})
			require.NoError(t, err)

			err = client.TokenRevoke(ctx, "token-id")
			if test.expectedError != "" {
				require.ErrorContains(t, err, test.expectedError)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestToken_UnmarshalJSON_RevokedAt(t *testing.T) {
	revokedAt := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)

	tests := map[string]struct {
		json              string
		expectedRevokedAt *time.Time
	}{
		"it should parse the revocation date": {
			json:              `{"id": "token-id", "revoked_at": "2026-12-18T10:00:00Z"}`,
			expectedRevokedAt: &revokedAt,
		},
		"it should leave the revocation date nil when absent": {
			json: `{"id": "token-id"}`,
		},
		"it should leave the revocation date nil when null": {
			json: `{"id": "token-id", "revoked_at": null}`,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			var token Token
			err := json.Unmarshal([]byte(test.json), &token)
			require.NoError(t, err)

			if test.expectedRevokedAt == nil {
				assert.Nil(t, token.RevokedAt)
			} else {
				require.NotNil(t, token.RevokedAt)
				assert.True(t, test.expectedRevokedAt.Equal(*token.RevokedAt))
			}
		})
	}
}
