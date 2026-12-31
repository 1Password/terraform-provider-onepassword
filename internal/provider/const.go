package provider

import (
	"strings"

	"github.com/1Password/terraform-provider-onepassword/v3/internal/onepassword/model"
)

const (
	terraformItemIDDescription = "The Terraform resource identifier for this item in the format `vaults/<vault_id>/items/<item_id>`."

	itemDataSourceDescription = "Use this to get details of an item by its vault uuid and either the title or the uuid of the item."
	itemEphemeralDescription  = "Use this to retrieve item values without storing them in Terraform state. Useful for providing sensitive values to write-only arguments or other ephemeral contexts."

	itemLookupUUIDDescription  = "The UUID of the item to retrieve. This field will be populated with the UUID of the item if the item is looked up by its title."
	itemLookupTitleDescription = "The title of the item to retrieve. This field will be populated with the title of the item if the item is looked up by its UUID."

	itemUUIDDescription                  = "The UUID of the item. Item identifiers are unique within a specific vault."
	vaultUUIDDescription                 = "The UUID of the vault the item is in."
	categoryDescription                  = "The category of the item."
	itemTitleDescription                 = "The title of the item."
	urlDescription                       = "The primary URL for the item."
	urlAutofillBehaviorDescription       = "When 1Password fills this item on the primary URL's website: anywhere on the website, subdomains included; only on the URL's exact host and port; or never. Setting a value other than `anywhere_on_website` is only supported with service account or desktop app authentication, not with 1Password Connect."
	urlAutofillBehaviorReadDescription   = "When 1Password fills this item on the primary URL's website: anywhere on the website, subdomains included; only on the URL's exact host and port; or never. Always `anywhere_on_website` when read through 1Password Connect, whose API doesn't include it."
	createdAtDescription                 = "The date and time the item was created in 1Password, as an RFC 3339 timestamp in UTC."
	updatedAtDescription                 = "The date and time the item was last changed in 1Password, as an RFC 3339 timestamp in UTC. This is the item's own modification time, so it also moves when the item is changed outside Terraform."
	tagsDescription                      = "An array of strings of the tags assigned to the item."
	usernameDescription                  = "Username for this item."
	passwordDescription                  = "Password for this item."
	passwordWriteOnceDescription         = "A write-only password for this item. This value is not stored in the state and is intended for use with ephemeral values. **Note**: Write-only arguments require Terraform 1.11 or later."
	passwordWriteOnceVersionDescription  = "An integer that must be incremented to trigger an update to the 'password_wo' field."
	noteValueWriteOnceDescription        = "A write-only secure note value for this item. This value is not stored in the state and is intended for use with ephemeral values. **Note**: Write-only arguments require Terraform 1.11 or later."
	noteValueWriteOnceVersionDescription = "An integer that must be incremented to trigger an update to the 'note_value_wo' field."
	noteValueDescription                 = "Secure Note value."
	publicKeyDescription                 = "SSH Public Key for this item."
	privateKeyDescription                = "SSH Private Key in PKCS#8 for this item."
	privateKeyOpenSSHDescription         = "SSH Private key in OpenSSH format."
	credentialDescription                = "(Only applies to the API credential category) API credential for this item."
	validFromDescription                 = "(Only applies to the API credential category) The timestamp from which the API credential is valid."
	expiresDescription                   = "(Only applies to the API credential category) The timestamp at which the API credential expires."
	filenameDescription                  = "(Only applies to the API credential category) The filename associated with the API credential."

	dbHostnameDescription = "(Only applies to the database category) The address where the database can be found"
	dbDatabaseDescription = "(Only applies to the database category) The name of the database."
	dbPortDescription     = "(Only applies to the database category) The port the database is listening on."
	dbTypeDescription     = "(Only applies to the database category) The type of database."
	typeDescription       = "(Only applies to database and API credential categories) The type of database or API Credential."

	sectionListDescription  = "A list of custom sections in an item. Cannot be used together with `section_map`. Use either `section` (list) or `section_map` (map), but not both."
	sectionMapDescription   = "A map of custom sections in an item, keyed by section label. This allows direct lookup of sections and their fields by label. Cannot be used together with `section`. Use either `section` (list) or `section_map` (map), but not both."
	sectionIDDescription    = "A unique identifier for the section."
	sectionLabelDescription = "The label for the section."

	documentFileListDescription  = "A list of files attached to the document item."
	fileListDescription          = "A list of files attached to the section."
	fileMapDescription           = "A map of files attached to the section, keyed by file label."
	fileIDDescription            = "The UUID of the file."
	fileNameDescription          = "The name of the file."
	fileContentDescription       = "The content of the file."
	fileContentBase64Description = "The content of the file in base64 encoding. (Use this for binary files.)"

	fieldListDescription  = "A list of custom fields in the section"
	fieldMapDescription   = "A map of custom fields in the section, keyed by field label."
	fieldIDDescription    = "A unique identifier for the field."
	fieldLabelDescription = "The label for the field."
	fieldTypeDescription  = "The type of value stored in the field."
	fieldValueDescription = "The value of the field."

	passwordRecipeDescription  = "The recipe used to generate a new value for a password."
	passwordLengthDescription  = "The length of the password to be generated."
	passwordDigitsDescription  = "Use digits [0-9] when generating the password."
	passwordSymbolsDescription = "Use symbols [!@.-_*] when generating the password."

	enumDescription = "%s One of %q"

	OTPFieldIDPrefix = "TOTP_"
)

var (
	dbTypes = []string{"db2", "filemaker", "msaccess", "mssql", "mysql", "oracle", "postgresql", "sqlite", "other"}

	categories = []string{
		strings.ToLower(string(model.Login)),
		strings.ToLower(string(model.Password)),
		strings.ToLower(string(model.Database)),
		strings.ToLower(string(model.SecureNote)),
	}
	dataSourceCategories = append(categories,
		strings.ToLower(string(model.Document)),
		strings.ToLower(string(model.SSHKey)),
		strings.ToLower(string(model.APICredential)),
	)

	autofillBehaviors = []string{
		strings.ToLower(string(model.AutofillBehaviorAnywhereOnWebsite)),
		strings.ToLower(string(model.AutofillBehaviorExactDomain)),
		strings.ToLower(string(model.AutofillBehaviorNever)),
	}

	fieldPurposes = []string{
		string(model.FieldPurposeUsername),
		string(model.FieldPurposePassword),
		string(model.FieldPurposeNotes),
	}

	fieldTypes = []string{
		string(model.FieldTypeString),
		string(model.FieldTypeConcealed),
		string(model.FieldTypeEmail),
		string(model.FieldTypeURL),
		string(model.FieldTypeOTP),
		string(model.FieldTypeDate),
		string(model.FieldTypeMonthYear),
		string(model.FieldTypeMenu),
	}
)
