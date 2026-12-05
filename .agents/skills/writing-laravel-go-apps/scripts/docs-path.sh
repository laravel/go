#!/usr/bin/env sh
set -eu

go mod download go.laravel.com >&2 || true
dir=$(go list -m -f '{{.Dir}}' go.laravel.com 2>/dev/null) || dir=

if [ -z "$dir" ] || [ ! -d "$dir/docs" ]; then
    echo "docs-path.sh: go.laravel.com docs not found. Run 'go mod download' and try again." >&2
    exit 1
fi

echo "$dir/docs"
