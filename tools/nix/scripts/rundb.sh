#!/bin/bash

# Init db
initdb

# Start postgres
pg_ctl start -o "-k '$PGHOST'"

# Create postgres user
createuser -s -r postgres

# Create databases owned by the role that will run migrations.
# `laravel_test` is the throwaway database.
createdb -O postgres laravel
createdb -O postgres laravel_test

exit 0