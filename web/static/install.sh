#!/bin/sh
# Installs idle-terminal on macOS or Linux:
#   curl -fsSL https://pages.euiyun.com/idle-terminal/install.sh | sh
# IDLE_INSTALL_DIR changes the folder (default: ~/.local/bin).
set -eu

fail() { echo "idle-terminal: $*" >&2; exit 1; }

get() {
  if command -v curl >/dev/null 2>&1; then curl -fsSL "$1" -o "$2"
  elif command -v wget >/dev/null 2>&1; then wget -qO "$2" "$1"
  else fail "curl or wget is needed"; fi
}

main() {
  base=${IDLE_BASE_URL:-https://github.com/geniuskey/idle-terminal/releases/latest/download}
  dir=${IDLE_INSTALL_DIR:-$HOME/.local/bin}
  case $(uname -s) in
    Darwin) os=darwin ;;
    Linux) os=linux ;;
    *) fail "on Windows, run this in PowerShell: irm https://pages.euiyun.com/idle-terminal/install.ps1 | iex" ;;
  esac
  case $(uname -m) in
    x86_64 | amd64) arch=amd64 ;;
    arm64 | aarch64) arch=arm64 ;;
    *) fail "no build for $(uname -m)" ;;
  esac
  file=idle-terminal-$os-$arch.tar.gz

  tmp=$(mktemp -d)
  trap 'rm -rf "$tmp"' EXIT
  echo "Downloading $file"
  get "$base/$file" "$tmp/$file" || fail "download failed: $base/$file"
  get "$base/checksums.txt" "$tmp/checksums.txt" || fail "download failed: $base/checksums.txt"

  want=$(awk -v f="$file" '$2 == f { print $1 }' "$tmp/checksums.txt")
  if command -v sha256sum >/dev/null 2>&1; then got=$(sha256sum "$tmp/$file")
  elif command -v shasum >/dev/null 2>&1; then got=$(shasum -a 256 "$tmp/$file")
  else fail "sha256sum or shasum is needed to check the download"; fi
  [ -n "$want" ] && [ "${got%% *}" = "$want" ] || fail "checksum mismatch, nothing was installed"

  tar -xzf "$tmp/$file" -C "$tmp"
  mkdir -p "$dir"
  # Move into place so a copy that is running right now is not disturbed.
  cp "$tmp/idle-terminal" "$dir/.idle-terminal.new"
  chmod 755 "$dir/.idle-terminal.new"
  mv -f "$dir/.idle-terminal.new" "$dir/idle-terminal"

  echo "Installed $dir/idle-terminal"
  echo
  case ":$PATH:" in
    *":$dir:"*)
      echo "Start it:  idle-terminal" ;;
    *)
      case ${SHELL:-} in
        */zsh) rc="$HOME/.zshrc" ;;
        */bash) rc="$HOME/.bashrc"; [ "$os" = linux ] || rc="$HOME/.bash_profile" ;;
        *) rc="$HOME/.profile" ;;
      esac
      echo "Start it:  $dir/idle-terminal"
      echo
      echo "To start it as just \"idle-terminal\", run this once and open a new terminal:"
      case ${SHELL:-} in
        */fish) echo "  fish_add_path \"$dir\"" ;;
        *) echo "  echo 'export PATH=\"$dir:\$PATH\"' >> \"$rc\"" ;;
      esac ;;
  esac
}

main
