package provider

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/1Password/connect-sdk-go/onepassword"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/1Password/terraform-provider-onepassword/v3/internal/onepassword/model"
)

func TestAccItemResourceDatabase(t *testing.T) {
	expectedItem := generateDatabaseItem()
	expectedVault := model.Vault{
		ID:          expectedItem.VaultID,
		Name:        "VaultName",
		Description: "This vault will be retrieved for testing",
	}

	testServer := setupTestServer(expectedItem, expectedVault, t)
	defer testServer.Close()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccProviderConfig(testServer.URL) + testAccDataBaseResourceConfig(expectedItem),
				Check: resource.ComposeAggregateTestCheckFunc(
					// verify local values
					resource.TestCheckResourceAttr("onepassword_item.test-database", "title", expectedItem.Title),
					resource.TestCheckResourceAttr("onepassword_item.test-database", "category", strings.ToLower(string(expectedItem.Category))),
					resource.TestCheckResourceAttr("onepassword_item.test-database", "username", expectedItem.Fields[0].Value),
					resource.TestCheckResourceAttr("onepassword_item.test-database", "hostname", expectedItem.Fields[2].Value),
					resource.TestCheckResourceAttr("onepassword_item.test-database", "database", expectedItem.Fields[3].Value),
					resource.TestCheckResourceAttr("onepassword_item.test-database", "port", expectedItem.Fields[4].Value),
					resource.TestCheckResourceAttr("onepassword_item.test-database", "type", expectedItem.Fields[5].Value),
					resource.TestCheckResourceAttrSet("onepassword_item.test-database", "password"),
					resource.TestCheckResourceAttr("onepassword_item.test-database", "created_at", testItemCreatedAt.Format(time.RFC3339)),
					resource.TestCheckResourceAttr("onepassword_item.test-database", "updated_at", testItemUpdatedAt.Format(time.RFC3339)),
				),
			},
		},
	})
}

func TestAccItemResource_EmptyPassword(t *testing.T) {
	expectedItem := generateDatabaseItem()
	expectedItem.Fields[1].Value = ""
	expectedVault := model.Vault{
		ID:   expectedItem.VaultID,
		Name: "VaultName",
	}

	testServer := setupTestServer(expectedItem, expectedVault, t)
	defer testServer.Close()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccProviderConfig(testServer.URL) + testAccEmptyPasswordResourceConfig(expectedItem),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("onepassword_item.test-database", "password", ""),
				),
			},
		},
	})
}

func TestAccItemResourcePassword(t *testing.T) {
	expectedItem := generatePasswordItem()
	expectedVault := model.Vault{
		ID:          expectedItem.VaultID,
		Name:        "VaultName",
		Description: "This vault will be retrieved for testing",
	}

	testServer := setupTestServer(expectedItem, expectedVault, t)
	defer testServer.Close()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccProviderConfig(testServer.URL) + testAccPasswordResourceConfig(expectedItem),
				Check: resource.ComposeAggregateTestCheckFunc(
					// verify local values
					resource.TestCheckResourceAttr("onepassword_item.test-database", "title", expectedItem.Title),
					resource.TestCheckResourceAttr("onepassword_item.test-database", "category", strings.ToLower(string(expectedItem.Category))),
					resource.TestCheckResourceAttr("onepassword_item.test-database", "username", expectedItem.Fields[0].Value),
					resource.TestCheckResourceAttrSet("onepassword_item.test-database", "password"),
				),
			},
		},
	})
}

func TestAccItemResourceLogin(t *testing.T) {
	expectedItem := generateLoginItem()
	expectedVault := model.Vault{
		ID:          expectedItem.VaultID,
		Name:        "VaultName",
		Description: "This vault will be retrieved for testing",
	}

	testServer := setupTestServer(expectedItem, expectedVault, t)
	defer testServer.Close()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccProviderConfig(testServer.URL) + testAccLoginResourceConfig(expectedItem),
				Check: resource.ComposeAggregateTestCheckFunc(
					// verify local values
					resource.TestCheckResourceAttr("onepassword_item.test-database", "title", expectedItem.Title),
					resource.TestCheckResourceAttr("onepassword_item.test-database", "category", strings.ToLower(string(expectedItem.Category))),
					resource.TestCheckResourceAttr("onepassword_item.test-database", "username", expectedItem.Fields[0].Value),
					resource.TestCheckResourceAttr("onepassword_item.test-database", "url", expectedItem.URLs[0].URL),
					resource.TestCheckResourceAttrSet("onepassword_item.test-database", "password"),
				),
			},
		},
	})
}

