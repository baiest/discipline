#!/bin/sh

chown -R botuser:botgroup /app/data
exec su-exec botuser "$@"