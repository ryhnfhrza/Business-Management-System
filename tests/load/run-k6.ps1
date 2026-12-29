[CmdletBinding()]
param(
    [Parameter(Mandatory = $false)]
    [ValidateSet(
        'health-check',
        'authentication',
        'dashboard',
        'finance',
        'products',
        'reports',
        'pos-sales',
        'mixed-workload',
        'rate-limit'
    )]
    [string]$Scenario = 'health-check',

    [Parameter(Mandatory = $false)]
    [ValidateSet('5vu', '10vu', '25vu', '50vu', '100vu')]
    [string]$Stage = '5vu',

    [Parameter(Mandatory = $false)]
    [string]$TargetUrl = 'http://127.0.0.1:18088',

    [Parameter(Mandatory = $false)]
    [string]$AllowedStagingUrl = '',

    [Parameter(Mandatory = $false)]
    [switch]$AllowWriteBenchmark,

    [Parameter(Mandatory = $false)]
    [switch]$ConfirmHighLoad,

    [Parameter(Mandatory = $false)]
    [string]$EnvFile = ''
)

$ErrorActionPreference = 'Stop'

$K6Image = 'grafana/k6:0.55.0'
$ExpectedDbName = 'business_management_test'
$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$RepoRoot = Resolve-Path (Join-Path $ScriptDir '..\..')
$ResultsDir = Join-Path $ScriptDir 'results'

if ([string]::IsNullOrWhiteSpace($EnvFile)) {
    $EnvFile = Join-Path $RepoRoot '.env.test'
}

function Fail-Guard {
    param([string]$Message)
    Write-Error "LOAD TEST GUARD BLOCKED: $Message"
    exit 1
}

# 1. Enforce strict .env.test usage (never fallback to .env)
if (-not (Test-Path -LiteralPath $EnvFile)) {
    Fail-Guard "Environment file not found: $EnvFile. Copy .env.test.example or create .env.test. Never fallback to .env."
}

$EnvLeaf = Split-Path -Leaf $EnvFile
if ($EnvLeaf -eq '.env' -or $EnvLeaf -like '*.prod*' -or $EnvLeaf -like '*.production*') {
    Fail-Guard "Refusing to load environment file '$EnvLeaf'."
}

$EnvVars = @{}
foreach ($line in Get-Content -LiteralPath $EnvFile) {
    $trimmed = $line.Trim()
    if ([string]::IsNullOrWhiteSpace($trimmed) -or $trimmed.StartsWith('#')) {
        continue
    }
    $eqIndex = $trimmed.IndexOf('=')
    if ($eqIndex -lt 1) {
        continue
    }
    $key = $trimmed.Substring(0, $eqIndex).Trim()
    $val = $trimmed.Substring($eqIndex + 1).Trim().Trim('"').Trim("'")
    $EnvVars[$key] = $val
}

# 2. Validate APP_ENV=test and TEST_DATABASE_URL points strictly to business_management_test
$AppEnv = if ($EnvVars.ContainsKey('APP_ENV')) { $EnvVars['APP_ENV'] } else { $env:APP_ENV }
if ($AppEnv -ne 'test') {
    Fail-Guard "APP_ENV must be 'test' (got '$AppEnv'). Refusing to run against non-test environment."
}

$TestDbUrl = if ($EnvVars.ContainsKey('TEST_DATABASE_URL')) { $EnvVars['TEST_DATABASE_URL'] } else { $env:TEST_DATABASE_URL }
if ([string]::IsNullOrWhiteSpace($TestDbUrl)) {
    Fail-Guard "TEST_DATABASE_URL is required in $EnvFile."
}

if ($TestDbUrl -notmatch "(?i)(^|/|db=|dbname=)$([regex]::Escape($ExpectedDbName))(\?|$|&)") {
    Fail-Guard "TEST_DATABASE_URL must target database '$ExpectedDbName'."
}

# 3. Validate TargetUrl is localhost/127.0.0.1 or explicitly allowed staging URL
try {
    $ParsedUri = [System.Uri]$TargetUrl
} catch {
    Fail-Guard "Invalid TargetUrl: $TargetUrl"
}

$TargetHost = $ParsedUri.Host.ToLowerInvariant()
$IsLocalhost = ($TargetHost -eq '127.0.0.1' -or $TargetHost -eq 'localhost')
$IsAllowedStaging = (-not [string]::IsNullOrWhiteSpace($AllowedStagingUrl)) -and ($TargetUrl.TrimEnd('/') -eq $AllowedStagingUrl.TrimEnd('/'))

if (-not $IsLocalhost -and -not $IsAllowedStaging) {
    Fail-Guard "Target host '$TargetHost' is not localhost/127.0.0.1 and does not match -AllowedStagingUrl. Public/production targets are forbidden."
}

# 4. Guard high-load and write scenarios
if ($Stage -eq '100vu' -and -not $ConfirmHighLoad) {
    Fail-Guard "Stage '100vu' requires explicit -ConfirmHighLoad switch."
}

if ($Scenario -eq 'pos-sales' -and -not $AllowWriteBenchmark) {
    Fail-Guard "Scenario 'pos-sales' mutates test data and requires explicit -AllowWriteBenchmark switch."
}

