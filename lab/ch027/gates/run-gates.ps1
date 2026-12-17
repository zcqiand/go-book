# Purpose: run the five quality gates (gofmt/vet/staticcheck/golangci-lint/go test) against a
#          Go snapshot dir, saving raw stdout per gate under raw/.
# Input:   param1 = absolute path of snapshot source dir; param2 = repo tag (saas|lab) for raw naming.
# Output:  raw/<tag>-<gate>.txt (verbatim stdout+stderr) + raw/<tag>-exit-codes.json.
# Deterministic: yes (same snapshot + same tool versions -> same output; timings vary only).
# Reuse: copy per chapter; GOFLAGS=-mod=readonly enforced here, never -mod=mod.
param(
    [Parameter(Mandatory=$true)][string]$Target,
    [Parameter(Mandatory=$true)][string]$Tag
)
$ErrorActionPreference = 'Continue'
$rawDir = Join-Path $PSScriptRoot 'raw'
if (-not (Test-Path $rawDir)) { New-Item -ItemType Directory -Force $rawDir | Out-Null }
$env:GOFLAGS = '-mod=readonly'
$gates = @(
    @{ Name='gofmt';         Exe='gofmt';         Args=@('-l','.') },
    @{ Name='go-vet';        Exe='go';            Args=@('vet','./...') },
    @{ Name='staticcheck';   Exe="$env:USERPROFILE\go\bin\staticcheck.exe";   Args=@('./...') },
    @{ Name='golangci-lint'; Exe="$env:USERPROFILE\go\bin\golangci-lint.exe"; Args=@('run','./...') },
    @{ Name='go-test';       Exe='go';            Args=@('test','./...') }
)
$exitCodes = [ordered]@{}
Push-Location $Target
foreach ($g in $gates) {
    $outFile = Join-Path $rawDir ("{0}-{1}.txt" -f $Tag, $g.Name)
    $p = Start-Process -FilePath $g.Exe -ArgumentList ($g.Args -join ' ') -NoNewWindow -Wait -PassThru -RedirectStandardOutput $outFile -RedirectStandardError "$outFile.err"
    $exitCodes[$g.Name] = $p.ExitCode
    if (Test-Path "$outFile.err") {
        $errText = Get-Content "$outFile.err" -Raw
        if ($errText) { Add-Content -Path $outFile -Value "`n--- stderr ---`n$errText" -Encoding utf8 }
        Remove-Item "$outFile.err" -Force
    }
    Write-Host ("{0} {1}: exit={2}" -f $Tag, $g.Name, $p.ExitCode)
}
Pop-Location
$exitCodes | ConvertTo-Json | Set-Content -Path (Join-Path $rawDir ("{0}-exit-codes.json" -f $Tag)) -Encoding utf8