func TestAccItemResource_UpdateKeepsSecondaryWebsites(t *testing.T) {
	expectedItem := generateLoginItem()
	secondary := model.ItemURL{URL: "other_url.com", Label: "other"}
	expectedItem.URLs = append(expectedItem.URLs, secondary)
	expectedItem.Fields = append(expectedItem.Fields, model.ItemField{ID: "notesPlain", Purpose: model.FieldPurposeNotes, Value: "old note"})
	expectedVault := model.Vault{ID: expectedItem.VaultID, Name: "VaultName"}

	testServer := setupTestServer(expectedItem, expectedVault, t)
	defer testServer.Close()

	config := func(url, note string) string {
		return testAccProviderConfig(testServer.URL) + fmt.Sprintf(`
resource "onepassword_item" "test" {
  vault      = "%s"
  title      = "%s"
  category   = "login"
  username   = "%s"
  password_recipe {}
  url        = "%s"
  note_value = "%s"
}`, expectedItem.VaultID, expectedItem.Title, expectedItem.Fields[0].Value, url, note)
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config("some_url.com", "old note"),
			},
			{
				Config: config("some_url.com", "new note"),
				Check:  checkStoredURLs(testServer.URL, expectedItem, model.ItemURL{URL: "some_url.com", Primary: true}, secondary),
			},
			{
				Config: config("new_url.com", "new note"),
				Check:  checkStoredURLs(testServer.URL, expectedItem, model.ItemURL{URL: "new_url.com", Primary: true}, secondary),
			},
		},
	})
}

func TestAccItemResource_UpdateKeepsWebsiteWithoutPrimary(t *testing.T) {
	expectedItem := generateLoginItem()
	website := model.ItemURL{URL: "other_url.com"}
	expectedItem.URLs = []model.ItemURL{website}
	expectedItem.Fields = append(expectedItem.Fields, model.ItemField{ID: "notesPlain", Purpose: model.FieldPurposeNotes, Value: "old note"})
	expectedVault := model.Vault{ID: expectedItem.VaultID, Name: "VaultName"}

	testServer := setupTestServer(expectedItem, expectedVault, t)
	defer testServer.Close()

	config := func(note string) string {
		return testAccProviderConfig(testServer.URL) + fmt.Sprintf(`
resource "onepassword_item" "test" {
  vault      = "%s"
  title      = "%s"
  category   = "login"
  username   = "%s"
  password_recipe {}
  note_value = "%s"
}`, expectedItem.VaultID, expectedItem.Title, expectedItem.Fields[0].Value, note)
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config("old note"),
			},
			{
				Config: config("new note"),
				Check:  checkStoredURLs(testServer.URL, expectedItem, website),
			},
		},
	})
}

// Connect leaves the other websites without a primary flag when the primary is deleted.
func TestAccItemResource_PrimaryWebsiteRemovedIn1Password(t *testing.T) {
	expectedItem := generateLoginItem()
	primary := expectedItem.URLs[0]
	other := model.ItemURL{URL: "other_url.com"}
	expectedItem.URLs = append(expectedItem.URLs, other)
	expectedVault := model.Vault{ID: expectedItem.VaultID, Name: "VaultName"}

	testServer := setupTestServer(expectedItem, expectedVault, t)
	defer testServer.Close()

	removePrimary := func() {
		stored := *expectedItem
		stored.URLs = []model.ItemURL{other}
		connectItem, err := stored.FromModelItemToConnect()
		if err != nil {
			t.Fatal(err)
		}
		body, err := json.Marshal(connectItem)
		if err != nil {
			t.Fatal(err)
		}
		req, err := http.NewRequest(http.MethodPut, fmt.Sprintf("%s/v1/vaults/%s/items/%s", testServer.URL, stored.VaultID, stored.ID), bytes.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
	}

	config := testAccProviderConfig(testServer.URL) + testAccLoginResourceConfig(expectedItem)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config,
			},
			{
				PreConfig: removePrimary,
				Config:    config,
				Check:     checkStoredURLs(testServer.URL, expectedItem, primary, other),
			},
		},
	})
}

