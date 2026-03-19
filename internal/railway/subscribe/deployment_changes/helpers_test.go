package deployment_changes

import (
	"testing"
	"time"

	"github.com/brody192/locomotive/internal/railway/gql/queries"
	"github.com/flexstack/uuid"
)

func TestFindSuccessfulDeploymentsIdsForWantedServiceIds(t *testing.T) {
	t.Parallel()

	deploymentID1, err := uuid.FromString("11111111-1111-1111-1111-111111111111")
	if err != nil {
		t.Fatalf("uuid.FromString() error = %v", err)
	}

	deploymentID2, err := uuid.FromString("22222222-2222-2222-2222-222222222222")
	if err != nil {
		t.Fatalf("uuid.FromString() error = %v", err)
	}

	deploymentID3, err := uuid.FromString("33333333-3333-3333-3333-333333333333")
	if err != nil {
		t.Fatalf("uuid.FromString() error = %v", err)
	}

	environment := &queries.EnvironmentData{}
	environment.Environment.Deployments.Edges = []struct {
		Node struct {
			ServiceID uuid.UUID `json:"serviceId"`
			ProjectID uuid.UUID `json:"projectId"`
			Status    string    `json:"status"`
			CreatedAt time.Time `json:"createdAt"`
			ID        uuid.UUID `json:"id"`
		} `json:"node"`
	}{
		{
			Node: struct {
				ServiceID uuid.UUID `json:"serviceId"`
				ProjectID uuid.UUID `json:"projectId"`
				Status    string    `json:"status"`
				CreatedAt time.Time `json:"createdAt"`
				ID        uuid.UUID `json:"id"`
			}{
				Status:    "SUCCESS",
				ID:        deploymentID1,
				CreatedAt: time.Unix(100, 0).UTC(),
			},
		},
		{
			Node: struct {
				ServiceID uuid.UUID `json:"serviceId"`
				ProjectID uuid.UUID `json:"projectId"`
				Status    string    `json:"status"`
				CreatedAt time.Time `json:"createdAt"`
				ID        uuid.UUID `json:"id"`
			}{
				Status:    "FAILED",
				ID:        deploymentID2,
				CreatedAt: time.Unix(200, 0).UTC(),
			},
		},
		{
			Node: struct {
				ServiceID uuid.UUID `json:"serviceId"`
				ProjectID uuid.UUID `json:"projectId"`
				Status    string    `json:"status"`
				CreatedAt time.Time `json:"createdAt"`
				ID        uuid.UUID `json:"id"`
			}{
				Status:    "SUCCESS",
				ID:        deploymentID3,
				CreatedAt: time.Unix(300, 0).UTC(),
			},
		},
	}

	got := findSuccessfulDeploymentsIdsForWantedServiceIds(environment)

	if len(got) != 2 {
		t.Fatalf("len(got) = %d, want 2", len(got))
	}

	if got[0].ID != deploymentID1 || got[1].ID != deploymentID3 {
		t.Fatalf("got deployment ids = %s, %s; want %s, %s", got[0].ID, got[1].ID, deploymentID1, deploymentID3)
	}
}
