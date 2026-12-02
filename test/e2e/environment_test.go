package integration

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	tfconfig "github.com/1Password/terraform-provider-onepassword/v3/test/e2e/terraform/config"
)

// environmentDataSourceConfig returns Terraform config for the onepassword_environment datasource. Private to this test.
func environmentDataSourceConfig(environmentID string) string {
	return fmt.Sprintf(`data "onepassword_environment" "test_environment" {
  environment_id = %q
}
`, environmentID)
}

func TestAccEnvironmentDataSource(t *testing.T) {
	t.Parallel()

	environmentID := os.Getenv("OP_TEST_ENVIRONMENT_ID")
	if environmentID == "" {
		t.Skip("OP_TEST_ENVIRONMENT_ID must be set for this test (1Password Environment ID from Developer > View Environments). The Environment must contain at least one concealed secret with a non-empty value.")
	}

	dataSourceBuilder := tfconfig.CreateConfigBuilder()

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: dataSourceBuilder(
				tfconfig.ProviderConfig(),
				func() string { return environmentDataSourceConfig(environmentID) },
			),
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("data.onepassword_environment.test_environment", "id", "environments/"+environmentID),
				resource.TestCheckResourceAttr("data.onepassword_environment.test_environment", "environment_id", environmentID),
				resource.TestCheckResourceAttrSet("data.onepassword_environment.test_environment", "secrets.%"),
				resource.TestCheckResourceAttrSet("data.onepassword_environment.test_environment", "metadata.#"),
				// metadata (list of objects) and secrets (map) expose the same secrets in two shapes; their counts must match.
				resource.TestCheckResourceAttrPair(
					"data.onepassword_environment.test_environment", "metadata.#",
					"data.onepassword_environment.test_environment", "secrets.%",
				),
				checkDeprecatedEnvironmentAttributes("data.onepassword_environment.test_environment"),
				checkEnvironmentSecretValuesReturned("data.onepassword_environment.test_environment"),
			),
		}},
	})
}

// checkEnvironmentSecretValuesReturned requires a concealed secret because only concealed values come back
// empty if the provider stops passing reveal to ListSecrets.
func checkEnvironmentSecretValuesReturned(name string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return fmt.Errorf("resource %s not found in state", name)
		}
		attrs := rs.Primary.Attributes

		concealed := 0
		for key, secretName := range attrs {
			index, found := strings.CutSuffix(key, ".name")
			if !found || !strings.HasPrefix(index, "metadata.") {
				continue
			}
			if attrs[index+".value"] == "" {
				return fmt.Errorf("%s: secret %q has an empty value in %s.value", name, secretName, index)
			}
			if attrs["secrets."+secretName] == "" {
				return fmt.Errorf("%s: secret %q has an empty value in secrets", name, secretName)
			}
			if attrs[index+".concealed"] == "true" {
				concealed++
			}
		}
		if concealed == 0 {
			return fmt.Errorf("%s: no concealed secrets returned; the test Environment must contain at least one concealed secret", name)
		}
		return nil
	}
}

// checkDeprecatedEnvironmentAttributes checks that the deprecated attributes hold the same values as
// their replacements: "variables" matches "secrets", and each "metadata.N.masked" matches "metadata.N.concealed".
func checkDeprecatedEnvironmentAttributes(name string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return fmt.Errorf("resource %s not found in state", name)
		}
		attrs := rs.Primary.Attributes

		replacements := map[string]string{} // deprecated attribute key -> replacement attribute key
		for key := range attrs {
			if after, found := strings.CutPrefix(key, "secrets."); found {
				replacements["variables."+after] = key
			}
			if strings.HasPrefix(key, "metadata.") {
				if before, found := strings.CutSuffix(key, ".concealed"); found {
					replacements[before+".masked"] = key
				}
			}
		}
		if len(replacements) == 0 {
			return fmt.Errorf("%s: no secrets or metadata attributes in state", name)
		}

		for deprecated, replacement := range replacements {
			got, ok := attrs[deprecated]
			if !ok {
				return fmt.Errorf("%s: %s is missing; expected it to match %s", name, deprecated, replacement)
			}
			if got != attrs[replacement] {
				return fmt.Errorf("%s: %s does not match %s", name, deprecated, replacement)
			}
		}
		return nil
	}
}
