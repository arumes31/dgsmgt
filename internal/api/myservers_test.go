package api

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"dgsmgt/internal/auth"
	"dgsmgt/internal/docker"
	"dgsmgt/internal/models"

	"github.com/docker/docker/api/types/container"
)

type listClient struct{ mockClient }

func (*listClient) ContainerList(context.Context, container.ListOptions) ([]container.Summary, error) {
	return []container.Summary{{ID: "aaaaaaaaaaaa1111", State: "running", Status: "Up 5 minutes", Image: "img"}}, nil
}

// The dashboard reads id, name, image, status and uptime from this endpoint.
func TestListMyServersJSONShape(t *testing.T) {
	a := newTestAPI(t)
	a.docker = docker.NewServiceWithClient(&listClient{})
	a.db.Create(&models.Server{Name: "alpha", ContainerID: "aaaaaaaaaaaa1111", Image: "img", ConfigJSON: `{"env":"secret"}`})
	a.db.Create(&models.Server{Name: "beta", ContainerID: "bbbbbbbbbbbb2222", Image: "img2"})

	w := httptest.NewRecorder()
	a.ListMyServersHandler(w, withClaims(httptest.NewRequest("GET", "/api/my-servers", nil), &auth.Claims{UserID: 1, IsAdmin: true}))

	var resp struct{ Data []map[string]any }
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Data) != 2 {
		t.Fatalf("want 2 servers, got %s", w.Body.String())
	}
	got := resp.Data[0]
	if got["id"] != "aaaaaaaaaaaa1111" || got["name"] != "alpha" || got["image"] != "img" || got["status"] != "Up 5 minutes" || got["uptime"] != "Up 5 minutes" {
		t.Fatalf("unexpected shape: %v", got)
	}
	if _, leaked := got["ConfigJSON"]; leaked {
		t.Fatal("config must not be sent")
	}
	if resp.Data[1]["status"] != "missing" || resp.Data[1]["uptime"] != "" {
		t.Fatalf("container without a match: %v", resp.Data[1])
	}
}
