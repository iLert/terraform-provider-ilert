---
layout: "ilert"
page_title: "Provider: ilert"
sidebar_current: "docs-ilert-index"
description: |-
  Terraform provider ilert.
---

# ilert Provider

The ilert provider is used to interact with ilert resources.

Use the navigation to the left to read about the available resources.

## Example Usage

```hcl
provider "ilert" {
    api_token = "your api token, excluding Bearer prefix"
}

# Example resource configuration
resource "ilert_alert_source" "example" {
  # ...
}
```

## Argument Reference

The following arguments are supported in the `provider` block:

- `api_token` - (Optional) An ilert OAuth / Personal Access Token. When not provided or made available via the `ILERT_API_TOKEN` environment variable, the provider can only access resources available anonymously. Conflicts with `organization`. Make sure to exclude the `Bearer ` prefix.

- `organization` - (Optional) This is the target ilert organization account to manage. It is optional to provide this value and it can also be sourced from the `ILERT_ORGANIZATION` environment variable. For example, `ilert` is a valid organization. Conflicts with `api_token` and requires `username` and `password`, as the individual account corresponding to provided `username` and `password` will need "owner" privileges for this organization.

- `username` - (Optional) An ilert username. When not provided or made available via the `ILERT_USERNAME` environment variable.

- `password` - (Optional) An ilert password. When not provided or made available via the `ILERT_PASSWORD` environment variable.

- `endpoint` - (Optional) This is the target ilert base API endpoint. Providing a value is a requirement when working with ilert Enterprise. It is optional to provide this value and it can also be sourced from the `ILERT_ENDPOINT` environment variable. The value must end with a slash, for example: `https://ilert.example.com/`

- `debug` - (Optional) When set to `true`, the provider logs full request and response details (method, URL, headers and body) to help diagnose API issues such as WAF/proxy blocks, timeouts or authentication errors. Defaults to `false` and can also be sourced from the `ILERT_DEBUG` environment variable. Combine with `TF_LOG=DEBUG` to see the output. **Warning:** the debug output contains request and response bodies and other potentially sensitive data (the `Authorization` header is masked). Do not share these logs or persist them in CI. Only enable `debug` in trusted environments.

- `early_access_enabled` - (Optional) The [early access](#early-access) APIs of ilert to enable, each named after its path under `/api/beta`, for example `["agents", "credentials"]`. None is enabled by default, and the value cannot be set with an environment variable.

## Early access

~> **Early access** Some resources are built on [early access APIs](https://docs.ilert.com/developer-docs/rest-api/api-reference/introduction/early-access) of ilert, which may change or be removed. So may the resources, even in a minor version of the provider. They are disabled by default: to use one, add the name of its API to `early_access_enabled` in the provider configuration. The name is the path of the API under `/api/beta`, such as `agents` for `/api/beta/agents`. A configuration that uses a resource whose API is not enabled fails at plan time, before anything is created. Each API has to be enabled on its own, so enabling one does not enable the next one added to the provider.

```hcl
provider "ilert" {
  api_token            = "your api token, excluding Bearer prefix"
  early_access_enabled = ["agents", "credentials"]
}
```

The early access APIs, and the resources and data sources built on them, are:

- `actions`: [`ilert_action`](https://registry.terraform.io/providers/iLert/ilert/latest/docs/resources/action)
- `agents`: [`ilert_agent`](https://registry.terraform.io/providers/iLert/ilert/latest/docs/resources/agent)
- `credentials`: [`ilert_credential`](https://registry.terraform.io/providers/iLert/ilert/latest/docs/resources/credential)

A configuration exported from the web app with "Export to Terraform" contains only the resources, so add the early access APIs it uses to `early_access_enabled` in your provider configuration.

A resource that leaves early access is enabled by default from then on, and the name of its API stays accepted in `early_access_enabled`, without effect, so configurations that list it keep working.
