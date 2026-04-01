package provider_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/authpipe-dev/terraform-provider-authpipe/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

var testAccProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"authpipe": providerserver.NewProtocol6WithError(provider.New("test")()),
}

// mockAPI is a lightweight mock Authpipe API server for acceptance tests.
// It stores resources in memory so the full Terraform CRUD lifecycle works.
type mockAPI struct {
	mu              sync.Mutex
	workspaces      map[string]map[string]interface{}
	providerConfigs map[string]map[string]interface{}
	apiKeys         map[string]map[string]interface{}
	providers       map[string]map[string]interface{}
	installations   map[string]map[string]interface{}
	connections     map[string]map[string]interface{}
	nextID          int
}

func newMockAPI() *mockAPI {
	return &mockAPI{
		workspaces:      make(map[string]map[string]interface{}),
		providerConfigs: make(map[string]map[string]interface{}),
		apiKeys:         make(map[string]map[string]interface{}),
		providers: map[string]map[string]interface{}{
			"github": {"id": "github", "name": "GitHub", "category": "developer_tools"},
			"slack":  {"id": "slack", "name": "Slack", "category": "communication"},
		},
		installations: map[string]map[string]interface{}{
			"inst_test1": {"id": "inst_test1", "provider_id": "github", "provider_installation_id": "12345", "status": "active"},
		},
		connections: map[string]map[string]interface{}{
			"conn_test1": {"id": "conn_test1", "provider_id": "github", "external_user_id": "user_1", "status": "active", "credential_type": "oauth_token"},
		},
	}
}

func (m *mockAPI) genID(prefix string) string {
	m.nextID++
	return fmt.Sprintf("%s_%d", prefix, m.nextID)
}

