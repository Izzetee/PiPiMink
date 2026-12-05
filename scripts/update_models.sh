#!/bin/bash

set -e

# Triggers POST /models/update on a local PiPiMink instance.
# ADMIN_API_KEY must be exported in your shell and match the value the server was started with.
# This script does not read .env.
: "${ADMIN_API_KEY:?ADMIN_API_KEY is not set; export it in your shell}"

API_ENDPOINT="http://localhost:8080/models/update"

# The key goes to curl on stdin (-H @-), never as a command-line argument.
printf 'X-API-Key: %s\n' "$ADMIN_API_KEY" | curl -X POST \
  -H "Content-Type: application/json" \
  -H @- \
  "$API_ENDPOINT"