// checkStoredURLs checks the websites the mock server holds after the last write.
func checkStoredURLs(serverURL string, item *model.Item, want ...model.ItemURL) resource.TestCheckFunc {
	return func(*terraform.State) error {
		resp, err := http.Get(fmt.Sprintf("%s/v1/vaults/%s/items/%s", serverURL, item.VaultID, item.ID))
		if err != nil {
			return err
		}
		defer func() { _ = resp.Body.Close() }()

		var stored onepassword.Item
		if err := json.NewDecoder(resp.Body).Decode(&stored); err != nil {
			return err
		}
		var got []model.ItemURL
		for _, u := range stored.URLs {
			got = append(got, model.ItemURL{URL: u.URL, Label: u.Label, Primary: u.Primary})
		}
		if !slices.Equal(got, want) {
			return fmt.Errorf("stored websites = %+v, want %+v", got, want)
		}
		return nil
	}
}

func TestAccItemResourceSecureNote(t *testing.T) {
	expectedItem := generateSecureNoteItem()
	expectedVault := model.Vault{
		ID:          expectedItem.VaultID,
		Name:        "VaultName",
		Description: "This vault will be retrieved for testing",
	}

	testServer := setupTestServer(expectedItem, expectedVault, t)
	defer testServer.Close()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccProviderConfig(testServer.URL) + testAccSecureNoteResourceConfig(expectedItem),
				Check: resource.ComposeAggregateTestCheckFunc(
					// verify local values
					resource.TestCheckResourceAttr("onepassword_item.test-secure-note", "title", expectedItem.Title),
					resource.TestCheckResourceAttr("onepassword_item.test-secure-note", "category", strings.ToLower(string(expectedItem.Category))),
					resource.TestCheckResourceAttr("onepassword_item.test-secure-note", "note_value", expectedItem.Fields[0].Value),
					resource.TestCheckNoResourceAttr("onepassword_item.test-secure-note", "password"),
				),
			},
		},
	})
}

func TestAccItemResourceWithSections(t *testing.T) {
	expectedItem := generateItemWithSections()
	expectedVault := model.Vault{
		ID:          expectedItem.VaultID,
		Name:        "VaultName",
		Description: "This vault will be retrieved for testing",
	}

	testServer := setupTestServer(expectedItem, expectedVault, t)
	defer testServer.Close()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccProviderConfig(testServer.URL) + testAccResourceWithSectionsConfig(expectedItem),
				Check: resource.ComposeAggregateTestCheckFunc(
					// verify local values
					resource.TestCheckResourceAttr("onepassword_item.test-database", "title", expectedItem.Title),
					resource.TestCheckResourceAttr("onepassword_item.test-database", "category", strings.ToLower(string(expectedItem.Category))),
					resource.TestCheckResourceAttrSet("onepassword_item.test-database", "password"),
					resource.TestCheckResourceAttr("onepassword_item.test-database", "section.0.label", expectedItem.Sections[0].Label),
					resource.TestCheckResourceAttr("onepassword_item.test-database", "section.0.field.0.label", expectedItem.Fields[0].Label),
					resource.TestCheckResourceAttr("onepassword_item.test-database", "section.0.field.0.value", expectedItem.Fields[0].Value),
				),
			},
		},
	})
}