# 5. Check Scenario file exists
$ScenarioFile = Join-Path $ScriptDir "scenarios\$Scenario.js"
if (-not (Test-Path -LiteralPath $ScenarioFile)) {
    Fail-Guard "Scenario file not found: $ScenarioFile"
}

if (-not (Test-Path -LiteralPath $ResultsDir)) {
    New-Item -ItemType Directory -Path $ResultsDir -Force | Out-Null
}

# 6. Pre-flight backend health check on host TargetUrl
$HealthUrl = "$($TargetUrl.TrimEnd('/'))/api/v1/health"
Write-Host "Checking backend health at $HealthUrl ..."
try {
    $HealthResp = Invoke-RestMethod -Uri $HealthUrl -Method Get -TimeoutSec 5
} catch {
    Fail-Guard "Backend health check failed at $HealthUrl. Ensure test backend is running with APP_ENV=test and database=$ExpectedDbName. Error: $($_.Exception.Message)"
}

$HealthData = if ($HealthResp.data) { $HealthResp.data } else { $HealthResp }
if ($HealthData.status -ne 'ok') {
    Fail-Guard "Backend health status is '$($HealthData.status)', expected 'ok'."
}
if ($HealthData.env -ne 'test') {
    Fail-Guard "Backend reported env='$($HealthData.env)', expected 'test'. Aborting!"
}
if ($HealthData.database -ne 'connected') {
    Fail-Guard "Backend reported database='$($HealthData.database)', expected 'connected'."
}

Write-Host "Backend health verified: status=$($HealthData.status), env=$($HealthData.env), database=$($HealthData.database)"
if ($HealthData.db_pool) {
    Write-Host "Pre-test DBPool: $($HealthData.db_pool | ConvertTo-Json -Compress)"
}

# 7. Translate localhost/127.0.0.1 for Docker container -> Windows host
$ContainerBaseUrl = $TargetUrl.TrimEnd('/')
if ($IsLocalhost) {
    $ContainerBaseUrl = $ContainerBaseUrl -replace '://(127\.0\.0\.1|localhost)', '://host.docker.internal'
}

# 8. Optional Docker stats pre-flight snapshot
$Timestamp = Get-Date -Format 'yyyyMMdd-HHmmss'
$DockerStatsFile = Join-Path $ResultsDir "$Scenario-$Stage-$Timestamp-docker-stats.txt"
$HasDockerStats = $false
try {
    $PreStats = docker stats --no-stream --format "table {{.Name}}\t{{.CPUPerc}}\t{{.MemUsage}}\t{{.NetIO}}\t{{.PIDs}}" 2>$null
    if ($LASTEXITCODE -eq 0 -and $PreStats) {
        "=== PRE-TEST DOCKER STATS ($Timestamp) ===" | Out-File -FilePath $DockerStatsFile -Encoding utf8
        $PreStats | Out-File -FilePath $DockerStatsFile -Append -Encoding utf8
        $HasDockerStats = $true
    }
} catch {
    # Ignore if no running containers or docker stats unavailable
}

# 9. Run pinned Grafana k6 Docker image
$ScriptsMount = "${ScriptDir}:/scripts"
$ResultsMount = "${ResultsDir}:/results"
$SummaryOutPath = "/results/$Scenario-$Stage-$Timestamp-summary.json"

$DockerArgs = @(
    'run', '--rm',
    '--add-host=host.docker.internal:host-gateway',
    '-v', $ScriptsMount,
    '-v', $ResultsMount,
    '-e', "APP_ENV=test",
    '-e', "EXPECTED_DB_NAME=$ExpectedDbName",
    '-e', "BASE_URL=$ContainerBaseUrl",
    '-e', "STAGE=$Stage",
    '-e', "SCENARIO_NAME=$Scenario",
    '-e', "SUMMARY_OUTPUT=$SummaryOutPath"
)

if (-not [string]::IsNullOrWhiteSpace($AllowedStagingUrl)) {
    $DockerArgs += @('-e', "ALLOWED_STAGING_URL=$AllowedStagingUrl")
}
if ($AllowWriteBenchmark) {
    $DockerArgs += @('-e', 'ALLOW_WRITE_BENCHMARK=true')
}
if ($ConfirmHighLoad) {
    $DockerArgs += @('-e', 'CONFIRM_HIGH_LOAD=true')
}

$DockerArgs += @($K6Image, 'run', "/scripts/scenarios/$Scenario.js")

$PoolSampleFile = Join-Path $ResultsDir "$Scenario-$Stage-$Timestamp-dbpool-samples.jsonl"
$ResSampleFile = Join-Path $ResultsDir "$Scenario-$Stage-$Timestamp-resource-samples.jsonl"
$BackendPid = $null
try {
    $c = Get-NetTCPConnection -LocalPort $ParsedUri.Port -State Listen -ErrorAction SilentlyContinue | Select-Object -First 1
    if ($c) { $BackendPid = $c.OwningProcess }
} catch {}

