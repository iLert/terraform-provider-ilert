<p align="center">
  <a href="https://www.ilert.com">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/iLert/terraform-provider-ilert/HEAD/.github/assets/ilert-logo-dark-mode.svg">
      <img alt="ilert" src="https://raw.githubusercontent.com/iLert/terraform-provider-ilert/HEAD/.github/assets/ilert-logo.svg" width="160">
    </picture>
  </a>
</p>

<h1 align="center">ilert Terraform provider</h1>

<p align="center">
  Manage alerting, on-call schedules and status pages in ilert as code.
</p>

<p align="center">
  <a href="https://github.com/iLert/terraform-provider-ilert/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/iLert/terraform-provider-ilert?sort=semver"></a>
  <a href="https://github.com/iLert/terraform-provider-ilert/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/iLert/terraform-provider-ilert/actions/workflows/ci.yml/badge.svg?branch=master"></a>
  <a href="#license"><img alt="License: MIT OR Apache-2.0" src="https://img.shields.io/badge/license-MIT%20OR%20Apache--2.0-blue"></a>
</p>

<p align="center">
  <a href="#quick-start">Quick start</a> ·
  <a href="https://registry.terraform.io/providers/iLert/ilert/latest/docs">Documentation</a> ·
  <a href="examples">Examples</a> ·
  <a href="CONTRIBUTING.md">Contributing</a>
</p>

---

The ilert provider manages the resources of an [ilert](https://www.ilert.com) account with Terraform, among them alert sources, alert actions, escalation policies, on-call schedules, call flows, heartbeat monitors, services, status pages, users and teams. Its data sources look up objects that exist already.

## Requirements

- [Terraform](https://developer.hashicorp.com/terraform/install) 1.0 or later, or [OpenTofu](https://opentofu.org).
- An [ilert API key](https://docs.ilert.com/developer-docs/rest-api/api-keys). The role of its user and the permissions of the key decide what Terraform can read and change.

## Quick start

Set your API key, without the `Bearer ` that the value copied from ilert starts with:

```sh
export ILERT_API_TOKEN="your-api-key"
```

Save this as `main.tf`, with the email address of a user of your account. It creates an escalation policy that notifies this user, and an alert source that receives events through the ilert API:

```hcl
terraform {
  required_providers {
    ilert = {
      source  = "iLert/ilert"
      version = "~> 2.0"
    }
  }
}

provider "ilert" {}

data "ilert_user" "on_call" {
  email = "jane.doe@example.com"
}

resource "ilert_escalation_policy" "backend" {
  name = "Backend"

  escalation_rule {
    escalation_timeout = 15 # minutes

    users {
      id = data.ilert_user.on_call.id
    }
  }
}

resource "ilert_alert_source" "backend" {
  name              = "Backend"
  integration_type  = "API"
  escalation_policy = ilert_escalation_policy.backend.id
}

output "integration_key" {
  value     = ilert_alert_source.backend.integration_key
  sensitive = true
}
```

Then install the provider and create the resources:

```sh
terraform init
terraform apply
```

`terraform output -raw integration_key` prints the key for sending [events](https://docs.ilert.com/developer-docs/rest-api/api-reference/events) to this alert source. Terraform saves such keys in its state, so [keep the state private](https://developer.hashicorp.com/terraform/language/manage-sensitive-data).

[`examples/`](examples) has a configuration for most resources. The [documentation](https://registry.terraform.io/providers/iLert/ilert/latest/docs) describes every resource and data source, and how to import what exists in your account already.

## Configuration

The provider takes these arguments, most of them also as environment variables:

| Argument | Environment variable | Default | Description |
| --- | --- | --- | --- |
| `api_token` | `ILERT_API_TOKEN` | none | API key, without the `Bearer ` prefix. |
| `organization`, `username`, `password` | `ILERT_ORGANIZATION`, `ILERT_USERNAME`, `ILERT_PASSWORD` | none | Legacy Basic authentication. Do not set it together with an API key. |
| `endpoint` | `ILERT_ENDPOINT` | `https://api.ilert.com` | Base URL of the ilert API. |
| `debug` | `ILERT_DEBUG` | `false` | Logs every request and response, which Terraform shows with `TF_LOG=DEBUG`. They can contain secrets, so keep such logs private. |
| `early_access_enabled` | | none | The early access APIs to enable. See [Early access](#early-access). |

### Early access

The resources and data sources `ilert_action`, `ilert_agent` and `ilert_credential` use APIs of ilert that are in [early access](https://docs.ilert.com/developer-docs/rest-api/api-reference/introduction/early-access). They may change or be removed, even in a minor version of the provider, so a configuration has to enable each API it uses:

```hcl
provider "ilert" {
  early_access_enabled = ["actions", "agents", "credentials"]
}
```

## Versioning

[CHANGELOG.md](CHANGELOG.md) lists the changes of every version. Entries that need your attention when you upgrade are marked with **Breaking** or **Upgrade note**.

With `version = "~> 2.0"`, Terraform installs the latest 2.x version and records it in `.terraform.lock.hcl`. Commit this file, so that the version changes only when you run `terraform init -upgrade`.

Releases are made by the release workflow in this repository, after the tests pass, and their checksums are signed.

## Contributing

Bug reports, feature requests and pull requests are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md) for how to build and test the provider, and the [Code of Conduct](CODE_OF_CONDUCT.md).

## Support

- **Bugs and feature requests**: [GitHub issues](https://github.com/iLert/terraform-provider-ilert/issues/new/choose).
- **ilert customers**: [support@ilert.com](mailto:support@ilert.com), see [contact options](https://docs.ilert.com/knowledge-base/contact).
- **Security vulnerabilities**: please report them privately, as described in [SECURITY.md](SECURITY.md).

## License

Licensed under either of [Apache License, Version 2.0](LICENSE-APACHE) or [MIT license](LICENSE-MIT) at your option.

Unless you explicitly state otherwise, any contribution intentionally submitted for inclusion in terraform-provider-ilert by you, as defined in the Apache-2.0 license, shall be dual licensed as above, without any additional terms or conditions.
