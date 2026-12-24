#!/usr/bin/env bash

# Checks every example with Terraform and a build of the provider.
# Usage: scripts/validate-examples.sh <directory with the provider binary>

set -euo pipefail

if [ $# -ne 1 ] || [ ! -d "$1" ]; then
  echo "Usage: $0 <directory with the provider binary>" >&2
  exit 2
fi
provider="$(cd "$1" && pwd)"
cd "$(dirname "$0")/.."

TF_CLI_CONFIG_FILE="$(mktemp)"
trap 'rm -f "$TF_CLI_CONFIG_FILE"' EXIT
export TF_CLI_CONFIG_FILE CHECKPOINT_DISABLE=1
cat > "$TF_CLI_CONFIG_FILE" <<EOF
provider_installation {
  dev_overrides {
    "iLert/ilert" = "$provider"
  }
  direct {}
}
EOF

failed=0
for example in examples/*/; do
  # get finds the modules of an example. The provider needs no init with dev_overrides.
  if output="$(terraform -chdir="$example" get 2>&1 && terraform -chdir="$example" validate 2>&1)"; then
    echo "ok      $example"
  else
    echo "FAILED  $example"
    echo "$output"
    failed=1
  fi
done
exit "$failed"
