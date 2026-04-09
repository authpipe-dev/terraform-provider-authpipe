package provider_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccWorkspaceResource_basic(t *testing.T) {
	testMockServerWithWorkspace(t, "ws_existing", "my-workspace")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccWorkspaceConfig("ws_existing", "my-workspace"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("authpipe_workspace.test", "id", "ws_existing"),
					resource.TestCheckResourceAttr("authpipe_workspace.test", "name", "my-workspace"),
					resource.TestCheckResourceAttr("authpipe_workspace.test", "tier", "free"),
					resource.TestCheckResourceAttrSet("authpipe_workspace.test", "created_at"),
				),
			},
		},
	})
}

func TestAccWorkspaceResource_update(t *testing.T) {
	testMockServerWithWorkspace(t, "ws_existing", "original")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccWorkspaceConfig("ws_existing", "original"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("authpipe_workspace.test", "name", "original"),
				),
			},
			{
				Config: testAccWorkspaceConfig("ws_existing", "renamed"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("authpipe_workspace.test", "name", "renamed"),
				),
			},
		},
	})
}

func testAccWorkspaceConfig(id, name string) string {
	return `
resource "authpipe_workspace" "test" {
  id   = "` + id + `"
  name = "` + name + `"
}
`
}
