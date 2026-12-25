# Runs this service's database migrations once (Azure Container Apps job).
# The connection string comes from DATABASE_URL.
FROM migrate/migrate:v4.17.1
COPY migrations /migrations
ENTRYPOINT ["/bin/sh", "-c", "exec migrate -path=/migrations -database=\"$DATABASE_URL\" up"]
