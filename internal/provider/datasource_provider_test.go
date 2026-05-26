package provider_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccProviderDataSource_basic(t *testing.T) {
	testMockServer(t)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `data "authpipe_provider" "test" { id = "github" }`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.authpipe_provider.test", "id", "github"),
					resource.TestCheckResourceAttr("data.authpipe_provider.test", "name", "GitHub"),
					resource.TestCheckResourceAttr("data.authpipe_provider.test", "category", "developer_tools"),
					resource.TestCheckResourceAttr("data.authpipe_provider.test", "verified", "true"),
					resource.TestCheckResourceAttr("data.authpipe_provider.test", "auth_user", "true"),
					resource.TestCheckResourceAttr("data.authpipe_provider.test", "auth_installation", "true"),
					resource.TestCheckResourceAttr("data.authpipe_provider.test", "auth_api_key", "false"),
				),
			},
		},
	})
}
