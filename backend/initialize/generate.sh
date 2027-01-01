#!/bin/sh
set -eu
umask 077
for name in db session refresh http console signing; do
  if [ ! -s "/keys/$name" ]; then
    head -c 32 /dev/urandom | od -An -tx1 | tr -d ' \n' > "/keys/$name.tmp"
    test "$(wc -c < "/keys/$name.tmp")" -eq 64
    mv "/keys/$name.tmp" "/keys/$name"
  fi
done
# The official PostgreSQL entrypoint drops privileges before reading this file.
chmod 0444 /keys/db
