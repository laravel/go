#!/usr/bin/env sh
set -eu

dir=$(go list -m -f '{{.Dir}}' go.laravel.com)
if [ -z "$dir" ]; then
    go mod download go.laravel.com
    dir=$(go list -m -f '{{.Dir}}' go.laravel.com)
fi

test -n "$dir" && test -f "$dir/docs/documentation.md" || {
    echo 'Could not locate the installed go.laravel.com documentation.' >&2
    exit 1
}
printf '%s/docs\n' "$dir"
