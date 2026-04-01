package provider_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccWorkspaceResource_basic(t *testing.T) {
	testMockServer(t)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccWorkspaceConfig("my-workspace"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("authpipe_workspace.test", "id"),
					resource.TestCheckResourceAttr("authpipe_workspace.test", "name", "my-workspace"),
				),
			},
		},
	})
}

func TestAccWorkspaceResource_update(t *testing.T) {
	testMockServer(t)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccWorkspaceConfig("original"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("authpipe_workspace.test", "name", "original"),
				),
			},
			{
				Config: testAccWorkspaceConfig("renamed"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("authpipe_workspace.test", "name", "renamed"),
				),
			},
		},
	})
}

func TestAccWorkspaceResource_import(t *testing.T) {
	testMockServer(t)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccWorkspaceConfig("importable"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("authpipe_workspace.test", "id"),
				),
			},
			{
				ResourceName:      "authpipe_workspace.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccWorkspaceConfig(name string) string {
	return `
resource "authpipe_workspace" "test" {
  name = "` + name + `"
}
`
}
