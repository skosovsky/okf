#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOWORK=off GOTOOLCHAIN=local
mkdir -p .tools
export PATH="$PWD/.tools/go/bin:$PATH"
os=$(uname -s | tr A-Z a-z)
case $(uname -m) in
  arm64|aarch64) arch=arm64 ;;
  x86_64) arch=amd64 ;;
  *) exit 2 ;;
esac
download() {
  curl --retry 3 -fsSL "$1" -o .tools/archive.tgz
  if command -v sha256sum >/dev/null; then
    echo "$2  .tools/archive.tgz" | sha256sum -c -
  else
    echo "$2  .tools/archive.tgz" | shasum -a 256 -c -
  fi
}
if ! go version 2>/dev/null | grep -q ' go1.27.5 '; then
  case "$os-$arch" in
    linux-amd64) sha=174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91 ;;
    linux-arm64) sha=6646f0fca41f88090aef3ebbfc2b93a80b33c329f16f8a140302809eea0ebbdb ;;
    *) echo 'Install Go 1.27.5 first' >&2; exit 1 ;;
  esac
  download "https://go.dev/dl/go1.27.5.linux-$arch.tar.gz" "$sha"
  tar -xzf .tools/archive.tgz -C .tools
fi
if ! .tools/golangci-lint version 2>/dev/null | grep -q 'version 2.14.0 '; then
  case "$os-$arch" in
    linux-amd64) sha=ab90aeb7b066f92a33415b638a50fe5344bbb75a0d32ad30cc248d88f81032ab ;;
    linux-arm64) sha=ee7ec5f3453d15ddf106fae5a4d6c71737712348a979d1fe9cd52ec7ea299bae ;;
    darwin-arm64) sha=5ef5f36a7147e91dc58ef9ef4d11bb7bad5ead0c76eb6c01327a73c641d1dcc3 ;;
    darwin-amd64) sha=a5667c1c3536be1740133213e1e822bfb8f0d98ea12903174d6d5f635e4ed68d ;;
    *) exit 2 ;;
  esac
  name=golangci-lint-2.14.0-$os-$arch
  download "https://github.com/golangci/golangci-lint/releases/download/v2.14.0/$name.tar.gz" "$sha"
  tar -xzf .tools/archive.tgz -C .tools --strip-components=1 "$name/golangci-lint"
fi
git --version
node --version
go mod download
go mod verify
