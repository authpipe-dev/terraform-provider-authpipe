# terraform-provider-authpipe

Terraform provider for managing Authpipe resources as infrastructure-as-code.

## Usage

```hcl
terraform {
  required_providers {
    authpipe = {
      source = "mataki/authpipe"
    }
  }
}

provider "authpipe" {
  api_key = var.authpipe_api_key
}

# Workspaces are created externally — import by ID
resource "authpipe_workspace" "main" {
  id   = "ws_abc123"
  name = "My Workspace"
}

resource "authpipe_provider_config" "github" {
  provider_id       = "github"
  client_id         = var.github_client_id
  client_secret     = var.github_client_secret
  oauth_redirect_url = "https://myapp.com/auth/callback"
  attachment        = "user"
  scopes            = ["repo", "read:user"]
  enabled           = true
}

resource "authpipe_api_key" "production" {
  name = "production"
  role = "secret"
}

resource "authpipe_api_key" "frontend" {
  name = "frontend"
  role = "publishable"
}

resource "authpipe_webhook_config" "main" {
  webhook_url = "https://myapp.com/webhooks/authpipe"
}

resource "authpipe_custom_provider" "internal_api" {
  custom_provider_id = "my-internal-api"
  name               = "My Internal API"
  auth_api_key       = jsonencode({
    header_name = "X-API-Key"
  })
}

data "authpipe_provider" "slack" {
  id = "slack"
}

data "authpipe_installation" "example" {
  id = "inst_abc123"
}

data "authpipe_connection" "example" {
  id = "conn_abc123"
}
```

## Development

```bash
go build ./...    # Build provider
go vet ./...      # Run vet checks
go test ./...     # Run tests
```
