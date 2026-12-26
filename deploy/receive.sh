#!/usr/bin/env bash
# Install as the forced command for the dedicated deployment key.
set -euo pipefail
umask 077

if [[ ! ${SSH_ORIGINAL_COMMAND:-} =~ ^deploy\ ([0-9a-f]{40})$ ]]; then
  echo 'Expected deploy followed by a full Git commit ID' >&2
  exit 2
fi
revision=${BASH_REMATCH[1]}
cd /opt/tire-storage
exec 9>.deploy.lock
flock -n 9 || { echo 'A deployment is already running' >&2; exit 1; }

# Never create a fresh, empty production volume by accident.
volume=$(docker volume inspect -f '{{.Mountpoint}}' tire-storage_db-data)
db="$volume/tire-storage.db"
if [[ ! -s "$db" || ! -s .env ]]; then
  echo 'Missing database or .env' >&2
  exit 1
fi
previous=$(docker inspect -f '{{.Image}}' tire-storage-app)
docker image load --quiet
candidate=tire-storage-app:candidate
actual=$(docker image inspect -f '{{index .Config.Labels "org.opencontainers.image.revision"}}' "$candidate")
[[ "$actual" == "$revision" ]] || { echo 'Unexpected image revision' >&2; exit 1; }

# SQLite's online backup includes committed rows still in the WAL.
mkdir -p backups
sqlite3 -readonly -cmd '.timeout 10000' "$db" '.backup backups/pre-deploy.tmp'
sqlite3 backups/pre-deploy.tmp 'PRAGMA journal_mode=DELETE;' >/dev/null
[[ $(sqlite3 -readonly backups/pre-deploy.tmp 'PRAGMA quick_check;') == ok ]]
mv -f backups/pre-deploy.tmp backups/pre-deploy.db

export TIRE_IMAGE=tire-storage-app:live
activate() {
  docker image tag "$1" "$TIRE_IMAGE" &&
    docker compose -p tire-storage up -d --no-deps --no-build --pull never --wait --wait-timeout 60 app
}

docker image tag "$previous" tire-storage-app:previous
if ! activate "$candidate"; then
  echo 'Deployment failed. Checking whether the previous image can be restarted.' >&2
  # Never silently undo migrations or discard writes by restoring a database.
  before=$(sqlite3 -readonly backups/pre-deploy.db '.schema')
  after=$(sqlite3 -readonly "$db" '.schema')
  if [[ "$before" == "$after" ]]; then
    activate "$previous"
  else
    echo 'Schema changed. Manual recovery required.' >&2
  fi
  exit 1
fi
echo "Healthy release $revision"
