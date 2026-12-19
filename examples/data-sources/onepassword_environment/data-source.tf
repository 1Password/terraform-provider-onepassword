# Read secrets from a 1Password Environment.
# Requires service account or desktop app authentication (not 1Password Connect).
data "onepassword_environment" "example" {
  environment_id = "your-environment-id"
}

# Use the secrets map in a resource or output
output "env_secrets" {
  value     = data.onepassword_environment.example.secrets
  sensitive = true
}
