# syntax=docker/dockerfile:1
# The stack's backup job (deploy/compose/backup.yaml, profile backup): deploy/backup/backup.sh with the pg_dump of
# the stack's Postgres major version, age and curl. Build from the repo root:
#   docker build -f deploy/docker/backup.Dockerfile .
FROM postgres:18
RUN apt-get update \
    && apt-get install -y --no-install-recommends age ca-certificates curl \
    && rm -rf /var/lib/apt/lists/*
COPY deploy/backup/backup.sh /usr/local/bin/backup.sh
ENTRYPOINT ["/usr/local/bin/backup.sh"]
CMD ["daily"]
