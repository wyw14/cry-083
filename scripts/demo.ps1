$ErrorActionPreference = 'Stop'
$base = if ($env:SIGNALGUARD_URL) { $env:SIGNALGUARD_URL } else { 'http://localhost:8080' }
$loginBody = @{ tenant_id = 'demo-tenant'; email = 'admin@example.local'; password = 'SensorDemo2026!' } | ConvertTo-Json
$tokens = Invoke-RestMethod -Method Post -Uri "$base/api/v1/auth/login" -ContentType 'application/json' -Body $loginBody
$headers = @{ Authorization = "Bearer $($tokens.access_token)"; 'X-Request-ID' = 'demo-request' }
Invoke-RestMethod -Method Get -Uri "$base/readyz"
Write-Host "Authenticated demo tenant. Access token expires at $($tokens.access_expires_at)."
Write-Host "Use the documented quality score endpoint after ingesting an event-time window."
