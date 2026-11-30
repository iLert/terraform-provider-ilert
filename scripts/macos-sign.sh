#!/usr/bin/env bash
#
# Signs a darwin binary with the Developer ID Application certificate and
# notarizes it with Apple, using quill (https://github.com/anchore/quill).
# Runs on Linux; no macOS host is needed.
#
# Called by GoReleaser as a build post-hook for every target, so it runs
# before the binary is archived and checksummed:
#
#   scripts/macos-sign.sh <goos> <binary path> <code signing identifier>
#
#   scripts/macos-sign.sh --check
#     only checks that the configuration is complete (used by the release
#     workflow to fail before anything is built).
#
# Configuration (environment):
#
#   MACOS_SIGN_P12          base64 of the Developer ID Application .p12
#                           (certificate, private key and chain)
#   MACOS_SIGN_PASSWORD     password of that .p12
#   MACOS_NOTARY_ISSUER_ID  App Store Connect API issuer id
#   MACOS_NOTARY_KEY_ID     App Store Connect API key id
#   MACOS_NOTARY_KEY        base64 of the App Store Connect API key (.p8)
#   MACOS_SIGN_REQUIRED     "true" in the release workflow: missing
#                           configuration is an error instead of a skip
#
# Behaviour:
#   - non-darwin binaries are left untouched;
#   - MACOS_SIGN_REQUIRED=true and any variable empty: fail, naming them;
#   - otherwise nothing configured at all: skip signing (local and snapshot
#     builds), the binary keeps the Go linker's ad-hoc signature;
#   - partially configured: fail, a half-configured release is a mistake;
#   - signing or notarization failing, rejected or timing out: fail.

set -euo pipefail

readonly VARS=(
  MACOS_SIGN_P12
  MACOS_SIGN_PASSWORD
  MACOS_NOTARY_ISSUER_ID
  MACOS_NOTARY_KEY_ID
  MACOS_NOTARY_KEY
)

# Prints "configured", "unconfigured", or fails naming the missing variables.
check_config() {
  local missing=() name
  for name in "${VARS[@]}"; do
    if [[ -z "${!name:-}" ]]; then
      missing+=("$name")
    fi
  done

  if [[ ${#missing[@]} -eq 0 ]]; then
    echo configured
    return 0
  fi

  if [[ "${MACOS_SIGN_REQUIRED:-}" != "true" && ${#missing[@]} -eq ${#VARS[@]} ]]; then
    echo unconfigured
    return 0
  fi

  echo "macOS signing: missing configuration: ${missing[*]}" >&2
  echo "macOS signing: set these repository secrets (see the release workflow) or, for a local build, unset all of them" >&2
  return 1
}

if [[ "${1:-}" == "--check" ]]; then
  state=$(check_config)
  echo "macOS signing: $state"
  exit 0
fi

if [[ $# -ne 3 ]]; then
  echo "usage: $0 <goos> <binary path> <identifier> | --check" >&2
  exit 2
fi

goos=$1
binary=$2
identifier=$3

if [[ "$goos" != "darwin" ]]; then
  exit 0
fi

state=$(check_config)
if [[ "$state" == "unconfigured" ]]; then
  echo "macOS signing: not configured, leaving $binary unsigned"
  exit 0
fi

if ! command -v quill >/dev/null 2>&1; then
  echo "macOS signing: quill is not installed" >&2
  exit 1
fi

# Secrets reach quill through the environment only, never as arguments, so
# they cannot show up in a process list or in GoReleaser's hook log.
QUILL_SIGN_PASSWORD="$MACOS_SIGN_PASSWORD" \
QUILL_NOTARY_ISSUER="$MACOS_NOTARY_ISSUER_ID" \
QUILL_NOTARY_KEY_ID="$MACOS_NOTARY_KEY_ID" \
  quill sign-and-notarize "$binary" \
    --p12 env:MACOS_SIGN_P12 \
    --notary-key env:MACOS_NOTARY_KEY \
    --identity "$identifier" \
    --wait

echo "macOS signing: signed and notarized $binary as $identifier"
