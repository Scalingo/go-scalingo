package http

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewRequestFailedErrorSourceResponses(t *testing.T) {
	tests := []struct {
		name     string
		endpoint string
		status   int
		body     string
		want     string
	}{
		{
			name:   "report an expired source",
			status: http.StatusGone,
			body:   `{"error":"The source has expired. Create a new source and upload the archive again."}`,
			want:   "The source has expired. Create a new source and upload the archive again.",
		},
		{
			name:   "report a source quota error",
			status: http.StatusTooManyRequests,
			body:   `{"error":"You can create at most 10 sources per hour. Please contact Scalingo support if you need more."}`,
			want:   "429 Too Many Requests → You can create at most 10 sources per hour. Please contact Scalingo support if you need more.",
		},
		{
			name:     "report disabled source creation",
			endpoint: "/sources",
			status:   http.StatusServiceUnavailable,
			body:     `{"error":"Source creation is currently disabled."}`,
			want:     "Source creation is currently disabled.",
		},
		{
			name:     "report the 503 message for other endpoints",
			endpoint: "/apps",
			status:   http.StatusServiceUnavailable,
			body:     `{"error":"Service is temporarily unavailable."}`,
			want:     "Service is temporarily unavailable.",
		},
		{
			name:     "fall back for a non-JSON 503 response",
			endpoint: "/apps",
			status:   http.StatusServiceUnavailable,
			body:     `<html>Service unavailable</html>`,
			want:     "upstream provider returned an error, please retry later",
		},
		{
			name:   "keep the fallback for an oversized 410 error",
			status: http.StatusGone,
			body:   `{"error":"` + strings.Repeat("x", 5*1024) + `"}`,
			want:   "the requested resource is no longer available",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := &http.Response{StatusCode: tt.status, Body: io.NopCloser(strings.NewReader(tt.body))}
			err := NewRequestFailedError(t.Context(), response, &APIRequest{Method: http.MethodPost, Endpoint: tt.endpoint})
			var requestErr *RequestFailedError
			require.ErrorAs(t, err, &requestErr)
			require.Equal(t, tt.status, requestErr.Code)
			require.EqualError(t, err, tt.want)
		})
	}
}

func Test_IsOTPRequired(t *testing.T) {
	cases := map[string]struct {
		expectedValue bool
		givenError    error
	}{
		"returns OTP required when the ErrOTPRequired variable is passed": {
			givenError:    ErrOTPRequired,
			expectedValue: true,
		},
		"returns OTP required when a message 'OTP Required' is returned by API": {
			givenError:    requestFailedError("OTP Required"),
			expectedValue: true,
		},
		"returns false when API does not returns 'OPT Required'": {
			givenError:    requestFailedError("bad request"),
			expectedValue: false,
		},
		"returns false when an normal error is given": {
			givenError:    errors.New("bad request"),
			expectedValue: false,
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// When
			optRequired := IsOTPRequired(c.givenError)

			// Then
			require.Equal(t, c.expectedValue, optRequired)
		})
	}
}

func requestFailedError(message string) error {
	return &RequestFailedError{Message: message}
}
