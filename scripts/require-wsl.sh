#!/usr/bin/env bash
set -euo pipefail

if [[ ${WSL_DISTRO_NAME:-} != ubuntu ]] || ! grep -qi microsoft /proc/sys/kernel/osrelease; then
    printf '%s\n' 'Run this command inside WSL Ubuntu (distribution: ubuntu).' >&2
    exit 1
fi

case "$PWD" in
    /mnt/e/*) ;;
    *) printf '%s\n' 'Use the checkout or worktree under /mnt/e/.' >&2; exit 1 ;;
esac
