#!/bin/sh
set -eu
# Fly mounts its persistent volume as root; give the service ownership, then drop privileges.
chown -R printer:printer /data
exec su-exec printer /usr/local/bin/print-next
