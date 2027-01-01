#!/bin/sh
set -eu
db="legenz:$(cat /keys/db)@postgres:5432/nakama?sslmode=disable"
/nakama/nakama migrate up --database.address "$db"
# The socket key identifies this game to device authentication. It is public.
exec /nakama/nakama --name legenz \
  --database.address "$db" \
  --socket.server_key legenz-local \
  --socket.max_message_size_bytes 8192 \
  --session.encryption_key "$(cat /keys/session)" \
  --session.refresh_encryption_key "$(cat /keys/refresh)" \
  --session.token_expiry_sec 86400 \
  --runtime.http_key "$(cat /keys/http)" \
  --console.password "$(cat /keys/console)" \
  --console.signing_key "$(cat /keys/signing)" \
  --logger.level INFO
