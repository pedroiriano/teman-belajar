<#
.SYNOPSIS
  Automated Backup & Checksum Verification Script for Teman Belajar (TASK-012 + ADR-024).
.DESCRIPTION
  Creates timestamped logical dumps of Portal PostgreSQL, Moodle PostgreSQL, and
  AI Vector PostgreSQL (ai-db / pgvector) plus Ollama model inventory inside an
  untracked backup directory, computes SHA-256 manifests, and optionally executes
  a non-destructive restore drill into temporary scratch databases to verify backup
  integrity without touching live data.
.NOTES
  Governance: Complies with AGENTS.md §3A (never drops live databases, never
  touches Docker volumes, never prints secrets).
#>
[CmdletBinding()]
param(
  [ValidateSet("backup", "verify-restore")]
  [string]$Action = "backup",
  [string]$BackupRoot = "tmp/backups",
  [string]$BackupDir = ""
)

$ErrorActionPreference = "Stop"
Set-StrictMode -Version Latest

function Test-ContainerRunning([string]$Name) {
  $state = docker inspect -f "{{.State.Running}}" $Name 2>$null
  return ($state -eq "true")
}

function Assert-ContainerRunning([string]$Name) {
  if (-not (Test-ContainerRunning $Name)) {
    throw "Container '$Name' is not running. Start the Teman Belajar stack first."
  }
}

Assert-ContainerRunning "teman-belajar-portal-db-1"
Assert-ContainerRunning "teman-belajar-moodle-db-1"
$hasAIDB = Test-ContainerRunning "teman-belajar-ai-db-1"
$hasOllama = Test-ContainerRunning "teman-belajar-ollama-1"

