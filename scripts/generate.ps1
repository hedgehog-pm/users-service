$ErrorActionPreference = 'Stop'
Copy-Item internal/repository/user/queries.sql internal/generated/bob/queries.sql
try {
    go tool bobgen-psql -c bobgen.yaml
    if ($LASTEXITCODE -ne 0) { throw 'Bob generation failed' }
} finally {
    Remove-Item -LiteralPath internal/generated/bob/queries.sql
}
go tool oapi-codegen -config api/server/auth/oapi-codegen.yaml api/server/auth/openapi.yaml
if ($LASTEXITCODE -ne 0) { throw 'OpenAPI generation failed' }

New-Item -ItemType Directory -Force -Path internal/generated/api/public | Out-Null
go tool oapi-codegen -config api/server/auth/oapi-codegen-public.yaml api/server/auth/openapi.yaml
if ($LASTEXITCODE -ne 0) { throw 'Public OpenAPI generation failed' }
