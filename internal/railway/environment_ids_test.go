package railway

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/flexstack/uuid"
)

func TestFetchAllEnvironmentIDs(t *testing.T) {
	t.Parallel()

	envID1, err := uuid.FromString("11111111-1111-1111-1111-111111111111")
	if err != nil {
		t.Fatalf("uuid.FromString() error = %v", err)
	}

	envID2, err := uuid.FromString("22222222-2222-2222-2222-222222222222")
	if err != nil {
		t.Fatalf("uuid.FromString() error = %v", err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("unexpected method: %s", r.Method)
		}

		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"projects": map[string]any{
					"edges": []any{
						map[string]any{
							"node": map[string]any{
								"environments": map[string]any{
									"edges": []any{
										map[string]any{"node": map[string]any{"id": envID1.String()}},
										map[string]any{"node": map[string]any{"id": envID2.String()}},
									},
								},
							},
						},
						map[string]any{
							"node": map[string]any{
								"environments": map[string]any{
									"edges": []any{
										map[string]any{"node": map[string]any{"id": envID1.String()}},
									},
								},
							},
						},
					},
				},
			},
		})
	}))
	t.Cleanup(server.Close)

	authToken, err := uuid.FromString("33333333-3333-3333-3333-333333333333")
	if err != nil {
		t.Fatalf("uuid.FromString() error = %v", err)
	}

	client, err := NewClient(&GraphQLClient{
		AuthToken: authToken,
		BaseURL:   server.URL,
	})
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	got, err := FetchAllEnvironmentIDs(context.Background(), client)
	if err != nil {
		t.Fatalf("FetchAllEnvironmentIDs() error = %v", err)
	}

	want := []uuid.UUID{envID1, envID2}
	if len(got) != len(want) {
		t.Fatalf("FetchAllEnvironmentIDs() len = %d, want %d", len(got), len(want))
	}

	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("FetchAllEnvironmentIDs()[%d] = %s, want %s", i, got[i], want[i])
		}
	}
}
