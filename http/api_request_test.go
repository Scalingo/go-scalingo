package http

import (
	"context"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"
)

type timeoutTransport struct{}

func (timeoutTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, context.DeadlineExceeded
}

func TestDoRequestPreservesTransportError(t *testing.T) {
	client := NewClient(ClientConfig{Endpoint: "https://api.example.com"})
	client.HTTPClient().Transport = timeoutTransport{}

	err := client.DoRequest(t.Context(), &APIRequest{Endpoint: "/apps"}, nil)
	require.ErrorIs(t, err, context.DeadlineExceeded)

	var urlErr *url.Error
	require.ErrorAs(t, err, &urlErr)
	require.EqualError(t, err, "query api.example.com: "+urlErr.Error())
}