func (m *mockAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	m.mu.Lock()
	defer m.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")

	path := r.URL.Path

	switch {
	// Workspaces
	case r.Method == http.MethodPost && path == "/api/workspaces":
		var body map[string]string
		json.NewDecoder(r.Body).Decode(&body)
		id := m.genID("ws")
		ws := map[string]interface{}{"id": id, "name": body["name"], "created_at": "2026-03-22T00:00:00Z"}
		m.workspaces[id] = ws
		w.WriteHeader(201)
		json.NewEncoder(w).Encode(ws)

	case r.Method == http.MethodGet && strings.HasPrefix(path, "/api/workspaces/"):
		id := path[len("/api/workspaces/"):]
		if ws, ok := m.workspaces[id]; ok {
			json.NewEncoder(w).Encode(ws)
		} else {
			w.WriteHeader(404)
			json.NewEncoder(w).Encode(map[string]string{"error": "not found"})
		}

	case r.Method == http.MethodPatch && strings.HasPrefix(path, "/api/workspaces/"):
		id := path[len("/api/workspaces/"):]
		if ws, ok := m.workspaces[id]; ok {
			var body map[string]string
			json.NewDecoder(r.Body).Decode(&body)
			if name, ok := body["name"]; ok {
				ws["name"] = name
			}
			json.NewEncoder(w).Encode(ws)
		} else {
			w.WriteHeader(404)
			json.NewEncoder(w).Encode(map[string]string{"error": "not found"})
		}

	case r.Method == http.MethodDelete && strings.HasPrefix(path, "/api/workspaces/"):
		id := path[len("/api/workspaces/"):]
		delete(m.workspaces, id)
		w.WriteHeader(204)

	// Provider Configs
	case r.Method == http.MethodPost && path == "/api/provider-configs":
		var body map[string]interface{}
		json.NewDecoder(r.Body).Decode(&body)
		id := m.genID("pc")
		pc := map[string]interface{}{
			"id":           id,
			"provider_id":  body["provider_id"],
			"client_id":    body["client_id"],
			"callback_url": body["callback_url"],
			"enabled":      body["enabled"],
			"created_at":   "2026-03-22T00:00:00Z",
		}
		m.providerConfigs[id] = pc
		w.WriteHeader(201)
		json.NewEncoder(w).Encode(pc)

	case r.Method == http.MethodGet && strings.HasPrefix(path, "/api/provider-configs/"):
		id := path[len("/api/provider-configs/"):]
		if pc, ok := m.providerConfigs[id]; ok {
			json.NewEncoder(w).Encode(pc)
		} else {
			w.WriteHeader(404)
			json.NewEncoder(w).Encode(map[string]string{"error": "not found"})
		}

	case r.Method == http.MethodPatch && strings.HasPrefix(path, "/api/provider-configs/"):
		id := path[len("/api/provider-configs/"):]
		if pc, ok := m.providerConfigs[id]; ok {
			var body map[string]interface{}
			json.NewDecoder(r.Body).Decode(&body)
			for k, v := range body {
				if k != "client_secret" {
					pc[k] = v
				}
			}
			json.NewEncoder(w).Encode(pc)
		} else {
			w.WriteHeader(404)
			json.NewEncoder(w).Encode(map[string]string{"error": "not found"})
		}

	case r.Method == http.MethodDelete && strings.HasPrefix(path, "/api/provider-configs/"):
		id := path[len("/api/provider-configs/"):]
		delete(m.providerConfigs, id)
		w.WriteHeader(204)

	// API Keys
	case r.Method == http.MethodPost && path == "/api/api-keys":
		var body map[string]string
		json.NewDecoder(r.Body).Decode(&body)
		id := m.genID("key")
		prefix := "ap_" + body["environment"][:4] + "_"
		ak := map[string]interface{}{
			"id":          id,
			"name":        body["name"],
			"key_prefix":  prefix,
			"environment": body["environment"],
			"created_at":  "2026-03-22T00:00:00Z",
		}
		m.apiKeys[id] = ak
		w.WriteHeader(201)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":         id,
			"key":        prefix + "secret_test_key",
			"key_prefix": prefix,
		})

	case r.Method == http.MethodGet && strings.HasPrefix(path, "/api/api-keys/"):
		id := path[len("/api/api-keys/"):]
		if ak, ok := m.apiKeys[id]; ok {
			json.NewEncoder(w).Encode(ak)
		} else {
			w.WriteHeader(404)
			json.NewEncoder(w).Encode(map[string]string{"error": "not found"})
		}

	case r.Method == http.MethodDelete && strings.HasPrefix(path, "/api/api-keys/"):
		id := path[len("/api/api-keys/"):]
		delete(m.apiKeys, id)
		w.WriteHeader(204)

	// Providers catalog
	case r.Method == http.MethodGet && strings.HasPrefix(path, "/providers/"):
		slug := path[len("/providers/"):]
		if p, ok := m.providers[slug]; ok {
			json.NewEncoder(w).Encode(p)
		} else {
			w.WriteHeader(404)
			json.NewEncoder(w).Encode(map[string]string{"error": "not found"})
		}

	// Installations
	case r.Method == http.MethodGet && strings.HasPrefix(path, "/installations/"):
		id := path[len("/installations/"):]
		if inst, ok := m.installations[id]; ok {
			json.NewEncoder(w).Encode(inst)
		} else {
			w.WriteHeader(404)
			json.NewEncoder(w).Encode(map[string]string{"error": "not found"})
		}

	// Connections
	case r.Method == http.MethodGet && strings.HasPrefix(path, "/connections/"):
		id := path[len("/connections/"):]
		if conn, ok := m.connections[id]; ok {
			json.NewEncoder(w).Encode(conn)
		} else {
			w.WriteHeader(404)
			json.NewEncoder(w).Encode(map[string]string{"error": "not found"})
		}

	default:
		w.WriteHeader(404)
		json.NewEncoder(w).Encode(map[string]string{"error": "not found"})
	}
}

// testMockServer starts a mock API server and sets env vars for the provider.
func testMockServer(t *testing.T) *httptest.Server {
	t.Helper()
	mock := newMockAPI()
	srv := httptest.NewServer(mock)
	t.Cleanup(srv.Close)
	t.Setenv("AUTHPIPE_API_KEY", "test_key")
	t.Setenv("AUTHPIPE_BASE_URL", srv.URL)
	return srv
}

func testAccPreCheck(t *testing.T) {
	if os.Getenv("AUTHPIPE_API_KEY") == "" {
		t.Fatal("AUTHPIPE_API_KEY must be set for acceptance tests")
	}
}