func TestAccItemResourceWithDuplicateLabels(t *testing.T) {
	expectedItem := generateItemWithSections()
	expectedItem.Sections = []model.ItemSection{{ID: "s1", Label: "hosts"}, {ID: "s2", Label: "hosts"}}
	expectedItem.Fields = []model.ItemField{
		{ID: "f1", Type: "STRING", Label: "url", Value: "a.example.com", SectionID: "s1", SectionLabel: "hosts"},
		{ID: "f2", Type: "STRING", Label: "url", Value: "b.example.com", SectionID: "s1", SectionLabel: "hosts"},
		{ID: "f3", Type: "STRING", Label: "url", Value: "c.example.com", SectionID: "s2", SectionLabel: "hosts"},
	}
	expectedVault := model.Vault{
		ID:          expectedItem.VaultID,
		Name:        "VaultName",
		Description: "This vault will be retrieved for testing",
	}

	testServer := setupTestServer(expectedItem, expectedVault, t)
	defer testServer.Close()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccProviderConfig(testServer.URL) + testAccResourceWithDuplicateLabelsConfig(expectedItem),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("onepassword_item.test", "section.0.id"),
					resource.TestCheckResourceAttrSet("onepassword_item.test", "section.0.field.0.id"),
					resource.TestCheckResourceAttr("onepassword_item.test", "section.0.field.0.value", "a.example.com"),
					resource.TestCheckResourceAttrSet("onepassword_item.test", "section.0.field.1.id"),
					resource.TestCheckResourceAttr("onepassword_item.test", "section.0.field.1.value", "b.example.com"),
					resource.TestCheckResourceAttrSet("onepassword_item.test", "section.1.id"),
					resource.TestCheckResourceAttrSet("onepassword_item.test", "section.1.field.0.id"),
					resource.TestCheckResourceAttr("onepassword_item.test", "section.1.field.0.value", "c.example.com"),
				),
			},
		},
	})
}

func TestAccItemResourceDocument(t *testing.T) {
	expectedItem := generateDocumentItem()
	expectedVault := model.Vault{
		ID:          expectedItem.VaultID,
		Name:        "VaultName",
		Description: "This vault will be retrieved for testing",
	}

	testServer := setupTestServer(expectedItem, expectedVault, t)
	defer testServer.Close()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccProviderConfig(testServer.URL) + testAccDocumentResourceConfig(expectedItem),
				ExpectError: regexp.MustCompile("Invalid Attribute Value Match"),
			},
		},
	})
}

func TestAccItemResource_PasswordWriteOnly(t *testing.T) {
	expectedItem := generatePasswordItem()
	expectedVault := model.Vault{
		ID:   expectedItem.VaultID,
		Name: "VaultName",
	}

	testServer := setupTestServer(expectedItem, expectedVault, t)
	defer testServer.Close()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Test read
				Config: testAccProviderConfig(testServer.URL) + testAccPasswordWriteOnlyResourceConfig(expectedItem, "1"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("onepassword_item.test_wo", "title", expectedItem.Title),
					resource.TestCheckResourceAttr("onepassword_item.test_wo", "category", strings.ToLower(string(expectedItem.Category))),
					resource.TestCheckResourceAttr("onepassword_item.test_wo", "password_wo_version", "1"),
					resource.TestCheckNoResourceAttr("onepassword_item.test_wo", "password"),
					resource.TestCheckNoResourceAttr("onepassword_item.test_wo", "password_wo"),
				),
			},
		},
	})
}

func TestAccItemResource_PasswordWriteOnlyAttributes(t *testing.T) {
	expectedItem := generatePasswordItem()
	expectedVault := model.Vault{
		ID:   expectedItem.VaultID,
		Name: "VaultName",
	}

	testServer := setupTestServer(expectedItem, expectedVault, t)
	defer testServer.Close()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccProviderConfig(testServer.URL) + testAccPasswordWriteOnlyMissingVersionConfig(expectedItem),
				ExpectError: regexp.MustCompile("Attribute \"password_wo_version\" must be specified when \"password_wo\" is"),
			},
			{
				Config:      testAccProviderConfig(testServer.URL) + testAccPasswordWriteOnlyMissingPasswordConfig(expectedItem),
				ExpectError: regexp.MustCompile("Attribute \"password_wo\" must be specified when \"password_wo_version\" is"),
			},
			{
				Config:      testAccProviderConfig(testServer.URL) + testAccPasswordWriteOnlyConflictPasswordConfig(expectedItem),
				ExpectError: regexp.MustCompile("Attribute \"password\" cannot be specified when \"password_wo\" is specified"),
			},
		},
	})
}