$SamplerJob = Start-Job -ScriptBlock {
    param($Url, $PoolOutFile, $ResOutFile, $ApiPid)
    $tick = 0
    while ($true) {
        $ts = (Get-Date).ToUniversalTime().ToString('o')
        try {
            $resp = Invoke-RestMethod -Uri $Url -Method Get -TimeoutSec 2
            $d = if ($resp.data) { $resp.data } else { $resp }
            if ($d.db_pool) {
                $entry = [ordered]@{
                    ts = $ts
                    max_open_connections = $d.db_pool.max_open_connections
                    open_connections = $d.db_pool.open_connections
                    in_use = $d.db_pool.in_use
                    idle = $d.db_pool.idle
                    wait_count = $d.db_pool.wait_count
                    wait_duration_ms = $d.db_pool.wait_duration_ms
                }
                ($entry | ConvertTo-Json -Compress) | Out-File -FilePath $PoolOutFile -Append -Encoding utf8
            }
        } catch {
            # Ignore transient sampler errors
        }
        if (($tick % 2) -eq 0) {
            try {
                $mysqlLine = docker stats --no-stream --format "{{.CPUPerc}}|{{.MemUsage}}" kasir_mysql 2>$null
                $apiCpu = $null; $apiWsMb = $null
                if ($ApiPid) {
                    $p = Get-Process -Id $ApiPid -ErrorAction SilentlyContinue
                    if ($p) {
                        $apiCpu = [math]::Round($p.CPU, 2)
                        $apiWsMb = [math]::Round($p.WorkingSet64 / 1MB, 2)
                    }
                }
                $rEntry = [ordered]@{
                    ts = $ts
                    api_cpu_s = $apiCpu
                    api_ws_mb = $apiWsMb
                    mysql_stats = $mysqlLine
                }
                ($rEntry | ConvertTo-Json -Compress) | Out-File -FilePath $ResOutFile -Append -Encoding utf8
            } catch {}
        }
        $tick++
        Start-Sleep -Seconds 2
    }
} -ArgumentList $HealthUrl, $PoolSampleFile, $ResSampleFile, $BackendPid

Write-Host "Running k6 ($K6Image): scenario=$Scenario stage=$Stage target=$ContainerBaseUrl"
& docker @DockerArgs
$K6ExitCode = $LASTEXITCODE

Stop-Job -Job $SamplerJob -ErrorAction SilentlyContinue
Remove-Job -Job $SamplerJob -Force -ErrorAction SilentlyContinue
if (Test-Path -LiteralPath $PoolSampleFile) {
    $samples = Get-Content -LiteralPath $PoolSampleFile | ForEach-Object { $_ | ConvertFrom-Json }
    if ($samples.Count -gt 0) {
        $peakOpen = ($samples | Measure-Object -Property open_connections -Maximum).Maximum
        $peakInUse = ($samples | Measure-Object -Property in_use -Maximum).Maximum
        $maxWaitCount = ($samples | Measure-Object -Property wait_count -Maximum).Maximum
        $maxWaitMs = ($samples | Measure-Object -Property wait_duration_ms -Maximum).Maximum
        Write-Host "DBPool Periodic Samples ($($samples.Count) samples): peak_open=$peakOpen, peak_in_use=$peakInUse, max_wait_count=$maxWaitCount, max_wait_duration_ms=$maxWaitMs"
    }
}

# 10. Post-test Docker stats & DBPool snapshot
try {
    $PostHealth = Invoke-RestMethod -Uri $HealthUrl -Method Get -TimeoutSec 5
    $PostHealthData = if ($PostHealth.data) { $PostHealth.data } else { $PostHealth }
    if ($PostHealthData.db_pool) {
        $PoolJson = $PostHealthData.db_pool | ConvertTo-Json -Compress
        Write-Host "Post-test DBPool: $PoolJson"
        if ($HasDockerStats) {
            "" | Out-File -FilePath $DockerStatsFile -Append -Encoding utf8
            "=== POST-TEST DB POOL ===" | Out-File -FilePath $DockerStatsFile -Append -Encoding utf8
            $PoolJson | Out-File -FilePath $DockerStatsFile -Append -Encoding utf8
        }
    }
} catch {
    # Best effort
}
if ($HasDockerStats) {
    try {
        $PostStats = docker stats --no-stream --format "table {{.Name}}\t{{.CPUPerc}}\t{{.MemUsage}}\t{{.NetIO}}\t{{.PIDs}}" 2>$null
        if ($LASTEXITCODE -eq 0 -and $PostStats) {
            "" | Out-File -FilePath $DockerStatsFile -Append -Encoding utf8
            "=== POST-TEST DOCKER STATS ($(Get-Date -Format 'yyyyMMdd-HHmmss')) ===" | Out-File -FilePath $DockerStatsFile -Append -Encoding utf8
            $PostStats | Out-File -FilePath $DockerStatsFile -Append -Encoding utf8
        }
    } catch {
        # Best effort
    }
}

if ($K6ExitCode -ne 0) {
    Write-Warning "k6 exited with code $K6ExitCode (thresholds or checks may have failed). Check $ResultsDir for summary."
    exit $K6ExitCode
}

Write-Host "Load test completed successfully. Summary written inside $ResultsDir."
exit 0
