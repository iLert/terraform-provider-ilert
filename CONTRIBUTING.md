# Contributing to terraform-provider-ilert

Thank you for helping improve the ilert Terraform provider. This guide explains how to report problems, propose changes and get a pull request merged.

Everyone taking part is expected to follow our [Code of Conduct](CODE_OF_CONDUCT.md).

## Questions and support

For questions about your ilert account or the ilert platform, contact [ilert support](https://docs.ilert.com/knowledge-base/contact). GitHub issues are for bugs and feature requests in this repository.

## Reporting bugs and requesting features

[Open an issue](https://github.com/iLert/terraform-provider-ilert/issues/new/choose) and pick the bug report or feature request template. A good bug report names the provider and Terraform versions and includes a minimal configuration and the plan or error output, with keys removed.

Do not report security vulnerabilities in issues. Follow the [security policy](SECURITY.md) instead.

## Development

### Prerequisites

- Go 1.26 or later
- [golangci-lint](https://golangci-lint.run/docs/welcome/install/) v2 (CI uses v2.16.0)
- [Terraform](https://developer.hashicorp.com/terraform/install), to try the provider and to validate the examples (CI uses 1.17.3)

### Build, test and lint

These are the checks CI runs on every pull request:

```sh
go build ./...
go test -race ./...
GOARCH=386 go test ./...   # on Linux only: the provider is also released for 32-bit platforms
go mod tidy -diff
make lint                  # golangci-lint
make vulncheck             # govulncheck
make validate-examples     # builds the provider and validates every example with it
```

CI runs the tests with both Go versions that the [Go team supports](https://go.dev/doc/devel/release#policy). To run them with another version than yours, set `GOTOOLCHAIN`, for example `GOTOOLCHAIN=go1.26.12 go test ./...`. It also builds the files of a release with [GoReleaser](https://goreleaser.com), like `goreleaser release --snapshot --clean`.

The tests need no ilert account, except for the few acceptance tests, which are skipped. `make testacc` runs those too. They create and delete resources in the account of the API key in `ILERT_API_TOKEN`, so use a test account.

### Try your changes

`make build-local` builds the provider into `bin/`. To make Terraform use it instead of the released one, save a [CLI configuration](https://developer.hashicorp.com/terraform/cli/config/config-file#development-overrides-for-provider-developers) with the path of that directory as `dev.tfrc`, which git ignores:

```hcl
provider_installation {
  dev_overrides {
    "iLert/ilert" = "/path/to/terraform-provider-ilert/bin"
  }
  direct {}
}
```

Then run Terraform with it, without `terraform init`:

```sh
export TF_CLI_CONFIG_FILE=/path/to/dev.tfrc
terraform plan
```

### Project layout

| Path | Contents |
| --- | --- |
| `ilert/provider.go` | The provider, with its arguments and the list of all resources and data sources |
| `ilert/resource_*.go`, `ilert/data_source_*.go` | One file per resource and data source |
| `ilert/registry.go` | Turns objects of the ilert API into resources, for the export of an ilert account to Terraform |
| `website/docs/` | The documentation in the Terraform Registry, one page per resource and data source |
| `examples/` | Example configurations |
| `scripts/` | Scripts that `make` and CI run |

The provider calls the ilert API through [ilert-go](https://github.com/iLert/ilert-go). A resource that needs something new from the API may need a release of ilert-go first.

## Pull requests

1. Fork the repository and create a branch from `master`.
2. Keep each pull request to one topic. Add or update tests for behavior changes, update `website/docs` and `examples`, and add an entry to `CHANGELOG.md` for user-visible changes.
3. Existing configurations and states have to keep working, and an upgrade alone should not make a plan show changes. If that cannot be avoided, call it out in the pull request, and in the changelog entry as **Upgrade note** or **Breaking**.
4. Mark arguments and attributes that hold a key, token or password as `Sensitive`, so that Terraform does not print them.
5. Use separate commits for the change with its documentation, for the tests, and for the changelog entry. Write commit subjects in the imperative mood, for example `add support windows to the support hour resource`.
6. Make sure the checks above pass, then open the pull request and fill in the template.

A maintainer reviews every pull request and merges it only after CI has passed.

## Releases

Maintainers add the dated `CHANGELOG.md` entry and merge to `master`. They then run the release workflow on `master` with that version, for example `2.32.0`: from the Actions tab, or with `gh workflow run release.yml --ref master -f version=2.32.0`.

The workflow checks that the version matches the first entry in `CHANGELOG.md` and the major version in `go.mod`, and that it was never published before. Then it runs CI, builds the provider for every platform, signs the checksums with the GPG key of the `release` environment, and creates the tag, for example `v2.32.0`, and the GitHub release on the commit it tested. GitHub notifies the [Terraform Registry](https://registry.terraform.io/providers/iLert/ilert/latest), which checks the signature and publishes the version to all users. The workflow waits until it is there.

A published version cannot be replaced: Terraform records its checksums in the [lock file](https://developer.hashicorp.com/terraform/language/files/dependency-lock) of every configuration and refuses other files. If a released version has a bug, release a new one. Do not push version tags by hand. Releases run one at a time. A release is marked as GitHub's latest release only if it is the highest version released so far.

If the last job fails, use **Re-run failed jobs**: it takes the files that are signed already, and leaves a release that exists as it is. If GitHub refuses to create the release with a 403 or 404, a workflow file has probably changed on `master` since the run started: the token of a workflow [may not release](https://docs.github.com/en/rest/releases/releases#create-a-release) the older commit then. Nothing is published yet in that case, so start a new run.

If the release is on GitHub but not in the Terraform Registry, check that the public key of the GPG key is listed under [signing keys](https://registry.terraform.io/settings/gpg-keys) there. If the registry was not notified, remove its webhook in the settings of this repository and use **Resync** on the settings page of the provider in the registry, as described in its [documentation](https://developer.hashicorp.com/terraform/registry/providers/publishing#webhooks).

## License

terraform-provider-ilert is dual-licensed under the [MIT License](LICENSE-MIT) and the [Apache License 2.0](LICENSE-APACHE). Unless you explicitly state otherwise, any contribution intentionally submitted for inclusion in terraform-provider-ilert by you, as defined in the Apache-2.0 license, shall be dual licensed as above, without any additional terms or conditions.
