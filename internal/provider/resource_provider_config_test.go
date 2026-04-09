package provider_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccProviderConfigResource_basic(t *testing.T) {
	testMockServer(t)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccProviderConfigConfig("github", "gh_client_123", "https://myapp.com/callback", "user"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("authpipe_provider_config.test", "id"),
					resource.TestCheckResourceAttr("authpipe_provider_config.test", "provider_id", "github"),
					resource.TestCheckResourceAttr("authpipe_provider_config.test", "client_id", "gh_client_123"),
					resource.TestCheckResourceAttr("authpipe_provider_config.test", "oauth_redirect_url", "https://myapp.com/callback"),
					resource.TestCheckResourceAttr("authpipe_provider_config.test", "attachment", "user"),
					resource.TestCheckResourceAttr("authpipe_provider_config.test", "enabled", "true"),
					resource.TestCheckResourceAttrSet("authpipe_provider_config.test", "created_at"),
				),
			},
		},
	})
}

func TestAccProviderConfigResource_update(t *testing.T) {
	testMockServer(t)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccProviderConfigConfig("github", "gh_client_123", "https://myapp.com/callback", "user"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("authpipe_provider_config.test", "client_id", "gh_client_123"),
				),
			},
			{
				Config: testAccProviderConfigConfig("github", "gh_client_456", "https://myapp.com/callback/v2", "user"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("authpipe_provider_config.test", "client_id", "gh_client_456"),
					resource.TestCheckResourceAttr("authpipe_provider_config.test", "oauth_redirect_url", "https://myapp.com/callback/v2"),
				),
			},
		},
	})
}

func testAccProviderConfigConfig(providerID, clientID, redirectURL, attachment string) string {
	return `
resource "authpipe_provider_config" "test" {
  provider_id        = "` + providerID + `"
  client_id          = "` + clientID + `"
  client_secret      = "test_secret_value"
  oauth_redirect_url = "` + redirectURL + `"
  attachment         = "` + attachment + `"
  enabled            = true
}
`
}