func TestAccItemResource_NoteValueWriteOnly(t *testing.T) {
	expectedItem := generateSecureNoteItem()
	expectedVault := model.Vault{
		ID:   expectedItem.VaultID,
		Name: "VaultName",
	}

	testServer := setupTestServer(expectedItem, expectedVault, t)
	defer testServer.Close()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccProviderConfig(testServer.URL) + testAccNoteValueWriteOnlyResourceConfig(expectedItem, "1"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("onepassword_item.test_wo", "title", expectedItem.Title),
					resource.TestCheckResourceAttr("onepassword_item.test_wo", "category", strings.ToLower(string(expectedItem.Category))),
					resource.TestCheckResourceAttr("onepassword_item.test_wo", "note_value_wo_version", "1"),
					resource.TestCheckNoResourceAttr("onepassword_item.test_wo", "note_value"),
					resource.TestCheckNoResourceAttr("onepassword_item.test_wo", "note_value_wo"),
				),
			},
		},
	})
}

func TestAccItemResource_NoteValueWriteOnlyAttributes(t *testing.T) {
	expectedItem := generateSecureNoteItem()
	expectedVault := model.Vault{
		ID:   expectedItem.VaultID,
		Name: "VaultName",
	}

	testServer := setupTestServer(expectedItem, expectedVault, t)
	defer testServer.Close()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccProviderConfig(testServer.URL) + testAccNoteValueWriteOnlyMissingVersionConfig(expectedItem),
				ExpectError: regexp.MustCompile("Attribute \"note_value_wo_version\" must be specified when \"note_value_wo\" is"),
			},
			{
				Config:      testAccProviderConfig(testServer.URL) + testAccNoteValueWriteOnlyMissingNoteValueConfig(expectedItem),
				ExpectError: regexp.MustCompile("Attribute \"note_value_wo\" must be specified when \"note_value_wo_version\" is"),
			},
			{
				Config:      testAccProviderConfig(testServer.URL) + testAccNoteValueWriteOnlyConflictNoteValueConfig(expectedItem),
				ExpectError: regexp.MustCompile("Attribute \"note_value\" cannot be specified when \"note_value_wo\" is specified"),
			},
		},
	})
}

func testAccDataBaseResourceConfig(expectedItem *model.Item) string {
	return fmt.Sprintf(`

data "onepassword_vault" "acceptance-tests" {
	uuid = "%s"
}
resource "onepassword_item" "test-database" {
  vault = data.onepassword_vault.acceptance-tests.uuid
  title = "%s"
  category = "%s"
  username = "%s"
  password_recipe {}
  hostname = "%s"
  database = "%s"
  port = "%s"
  type = "%s"
}`, expectedItem.VaultID, expectedItem.Title, strings.ToLower(string(expectedItem.Category)), expectedItem.Fields[0].Value, expectedItem.Fields[2].Value, expectedItem.Fields[3].Value, expectedItem.Fields[4].Value, expectedItem.Fields[5].Value)
}

func testAccEmptyPasswordResourceConfig(expectedItem *model.Item) string {
	return fmt.Sprintf(`

data "onepassword_vault" "acceptance-tests" {
	uuid = "%s"
}
resource "onepassword_item" "test-database" {
  vault = data.onepassword_vault.acceptance-tests.uuid
  title = "%s"
  category = "%s"
  username = "%s"
  password = ""
  hostname = "%s"
  database = "%s"
  port = "%s"
  type = "%s"
}`, expectedItem.VaultID, expectedItem.Title, strings.ToLower(string(expectedItem.Category)), expectedItem.Fields[0].Value, expectedItem.Fields[2].Value, expectedItem.Fields[3].Value, expectedItem.Fields[4].Value, expectedItem.Fields[5].Value)
}

