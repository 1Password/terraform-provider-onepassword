---
layout: ""
page_title: "Provider: 1Password"
description: |-
  Use the 1Password Terraform provider to reference, create, or update logins, passwords, and database items in your 1Password vaults.
---

# 1Password Terraform provider

For more details check out [1Password Terraform Provider documentation](https://developer.1password.com/docs/terraform/).

## Archive items on destroy

By default, the provider deletes an item from 1Password when its `onepassword_item` resource is destroyed or replaced. To archive these items instead, set `archive_on_destroy`:

```terraform
provider "onepassword" {
  service_account_token = var.service_account_token
  archive_on_destroy    = true
}
```

This is only supported with `service_account_token` or `account`, because 1Password Connect can't archive items.

## Troubleshooting

### Provider fails to start on Alpine Linux

On Alpine and other musl-based Linux distributions, provider v3.0.0 and later can fail during `terraform init` or `tofu init` with an error like:

```
failed to instantiate provider "registry.opentofu.org/1password/onepassword"
to obtain schema: fork/exec (...) no such file or directory
```

This happens because the provider's Linux binaries require glibc, and Alpine ships with musl instead.

To fix it on Alpine, install the `gcompat` compatibility package:

```sh
apk add gcompat
```

Or in a Dockerfile:

```dockerfile
RUN apk add --no-cache gcompat
```
