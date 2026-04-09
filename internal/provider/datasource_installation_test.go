package provider_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccInstallationDataSource_basic(t *testing.T) {
	testMockServer(t)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `data "authpipe_installation" "test" { id = "inst_test1" }`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.authpipe_installation.test", "id", "inst_test1"),
					resource.TestCheckResourceAttr("data.authpipe_installation.test", "provider_id", "github"),
					resource.TestCheckResourceAttr("data.authpipe_installation.test", "provider_installation_id", "12345"),
					resource.TestCheckResourceAttr("data.authpipe_installation.test", "status", "active"),
					resource.TestCheckResourceAttrSet("data.authpipe_installation.test", "installed_at"),
				),
			},
		},
	})
}
