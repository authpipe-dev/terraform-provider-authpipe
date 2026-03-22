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

resource "authpipe_provider_config" "github" {
  provider_id  = "github"
  client_id    = var.github_client_id
  callback_url = "https://myapp.com/auth/callback"
  enabled      = true
}

resource "authpipe_api_key" "production" {
  name        = "production"
  environment = "production"
}
```

## Development

```bash
make build      # Build provider binary
make test       # Run unit tests
make install    # Install to local Terraform plugins
```
