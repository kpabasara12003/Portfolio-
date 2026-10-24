#!/bin/sh
# nginx in the background, portal in the foreground.
# If the portal dies the container exits -> restart policy kicks in.
set -e

nginx -g 'daemon off;' &

exec /app/portal