func testAccNoteValueWriteOnlyResourceConfig(expectedItem *model.Item, version string) string {
	return fmt.Sprintf(`

data "onepassword_vault" "acceptance-tests" {
	uuid = "%s"
}
resource "onepassword_item" "test_wo" {
  vault = data.onepassword_vault.acceptance-tests.uuid
  title = "%s"
  category = "%s"
  note_value_wo = <<EOT
%s
EOT
  note_value_wo_version = "%s"
}`, expectedItem.VaultID, expectedItem.Title, strings.ToLower(string(expectedItem.Category)), strings.TrimSuffix(expectedItem.Fields[0].Value, "\n"), version)
}

func testAccNoteValueWriteOnlyMissingVersionConfig(expectedItem *model.Item) string {
	return fmt.Sprintf(`

data "onepassword_vault" "acceptance-tests" {
	uuid = "%s"
}
resource "onepassword_item" "test_wo" {
  vault = data.onepassword_vault.acceptance-tests.uuid
  title = "%s"
  category = "%s"
  note_value_wo = <<EOT
%s
EOT
}`, expectedItem.VaultID, expectedItem.Title, strings.ToLower(string(expectedItem.Category)), strings.TrimSuffix(expectedItem.Fields[0].Value, "\n"))
}

func testAccNoteValueWriteOnlyMissingNoteValueConfig(expectedItem *model.Item) string {
	return fmt.Sprintf(`

data "onepassword_vault" "acceptance-tests" {
	uuid = "%s"
}
resource "onepassword_item" "test_wo" {
  vault = data.onepassword_vault.acceptance-tests.uuid
  title = "%s"
  category = "%s"
  note_value_wo_version = "1"
}`, expectedItem.VaultID, expectedItem.Title, strings.ToLower(string(expectedItem.Category)))
}

func testAccNoteValueWriteOnlyConflictNoteValueConfig(expectedItem *model.Item) string {
	return fmt.Sprintf(`

data "onepassword_vault" "acceptance-tests" {
	uuid = "%s"
}
resource "onepassword_item" "test_wo" {
  vault = data.onepassword_vault.acceptance-tests.uuid
  title = "%s"
  category = "%s"
  note_value = <<EOT
%s
EOT
  note_value_wo = <<EOT
%s
EOT
  note_value_wo_version = "1"
}`, expectedItem.VaultID, expectedItem.Title, strings.ToLower(string(expectedItem.Category)), expectedItem.Fields[0].Value, expectedItem.Fields[0].Value)
}

func testAccPasswordResourceConfig(expectedItem *model.Item) string {
	return fmt.Sprintf(`

data "onepassword_vault" "acceptance-tests" {
	uuid = "%s"
}
resource "onepassword_item" "test-database" {
  vault = data.onepassword_vault.acceptance-tests.uuid
  title = "%s"
  category = "%s"
  username = "%s"
  password_recipe {}
}`, expectedItem.VaultID, expectedItem.Title, strings.ToLower(string(expectedItem.Category)), expectedItem.Fields[0].Value)
}

func testAccPasswordWriteOnlyResourceConfig(expectedItem *model.Item, version string) string {
	return fmt.Sprintf(`

data "onepassword_vault" "acceptance-tests" {
	uuid = "%s"
}
resource "onepassword_item" "test_wo" {
  vault = data.onepassword_vault.acceptance-tests.uuid
  title = "%s"
  category = "%s"
  username = "%s"
  password_wo = "%s"
  password_wo_version = "%s"
}`, expectedItem.VaultID, expectedItem.Title, strings.ToLower(string(expectedItem.Category)), expectedItem.Fields[0].Value, expectedItem.Fields[1].Value, version)
}

func testAccPasswordWriteOnlyMissingVersionConfig(expectedItem *model.Item) string {
	return fmt.Sprintf(`

data "onepassword_vault" "acceptance-tests" {
	uuid = "%s"
}
resource "onepassword_item" "test_wo" {
  vault = data.onepassword_vault.acceptance-tests.uuid
  title = "%s"
  category = "%s"
  username = "%s"
  password_wo = "%s"
}`, expectedItem.VaultID, expectedItem.Title, strings.ToLower(string(expectedItem.Category)), expectedItem.Fields[0].Value, expectedItem.Fields[1].Value)
}

