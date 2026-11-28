<#
.SYNOPSIS
  Read-Only HTTPS Staging & Production Smoke Verification Script for Teman Belajar (TASK-012 / D-012-09).
.DESCRIPTION
  Verifies TLS/HTTPS readiness, security headers (HSTS, strict CSP, X-Content-Type-Options),
  public portal SSR pages, Admin SSO gate enforcement, public ingress blocking of internal
  endpoints (/metrics, /api/v1/internal/*), AI Assistant status/SSE streaming, and optional
  Keycloak OIDC discovery & Moodle origin reachability.
  Read-only and non-destructive; never prints secrets, cookies, or tokens.
.NOTES
  Governance: Complies with AGENTS.md §2A, §3A, and docs/runbooks/PRODUCTION-RELEASE-GATE.md.
  Local loopback testing requires explicit -AllowLoopbackHttp and NEVER substitutes for
  staging HTTPS evidence.
#>
[CmdletBinding()]
param(
  [Parameter(Mandatory = $true)]
  [string]$PortalOrigin,
  [Parameter(Mandatory = $true)]
  [string]$AdminOrigin,
  [string]$KeycloakOrigin = "",
  [string]$MoodleOrigin = "",
  [string]$ApiOrigin = "",
  [switch]$AllowLoopbackHttp,
  [switch]$SkipAIChat,
  [ValidateRange(5, 180)]
  [int]$TimeoutSeconds = 90
)

$ErrorActionPreference = "Stop"
Set-StrictMode -Version Latest
Add-Type -AssemblyName System.Net.Http

function Normalize-Origin([string]$Value) {
  $trimmed = $Value.Trim().TrimEnd("/")
  $uri = [Uri]$trimmed
  if ($uri.Scheme -notin @("http", "https")) {
    throw "Unsupported scheme for origin '$Value': $($uri.Scheme)"
  }
  $isLoopback = $uri.IsLoopback -or $uri.Host -in @("localhost", "127.0.0.1", "::1")
  if ($uri.Scheme -eq "http") {
    if (-not ($AllowLoopbackHttp -and $isLoopback)) {
      throw "Origin '$Value' uses plain HTTP. Staging/production targets MUST use HTTPS (pass -AllowLoopbackHttp only for local loopback verification)."
    }
  }
  return [PSCustomObject]@{
    Origin     = $trimmed
    Uri        = $uri
    IsHttps    = ($uri.Scheme -eq "https")
    IsLoopback = $isLoopback
  }
}

$portal = Normalize-Origin $PortalOrigin
$admin = Normalize-Origin $AdminOrigin
$keycloak = if (-not [string]::IsNullOrWhiteSpace($KeycloakOrigin)) { Normalize-Origin $KeycloakOrigin } else { $null }
$moodle = if (-not [string]::IsNullOrWhiteSpace($MoodleOrigin)) { Normalize-Origin $MoodleOrigin } else { $null }
$api = if (-not [string]::IsNullOrWhiteSpace($ApiOrigin)) { Normalize-Origin $ApiOrigin } else { $null }

$handler = [System.Net.Http.HttpClientHandler]::new()
$handler.AllowAutoRedirect = $false
$client = [System.Net.Http.HttpClient]::new($handler)
$client.Timeout = [TimeSpan]::FromSeconds($TimeoutSeconds)

$results = [System.Collections.Generic.List[object]]::new()
$failures = 0

function Add-Check([string]$Name, [bool]$Passed, [string]$Detail) {
  if (-not $Passed) { $script:failures++ }
  $status = if ($Passed) { "PASS" } else { "FAIL" }
  $script:results.Add([PSCustomObject]@{
    Check  = $Name
    Status = $status
    Detail = $Detail
  })
}

function Invoke-Get([string]$Url) {
  $req = [System.Net.Http.HttpRequestMessage]::new([System.Net.Http.HttpMethod]::Get, $Url)
  try {
    return $client.SendAsync($req).GetAwaiter().GetResult()
  } finally {
    $req.Dispose()
  }
}

function Get-HeaderValue($Response, [string]$Name) {
  $vals = $null
  if ($Response.Headers.TryGetValues($Name, [ref]$vals)) {
    return ($vals -join ", ")
  }
  if ($Response.Content -and $Response.Content.Headers.TryGetValues($Name, [ref]$vals)) {
    return ($vals -join ", ")
  }
  return ""
}

try {
  Write-Host ("=== Teman Belajar Staging/HTTPS Verification ({0} UTC) ===" -f (Get-Date).ToUniversalTime().ToString("yyyy-MM-ddTHH:mm:ssZ"))

  # 1. Portal core SSR endpoints & security headers
  $portalChecks = @(
    @{ Path = "/healthz"; Name = "Portal /healthz" },
    @{ Path = "/"; Name = "Portal Home (/)" },
    @{ Path = "/training-programs"; Name = "Portal Catalog (/training-programs)" },
    @{ Path = "/learning-journeys"; Name = "Portal Learning Journeys" },
    @{ Path = "/assistant"; Name = "Portal AI Assistant SSR (/assistant)" },
    @{ Path = "/api/public/assistant/status"; Name = "Portal AI Status API" }
  )

  $homeResp = $null
  foreach ($chk in $portalChecks) {
    $url = $portal.Origin + $chk.Path
    try {
      $resp = Invoke-Get $url
      $code = [int]$resp.StatusCode
      if ($chk.Path -eq "/") {
        $csp = Get-HeaderValue $resp "Content-Security-Policy"
        $nosniff = Get-HeaderValue $resp "X-Content-Type-Options"
        $hsts = Get-HeaderValue $resp "Strict-Transport-Security"
        $cspOk = ($csp -match "default-src\s+'self'") -and ($csp -notmatch "unsafe-inline") -and ($csp -notmatch "unsafe-eval")
        Add-Check "Portal Strict CSP" $cspOk ("CSP=" + $(if ($csp) { $csp } else { "<missing>" }))
        Add-Check "Portal X-Content-Type-Options" ($nosniff -ieq "nosniff") ("Value=" + $(if ($nosniff) { $nosniff } else { "<missing>" }))
        if ($portal.IsHttps) {
          Add-Check "Portal HSTS Header" ($hsts -match "max-age=[1-9][0-9]{6,}") ("HSTS=" + $(if ($hsts) { $hsts } else { "<missing>" }))
        }
      }
      Add-Check $chk.Name ($code -eq 200) ("HTTP $code")
      $resp.Dispose()
    } catch {
      Add-Check $chk.Name $false ("Error: " + $_.Exception.Message)
    }
  }

  # 2. Admin SSO gate enforcement (unauthenticated request must NOT return leaked private data or 5xx)
  try {
    $adminResp = Invoke-Get ($admin.Origin + "/admin/ai-assistant")
    $code = [int]$adminResp.StatusCode
    $body = $adminResp.Content.ReadAsStringAsync().GetAwaiter().GetResult()
    $gateOk = ($code -eq 302 -or $code -eq 303 -or $code -eq 401 -or ($code -eq 200 -and ($body -match "Masuk dengan SSO|Masuk Ruang Kerja Admin")))
    $noLeak = -not ($body -match "Simpan Konfigurasi|Tambah Pengetahuan Khusus AI")
    Add-Check "Admin SSO Gate (/admin/ai-assistant)" ($gateOk -and $noLeak) ("HTTP $code, noLeak=$noLeak")
    if ($admin.IsHttps) {
      $hsts = Get-HeaderValue $adminResp "Strict-Transport-Security"
      Add-Check "Admin HSTS Header" ($hsts -match "max-age=[1-9][0-9]{6,}") ("HSTS=" + $(if ($hsts) { $hsts } else { "<missing>" }))
    }
    $adminResp.Dispose()
  } catch {
    Add-Check "Admin SSO Gate (/admin/ai-assistant)" $false ("Error: " + $_.Exception.Message)
  }

  # 3. Internal endpoint exposure check (must NOT return 200 on public portal/admin ingress)
  foreach ($blockedPath in @("/metrics", "/api/v1/internal/moodle/events")) {
    try {
      $blkResp = Invoke-Get ($portal.Origin + $blockedPath)
      $code = [int]$blkResp.StatusCode
      Add-Check ("Public Ingress Blocks " + $blockedPath) ($code -in @(401, 403, 404, 405)) ("HTTP $code")
      $blkResp.Dispose()
    } catch {
      Add-Check ("Public Ingress Blocks " + $blockedPath) $false ("Error: " + $_.Exception.Message)
    }
  }

  # 4. AI Assistant SSE streaming check (verifies reverse proxy zero-buffering)
  if (-not $SkipAIChat) {
    try {
      $payload = '{"question":"Berapa target JP tahunan ASN?","stream":true}'
      $content = [System.Net.Http.StringContent]::new($payload, [System.Text.Encoding]::UTF8, "application/json")
      $sw = [System.Diagnostics.Stopwatch]::StartNew()
      $chatResp = $client.PostAsync(($portal.Origin + "/api/public/assistant/chat"), $content).GetAwaiter().GetResult()
      $body = $chatResp.Content.ReadAsStringAsync().GetAwaiter().GetResult()
      $sw.Stop()
      $code = [int]$chatResp.StatusCode
      $ct = Get-HeaderValue $chatResp "Content-Type"
      $ok = ($code -eq 200) -and ($ct -match "text/event-stream") -and ($body -match "event:\s*delta") -and ($body -match "event:\s*done")
      Add-Check "AI Assistant SSE Streaming" $ok ("HTTP $code, CT=$ct, ElapsedMs=$($sw.ElapsedMilliseconds)")
      $chatResp.Dispose()
      $content.Dispose()
    } catch {
      Add-Check "AI Assistant SSE Streaming" $false ("Error: " + $_.Exception.Message)
    }
  }

  # 5. Optional API readiness check
  if ($api) {
    foreach ($ep in @("/api/v1/health", "/readyz")) {
      try {
        $r = Invoke-Get ($api.Origin + $ep)
        $code = [int]$r.StatusCode
        Add-Check ("API " + $ep) ($code -eq 200) ("HTTP $code")
        $r.Dispose()
      } catch {
        Add-Check ("API " + $ep) $false ("Error: " + $_.Exception.Message)
      }
    }
  }

  # 6. Optional Keycloak OIDC Discovery check
  if ($keycloak) {
    try {
      $kcUrl = $keycloak.Origin + "/realms/teman-belajar/.well-known/openid-configuration"
      $r = Invoke-Get $kcUrl
      $code = [int]$r.StatusCode
      $body = $r.Content.ReadAsStringAsync().GetAwaiter().GetResult()
      $ok = ($code -eq 200) -and ($body -match '"issuer"') -and ($body -match '"jwks_uri"')
      Add-Check "Keycloak OIDC Discovery" $ok ("HTTP $code")
      $r.Dispose()
    } catch {
      Add-Check "Keycloak OIDC Discovery" $false ("Error: " + $_.Exception.Message)
    }
  }

  # 7. Optional Moodle origin reachability check
  if ($moodle) {
    try {
      $r = Invoke-Get ($moodle.Origin + "/")
      $code = [int]$r.StatusCode
      Add-Check "Moodle Origin Reachable" ($code -in @(200, 301, 302, 303)) ("HTTP $code")
      $r.Dispose()
    } catch {
      Add-Check "Moodle Origin Reachable" $false ("Error: " + $_.Exception.Message)
    }
  }
} finally {
  $client.Dispose()
  $handler.Dispose()
}

$results | Format-Table -AutoSize
if ($portal.IsLoopback) {
  Write-Host "NOTE: Loopback verification is local functional evidence only and does NOT replace staging HTTPS sign-off (TASK-012 D-012-09)."
}
if ($failures -gt 0) {
  throw "Staging/HTTPS verification failed with $failures failing check(s)."
}
Write-Host ("PASS: All {0} verification checks succeeded." -f $results.Count)
