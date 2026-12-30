package provider

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/1Password/terraform-provider-onepassword/v3/internal/onepassword/model"
)

// testAccProtoV6ProviderFactories are used to instantiate a provider during
// acceptance testing. The factory function will be invoked for every Terraform
// CLI command executed to create a provider server to which the CLI can
// reattach.
var testAccProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"onepassword": providerserver.NewProtocol6WithError(New("test")()),
}

func testAccProviderConfig(url string) string {
	return fmt.Sprintf(`
	  provider "onepassword" {
		connect_url = "%s"
		connect_token = "<PASSWORD>"
	  }`, url)
}

func TestAccProviderArchiveOnDestroyWithConnect(t *testing.T) {
	item := generateDatabaseItem()
	testServer := setupTestServer(item, model.Vault{ID: item.VaultID, Name: "Name of the vault"}, t)
	defer testServer.Close()

	config := func(archiveOnDestroy bool) string {
		return fmt.Sprintf(`
		provider "onepassword" {
			connect_url        = "%s"
			connect_token      = "<PASSWORD>"
			archive_on_destroy = %t
		}`, testServer.URL, archiveOnDestroy) + testAccVaultDataSourceConfig(item.VaultID)
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      config(true),
				ExpectError: regexp.MustCompile(`archive_on_destroy is not supported with 1Password Connect`),
			},
			{
				Config: config(false),
			},
		},
	})
}
