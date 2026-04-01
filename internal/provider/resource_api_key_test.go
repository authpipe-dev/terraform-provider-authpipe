package provider_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccApiKeyResource_basic(t *testing.T) {
	testMockServer(t)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccApiKeyConfig("production", "production"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("authpipe_api_key.test", "id"),
					resource.TestCheckResourceAttr("authpipe_api_key.test", "name", "production"),
					resource.TestCheckResourceAttr("authpipe_api_key.test", "environment", "production"),
					resource.TestCheckResourceAttrSet("authpipe_api_key.test", "key"),
					resource.TestCheckResourceAttrSet("authpipe_api_key.test", "key_prefix"),
				),
			},
		},
	})
}

func TestAccApiKeyResource_recreateOnNameChange(t *testing.T) {
	testMockServer(t)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccApiKeyConfig("original", "production"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("authpipe_api_key.test", "name", "original"),
				),
			},
			{
				Config: testAccApiKeyConfig("renamed", "production"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("authpipe_api_key.test", "name", "renamed"),
				),
			},
		},
	})
}

func TestAccApiKeyResource_development(t *testing.T) {
	testMockServer(t)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccApiKeyConfig("dev-key", "development"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("authpipe_api_key.test", "environment", "development"),
				),
			},
		},
	})
}

func testAccApiKeyConfig(name, environment string) string {
	return `
resource "authpipe_api_key" "test" {
  name        = "` + name + `"
  environment = "` + environment + `"
}
`
}
