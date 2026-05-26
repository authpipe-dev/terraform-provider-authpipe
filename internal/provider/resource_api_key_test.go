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
				Config: testAccApiKeyConfig("production", "secret"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("authpipe_api_key.test", "id"),
					resource.TestCheckResourceAttr("authpipe_api_key.test", "name", "production"),
					resource.TestCheckResourceAttr("authpipe_api_key.test", "role", "secret"),
					resource.TestCheckResourceAttrSet("authpipe_api_key.test", "key"),
					resource.TestCheckResourceAttrSet("authpipe_api_key.test", "created_at"),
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
				Config: testAccApiKeyConfig("original", "secret"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("authpipe_api_key.test", "name", "original"),
				),
			},
			{
				Config: testAccApiKeyConfig("renamed", "secret"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("authpipe_api_key.test", "name", "renamed"),
				),
			},
		},
	})
}

func TestAccApiKeyResource_publishable(t *testing.T) {
	testMockServer(t)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccApiKeyConfig("frontend", "publishable"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("authpipe_api_key.test", "role", "publishable"),
				),
			},
		},
	})
}

func testAccApiKeyConfig(name, role string) string {
	return `
resource "authpipe_api_key" "test" {
  name = "` + name + `"
  role = "` + role + `"
}
`
}
