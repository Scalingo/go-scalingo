package scalingo

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCollaboratorsClient_CollaboratorAdd(t *testing.T) {
	tests := map[string]struct {
		params         CollaboratorAddParams
		expectedParams string
		response       json.RawMessage
		expected       Collaborator
	}{
		"it should add an organization member by user ID": {
			params:         CollaboratorAddParams{UserID: "usr-1", IsLimited: true},
			expectedParams: `{"collaborator":{"email":"","user_id":"usr-1","is_limited":true}}`,
			response:       json.RawMessage(`{"collaborator":{"id":"col-1","app_id":"app-1","email":"alice@example.com","username":"alice","status":"accepted","user_id":"usr-1","is_limited":true}}`),
			expected: Collaborator{
				ID: "col-1", AppID: "app-1", Email: "alice@example.com", Username: "alice",
				Status: CollaboratorStatusAccepted, UserID: "usr-1", IsLimited: true,
			},
		},
		"it should invite by email without sending any user ID": {
			params:         CollaboratorAddParams{Email: "bob@example.com"},
			expectedParams: `{"collaborator":{"email":"bob@example.com","is_limited":false}}`,
			response:       json.RawMessage(`{"collaborator":{"id":"col-2","app_id":"app-1","email":"bob@example.com","username":"n/a","status":"pending","is_limited":false}}`),
			expected: Collaborator{
				ID: "col-2", AppID: "app-1", Email: "bob@example.com", Username: "n/a",
				Status: CollaboratorStatusPending,
			},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			client, cleanup := newTestClient(t, appsTestRequest{
				expectedEndpoint: "/v1/apps/my-app/collaborators",
				expectedMethod:   http.MethodPost,
				expectedParams:   test.expectedParams,
				response:         test.response,
				responseStatus:   http.StatusCreated,
			})
			defer cleanup()

			collaborator, err := client.CollaboratorAdd(t.Context(), "my-app", test.params)
			require.NoError(t, err)
			assert.Equal(t, test.expected, collaborator)
		})
	}
}

func TestCollaboratorsClient_CollaboratorCandidatesList(t *testing.T) {
	client, cleanup := newTestClient(t, appsTestRequest{
		expectedEndpoint: "/v1/apps/my-app/collaborators/candidates",
		expectedMethod:   http.MethodGet,
		response:         json.RawMessage(`{"candidates":[{"id":"usr-1","username":"alice","email":"alice@example.com"},{"id":"usr-2","username":"bob","email":"bob@example.com"}]}`),
		responseStatus:   http.StatusOK,
	})
	defer cleanup()

	candidates, err := client.CollaboratorCandidatesList(t.Context(), "my-app")
	require.NoError(t, err)
	assert.Equal(t, []CollaboratorCandidate{
		{ID: "usr-1", Username: "alice", Email: "alice@example.com"},
		{ID: "usr-2", Username: "bob", Email: "bob@example.com"},
	}, candidates)
}
