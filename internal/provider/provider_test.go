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
	customProviders map[string]map[string]interface{}
	webhookConfig   map[string]interface{}
	nextID          int
}

func newMockAPI() *mockAPI {
	return &mockAPI{
		workspaces:      make(map[string]map[string]interface{}),
		providerConfigs: make(map[string]map[string]interface{}),
		apiKeys:         make(map[string]map[string]interface{}),
		providers: map[string]map[string]interface{}{
			"github": {
				"id": "github", "name": "GitHub", "category": "developer_tools",
				"logo": "https://authpipe.dev/logos/github.svg", "verified": true,
				"description": "GitHub OAuth provider", "auth_user": true,
				"auth_installation": true, "auth_api_key": false,
				"tags": []interface{}{"developer_tools", "git"},
			},
			"slack": {
				"id": "slack", "name": "Slack", "category": "communication",
				"logo": "https://authpipe.dev/logos/slack.svg", "verified": true,
				"description": "Slack OAuth provider", "auth_user": true,
				"auth_installation": true, "auth_api_key": false,
				"tags": []interface{}{"communication"},
			},
		},
		installations: map[string]map[string]interface{}{
			"inst_test1": {
				"id": "inst_test1", "provider_id": "github",
				"provider_installation_id": "12345", "status": "active",
				"installed_at": "2026-03-22T00:00:00Z",
			},
		},
		connections: map[string]map[string]interface{}{
			"conn_test1": {
				"id": "conn_test1", "provider_config_id": "pc_1",
				"tenant_id": "tenant_1", "attachment": "user",
				"external_user_id": "user_1", "status": "active",
				"credential_type": "oauth_token",
				"connected_at": "2026-03-22T00:00:00Z",
			},
		},
		customProviders: make(map[string]map[string]interface{}),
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
			"id":                 id,
			"provider_id":       body["provider_id"],
			"client_id":         body["client_id"],
			"oauth_redirect_url": body["oauth_redirect_url"],
			"attachment":         body["attachment"],
			"enabled":            body["enabled"],
			"created_at":        "2026-03-22T00:00:00Z",
		}
		if scopes, ok := body["scopes"]; ok {
			pc["scopes"] = scopes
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
				if k != "client_secret" && k != "signing_key" {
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
		ak := map[string]interface{}{
			"id":         id,
			"name":       body["name"],
			"role":       body["role"],
			"created_at": "2026-03-22T00:00:00Z",
		}
		m.apiKeys[id] = ak
		w.WriteHeader(201)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":  id,
			"key": "ap_" + body["role"][:3] + "_secret_test_key",
		})

	case r.Method == http.MethodGet && path == "/api/api-keys":
		keys := make([]map[string]interface{}, 0, len(m.apiKeys))
		for _, ak := range m.apiKeys {
			keys = append(keys, ak)
		}
		json.NewEncoder(w).Encode(keys)

	case r.Method == http.MethodDelete && strings.HasPrefix(path, "/api/api-keys/"):
		id := path[len("/api/api-keys/"):]
		delete(m.apiKeys, id)
		w.WriteHeader(204)

	// Providers catalog
	case r.Method == http.MethodGet && strings.HasPrefix(path, "/api/providers/"):
		slug := path[len("/api/providers/"):]
		if p, ok := m.providers[slug]; ok {
			json.NewEncoder(w).Encode(p)
		} else {
			w.WriteHeader(404)
			json.NewEncoder(w).Encode(map[string]string{"error": "not found"})
		}

	// Installations
	case r.Method == http.MethodGet && strings.HasPrefix(path, "/api/installations/"):
		id := path[len("/api/installations/"):]
		if inst, ok := m.installations[id]; ok {
			json.NewEncoder(w).Encode(inst)
		} else {
			w.WriteHeader(404)
			json.NewEncoder(w).Encode(map[string]string{"error": "not found"})
		}

	// Connections
	case r.Method == http.MethodGet && strings.HasPrefix(path, "/api/connections/"):
		id := path[len("/api/connections/"):]
		if conn, ok := m.connections[id]; ok {
			json.NewEncoder(w).Encode(conn)
		} else {
			w.WriteHeader(404)
			json.NewEncoder(w).Encode(map[string]string{"error": "not found"})
		}

	// Custom Providers
	case r.Method == http.MethodPost && path == "/api/custom-providers":
		var body map[string]interface{}
		json.NewDecoder(r.Body).Decode(&body)
		id := body["id"].(string)
		cp := map[string]interface{}{
			"id":         id,
			"name":       body["name"],
			"created_at": "2026-03-22T00:00:00Z",
		}
		for _, k := range []string{"auth_user", "auth_installation", "auth_api_key", "health_check"} {
			if v, ok := body[k]; ok {
				cp[k] = v
			}
		}
		m.customProviders[id] = cp
		w.WriteHeader(201)
		json.NewEncoder(w).Encode(cp)

	case r.Method == http.MethodGet && strings.HasPrefix(path, "/api/custom-providers/"):
		id := path[len("/api/custom-providers/"):]
		if cp, ok := m.customProviders[id]; ok {
			json.NewEncoder(w).Encode(cp)
		} else {
			w.WriteHeader(404)
			json.NewEncoder(w).Encode(map[string]string{"error": "not found"})
		}

	case r.Method == http.MethodPatch && strings.HasPrefix(path, "/api/custom-providers/"):
		id := path[len("/api/custom-providers/"):]
		if cp, ok := m.customProviders[id]; ok {
			var body map[string]interface{}
			json.NewDecoder(r.Body).Decode(&body)
			for k, v := range body {
				cp[k] = v
			}
			json.NewEncoder(w).Encode(cp)
		} else {
			w.WriteHeader(404)
			json.NewEncoder(w).Encode(map[string]string{"error": "not found"})
		}

	case r.Method == http.MethodDelete && strings.HasPrefix(path, "/api/custom-providers/"):
		id := path[len("/api/custom-providers/"):]
		delete(m.customProviders, id)
		w.WriteHeader(204)

	// Webhook Config
	case r.Method == http.MethodPost && path == "/api/webhook-config":
		var body map[string]string
		json.NewDecoder(r.Body).Decode(&body)
		m.webhookConfig = map[string]interface{}{
			"webhook_url":  body["webhook_url"],
			"has_secret_1": true,
			"has_secret_2": false,
		}
		w.WriteHeader(201)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"webhook_url": body["webhook_url"],
			"secret":      "whsec_test_secret_value",
		})

	case r.Method == http.MethodGet && path == "/api/webhook-config":
		if m.webhookConfig != nil {
			json.NewEncoder(w).Encode(m.webhookConfig)
		} else {
			w.WriteHeader(404)
			json.NewEncoder(w).Encode(map[string]string{"error": "not found"})
		}

	case r.Method == http.MethodDelete && path == "/api/webhook-config":
		m.webhookConfig = nil
		w.WriteHeader(204)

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

// testMockServerWithWorkspace starts a mock server with a pre-seeded workspace.
func testMockServerWithWorkspace(t *testing.T, id, name string) *httptest.Server {
	t.Helper()
	mock := newMockAPI()
	mock.workspaces[id] = map[string]interface{}{
		"id": id, "name": name, "tier": "free", "created_at": "2026-03-22T00:00:00Z",
	}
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