func testAccPasswordWriteOnlyMissingPasswordConfig(expectedItem *model.Item) string {
	return fmt.Sprintf(`

data "onepassword_vault" "acceptance-tests" {
	uuid = "%s"
}
resource "onepassword_item" "test_wo" {
  vault = data.onepassword_vault.acceptance-tests.uuid
  title = "%s"
  category = "%s"
  username = "%s"
  password_wo_version = "1"
}`, expectedItem.VaultID, expectedItem.Title, strings.ToLower(string(expectedItem.Category)), expectedItem.Fields[0].Value)
}

func testAccPasswordWriteOnlyConflictPasswordConfig(expectedItem *model.Item) string {
	return fmt.Sprintf(`

data "onepassword_vault" "acceptance-tests" {
	uuid = "%s"
}
resource "onepassword_item" "test_wo" {
  vault = data.onepassword_vault.acceptance-tests.uuid
  title = "%s"
  category = "%s"
  username = "%s"
  password = "%s"
  password_wo = "%s"
  password_wo_version = "1"
}`, expectedItem.VaultID, expectedItem.Title, strings.ToLower(string(expectedItem.Category)), expectedItem.Fields[0].Value, expectedItem.Fields[1].Value, expectedItem.Fields[1].Value)
}

func testAccLoginResourceConfig(expectedItem *model.Item) string {
	return fmt.Sprintf(`

data "onepassword_vault" "acceptance-tests" {
	uuid = "%s"
}
resource "onepassword_item" "test-database" {
  vault = data.onepassword_vault.acceptance-tests.uuid
  title = "%s"
  category = "%s"
  username = "%s"
  password_recipe {}
  url = "%s"
}`, expectedItem.VaultID, expectedItem.Title, strings.ToLower(string(expectedItem.Category)), expectedItem.Fields[0].Value, expectedItem.URLs[0].URL)
}

func testAccSecureNoteResourceConfig(expectedItem *model.Item) string {
	return fmt.Sprintf(`

data "onepassword_vault" "acceptance-tests" {
	uuid = "%s"
}
resource "onepassword_item" "test-secure-note" {
  vault = data.onepassword_vault.acceptance-tests.uuid
  title = "%s"
  category = "%s"
  note_value = <<EOT
%s
EOT
}`, expectedItem.VaultID, expectedItem.Title, strings.ToLower(string(expectedItem.Category)), strings.TrimSuffix(expectedItem.Fields[0].Value, "\n"))
}

func testAccDocumentResourceConfig(expectedItem *model.Item) string {
	return fmt.Sprintf(`

data "onepassword_vault" "acceptance-tests" {
	uuid = "%s"
}
resource "onepassword_item" "test-document" {
  vault = data.onepassword_vault.acceptance-tests.uuid
  title = "%s"
  category = "%s"
}`, expectedItem.VaultID, expectedItem.Title, strings.ToLower(string(expectedItem.Category)))
}

func testAccResourceWithSectionsConfig(expectedItem *model.Item) string {
	return fmt.Sprintf(`

data "onepassword_vault" "acceptance-tests" {
	uuid = "%s"
}
resource "onepassword_item" "test-database" {
  vault = data.onepassword_vault.acceptance-tests.uuid
  title = "%s"
  category = "%s"
  password_recipe {}
  section {
	label = "%s"
	field {
	  label = "%s"
	  value = "%s"
	}
  }
}`,
		expectedItem.VaultID,
		expectedItem.Title,
		strings.ToLower(string(expectedItem.Category)),
		expectedItem.Sections[0].Label,
		expectedItem.Fields[0].Label,
		expectedItem.Fields[0].Value,
	)
}

func testAccResourceWithDuplicateLabelsConfig(expectedItem *model.Item) string {
	return fmt.Sprintf(`
resource "onepassword_item" "test" {
  vault = "%s"
  title = "%s"
  category = "%s"
  section {
	label = "hosts"
	field {
	  label = "url"
	  value = "a.example.com"
	}
	field {
	  label = "url"
	  value = "b.example.com"
	}
  }
  section {
	label = "hosts"
	field {
	  label = "url"
	  value = "c.example.com"
	}
  }
}`,
		expectedItem.VaultID,
		expectedItem.Title,
		strings.ToLower(string(expectedItem.Category)),
	)
}
