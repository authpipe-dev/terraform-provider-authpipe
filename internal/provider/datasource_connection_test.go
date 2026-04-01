package provider_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccConnectionDataSource_basic(t *testing.T) {
	testMockServer(t)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `data "authpipe_connection" "test" { id = "conn_test1" }`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.authpipe_connection.test", "id", "conn_test1"),
					resource.TestCheckResourceAttr("data.authpipe_connection.test", "provider_id", "github"),
					resource.TestCheckResourceAttr("data.authpipe_connection.test", "external_user_id", "user_1"),
					resource.TestCheckResourceAttr("data.authpipe_connection.test", "status", "active"),
					resource.TestCheckResourceAttr("data.authpipe_connection.test", "credential_type", "oauth_token"),
				),
			},
		},
	})
}
