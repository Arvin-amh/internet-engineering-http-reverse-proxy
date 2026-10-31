#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
mkdir -p .secrets
if [ ! -f .secrets/jwt.key ]; then
    umask 077
    openssl rand -hex 32 > .secrets/jwt.key
fi
# Compose mounts this file for the unprivileged container user.
chmod 700 .secrets
chmod 644 .secrets/jwt.key