if ($Action -eq "backup") {
  $stamp = Get-Date -Format "yyyyMMdd-HHmmss"
  $target = Join-Path $BackupRoot "tb-backup-$stamp"
  New-Item -ItemType Directory -Force -Path $target | Out-Null

  $portalDump = Join-Path $target "portal-db.sql"
  $moodleDump = Join-Path $target "moodle-db.sql"
  $aiDump = Join-Path $target "ai-db.sql"
  $ollamaManifest = Join-Path $target "ollama-models.txt"
  $invPath = Join-Path $target "invariants.txt"
  $manifestPath = Join-Path $target "SHA256SUMS.txt"

  $filesToHash = @($portalDump, $moodleDump, $invPath)

  Write-Host "[1/6] Dumping Portal PostgreSQL..."
  docker exec teman-belajar-portal-db-1 sh -c 'pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" --no-owner --no-privileges' | Out-File -FilePath $portalDump -Encoding utf8

  Write-Host "[2/6] Dumping Moodle PostgreSQL..."
  docker exec teman-belajar-moodle-db-1 sh -c 'pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" --no-owner --no-privileges' | Out-File -FilePath $moodleDump -Encoding utf8

  if ($hasAIDB) {
    Write-Host "[3/6] Dumping AI Vector PostgreSQL (ai-db / pgvector)..."
    docker exec teman-belajar-ai-db-1 sh -c 'pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" --no-owner --no-privileges' | Out-File -FilePath $aiDump -Encoding utf8
    $filesToHash += $aiDump
  } else {
    Write-Host "[3/6] Skipping ai-db dump (container not running)."
  }

  if ($hasOllama) {
    Write-Host "[4/6] Capturing Ollama installed model manifest..."
    docker exec teman-belajar-ollama-1 ollama list | Out-File -FilePath $ollamaManifest -Encoding utf8
    $filesToHash += $ollamaManifest
  } else {
    Write-Host "[4/6] Skipping Ollama manifest (container not running)."
  }

  Write-Host "[5/6] Capturing row-count invariants..."
  $portalCounts = 'SELECT table_name, (xpath(''/row/cnt/text()'', query_to_xml(format(''SELECT count(*) AS cnt FROM %I.%I'', table_schema, table_name), false, true, '''')))[1]::text::int AS row_count FROM information_schema.tables WHERE table_schema = ''public'' ORDER BY table_name;' | docker exec -i teman-belajar-portal-db-1 sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -t -A'
  $invLines = @("=== portal-db ===")
  $invLines += $portalCounts
  if ($hasAIDB) {
    $aiCounts = 'SELECT source_type || ''|'' || COUNT(*) || ''|'' || COUNT(*) FILTER (WHERE embedding IS NOT NULL) FROM ai_document_chunks GROUP BY source_type ORDER BY source_type;' | docker exec -i teman-belajar-ai-db-1 sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -t -A'
    $invLines += "=== ai-db (source_type|chunks|embedded) ==="
    $invLines += $aiCounts
  }
  $invLines | Out-File -FilePath $invPath -Encoding utf8

  Write-Host "[6/6] Computing SHA-256 checksums..."
  $lines = @()
  foreach ($f in $filesToHash) {
    $hash = (Get-FileHash -Path $f -Algorithm SHA256).Hash.ToLowerInvariant()
    $lines += "$hash  $(Split-Path $f -Leaf)"
  }
  $lines | Out-File -FilePath $manifestPath -Encoding ascii

  Write-Host "Backup complete: $target"
  Get-Content $manifestPath
  exit 0
}

if ($Action -eq "verify-restore") {
  if ([string]::IsNullOrWhiteSpace($BackupDir)) {
    $latest = Get-ChildItem -Path $BackupRoot -Directory -Filter "tb-backup-*" | Sort-Object Name -Descending | Select-Object -First 1
    if (-not $latest) { throw "No backup directory found under '$BackupRoot'. Run -Action backup first." }
    $BackupDir = $latest.FullName
  }
  $manifestPath = Join-Path $BackupDir "SHA256SUMS.txt"
  if (-not (Test-Path $manifestPath)) { throw "Missing checksum manifest: $manifestPath" }

  Write-Host "[1/4] Verifying SHA-256 manifest in $BackupDir..."
  foreach ($line in Get-Content $manifestPath) {
    if ([string]::IsNullOrWhiteSpace($line)) { continue }
    $parts = $line -split '\s+', 2
    $expected = $parts[0].Trim().ToLowerInvariant()
    $file = Join-Path $BackupDir $parts[1].Trim()
    $actual = (Get-FileHash -Path $file -Algorithm SHA256).Hash.ToLowerInvariant()
    if ($actual -ne $expected) {
      throw "Checksum mismatch on $file (expected $expected, got $actual)"
    }
  }
  Write-Host "Checksums OK."

  $stampSuffix = Get-Date -Format 'HHmmss'
  $scratchDB = "tb_restore_drill_$stampSuffix"
  $portalDump = Join-Path $BackupDir "portal-db.sql"
  Write-Host "[2/4] Performing non-destructive restore drill for portal-db into '$scratchDB'..."
  try {
    "CREATE DATABASE $scratchDB;" | docker exec -i teman-belajar-portal-db-1 sh -c 'psql -U "$POSTGRES_USER" -d postgres -v ON_ERROR_STOP=1' | Out-Null
    Get-Content -Raw -Path $portalDump | docker exec -i teman-belajar-portal-db-1 sh -c "psql -U `"`$POSTGRES_USER`" -d $scratchDB -q" | Out-Null
    $tableCount = "SELECT count(*) FROM information_schema.tables WHERE table_schema='public';" | docker exec -i teman-belajar-portal-db-1 sh -c "psql -U `"`$POSTGRES_USER`" -d $scratchDB -t -A"
    Write-Host "[3/4] Portal DB restore drill verified: $tableCount public tables restored into '$scratchDB'."
  } finally {
    "DROP DATABASE IF EXISTS $scratchDB;" | docker exec -i teman-belajar-portal-db-1 sh -c 'psql -U "$POSTGRES_USER" -d postgres' | Out-Null
  }

  $aiDump = Join-Path $BackupDir "ai-db.sql"
  if ($hasAIDB -and (Test-Path $aiDump)) {
    $scratchAI = "tb_ai_restore_drill_$stampSuffix"
    Write-Host "[4/4] Performing non-destructive restore drill for ai-db (pgvector) into '$scratchAI'..."
    try {
      "CREATE DATABASE $scratchAI;" | docker exec -i teman-belajar-ai-db-1 sh -c 'psql -U "$POSTGRES_USER" -d postgres -v ON_ERROR_STOP=1' | Out-Null
      Get-Content -Raw -Path $aiDump | docker exec -i teman-belajar-ai-db-1 sh -c "psql -U `"`$POSTGRES_USER`" -d $scratchAI -q" | Out-Null
      $aiStats = "SELECT COUNT(*) || ' chunks (' || COUNT(*) FILTER (WHERE embedding IS NOT NULL) || ' embedded)' FROM ai_document_chunks;" | docker exec -i teman-belajar-ai-db-1 sh -c "psql -U `"`$POSTGRES_USER`" -d $scratchAI -t -A"
      Write-Host "AI Vector DB restore drill verified: $aiStats restored into '$scratchAI'."
    } finally {
      "DROP DATABASE IF EXISTS $scratchAI;" | docker exec -i teman-belajar-ai-db-1 sh -c 'psql -U "$POSTGRES_USER" -d postgres' | Out-Null
    }
  } else {
    Write-Host "[4/4] Skipping ai-db restore drill (dump or container not present)."
  }

  Write-Host "Drill completed cleanly with zero impact on live databases."
}
