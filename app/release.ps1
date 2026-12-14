<#
.SYNOPSIS
  Builds a signed release APK and publishes it as GitHub Release app-vX.Y.Z, in one step.

.DESCRIPTION
  1. Checks the version is higher than the latest published app release.
  2. Checks app/ has no uncommitted changes and HEAD is pushed.
  3. Asks for the keystore password (never stored, never echoed).
  4. Builds from scratch: gradlew clean :androidApp:assembleRelease -PappVersionName=X.Y.Z
  5. Verifies the APK: version name/code and that it is signed with YOUR keystore
     (certificate SHA-256 must match), so a debug- or wrongly-signed APK can never be published.
  6. Creates the release with the APK attached (pass -Ask to confirm first).

.EXAMPLE
  .\release.cmd -Version 0.1.0      (wrapper that bypasses the execution policy for this run only)
  ./release.ps1 -Version 0.1.0
  ./release.ps1 -Version 0.2.0 -NotesFile notes.md
#>
param(
    [Parameter(Mandatory = $true)][string]$Version,
    [string]$Notes,
    [string]$NotesFile,
    [string]$Keystore = $(if ($env:DISCIPLINE_KEYSTORE) { $env:DISCIPLINE_KEYSTORE } else { Join-Path $HOME 'keys\discipline-release.jks' }),
    [string]$KeyAlias = $(if ($env:DISCIPLINE_KEY_ALIAS) { $env:DISCIPLINE_KEY_ALIAS } else { 'discipline' }),
    [switch]$SeparateKeyPassword,
    # Encrypted with Windows DPAPI: only this Windows user on this PC can read it. Outside the repo.
    [string]$PasswordFile = (Join-Path $HOME 'keys\discipline-release.pass.xml'),
    [switch]$ForgetPassword,
    [switch]$AllowDirty,
    # Ask "Publish ...? (y/N)" before creating the release. Off by default: every check above already passed.
    [switch]$Ask
)

$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot

function Fail([string]$msg) { Write-Host "ERROR: $msg" -ForegroundColor Red; exit 1 }
function Step([string]$msg) { Write-Host "==> $msg" -ForegroundColor Cyan }
function VersionCode([string]$v) { $p = $v.Split('.') | ForEach-Object { [int]$_ }; return $p[0] * 10000 + $p[1] * 100 + $p[2] }
function Plain([Security.SecureString]$s) {
    $b = [Runtime.InteropServices.Marshal]::SecureStringToBSTR($s)
    try { return [Runtime.InteropServices.Marshal]::PtrToStringBSTR($b) } finally { [Runtime.InteropServices.Marshal]::ZeroFreeBSTR($b) }
}

# --- Tools -----------------------------------------------------------------
if (-not $env:JAVA_HOME) { $env:JAVA_HOME = 'C:\Program Files\Android\Android Studio\jbr' }
$keytool = Join-Path $env:JAVA_HOME 'bin\keytool.exe'
if (-not (Test-Path $keytool)) { Fail "keytool not found; set JAVA_HOME (tried $keytool)" }
$sdk = if ($env:ANDROID_HOME) { $env:ANDROID_HOME } else { Join-Path $env:LOCALAPPDATA 'Android\Sdk' }
$buildTools = Get-ChildItem (Join-Path $sdk 'build-tools') -Directory -ErrorAction SilentlyContinue | Sort-Object { [version]($_.Name -replace '[^0-9.].*$', '') } | Select-Object -Last 1
if (-not $buildTools) { Fail "Android build-tools not found under $sdk" }
$apksigner = Join-Path $buildTools.FullName 'apksigner.bat'
$aapt = Join-Path $buildTools.FullName 'aapt.exe'
if (-not (Get-Command gh -ErrorAction SilentlyContinue)) { Fail 'GitHub CLI (gh) not found' }
gh auth status *> $null; if ($LASTEXITCODE -ne 0) { Fail 'gh is not logged in: run gh auth login' }

# --- Version ---------------------------------------------------------------
if ($Version -notmatch '^\d+\.\d+\.\d+$') { Fail "Version must look like 1.2.3 (got '$Version')" }
$tag = "app-v$Version"
$code = VersionCode $Version
$published = gh release list --limit 100 --json tagName -q '.[].tagName' | Where-Object { $_ -match '^app-v\d+\.\d+\.\d+$' }
if ($published -contains $tag) { Fail "$tag is already published" }
$latest = $published | Sort-Object { VersionCode ($_ -replace '^app-v', '') } | Select-Object -Last 1
if ($latest -and (VersionCode ($latest -replace '^app-v', '')) -ge $code) { Fail "$Version must be higher than the latest release $latest" }
Step "Releasing $tag (version code $code; latest published: $(if ($latest) { $latest } else { 'none' }))"

# --- Git state -------------------------------------------------------------
$dirty = git status --porcelain -- .
$head = (git rev-parse HEAD).Trim()
$branch = (git rev-parse --abbrev-ref HEAD).Trim()
$pushed = git branch -r --contains $head
if (-not $AllowDirty) {
    if ($dirty) { Fail "app/ has uncommitted changes (commit them or pass -AllowDirty)" }
    if (-not $pushed) { Fail "HEAD $($head.Substring(0,7)) is not pushed (push it or pass -AllowDirty)" }
}
if ($branch -ne 'master') { Write-Host "WARNING: building from branch '$branch', not master" -ForegroundColor Yellow }

# --- Keystore --------------------------------------------------------------
if (-not (Test-Path $Keystore)) { Fail "Keystore not found: $Keystore (pass -Keystore)" }
if ($ForgetPassword -and (Test-Path $PasswordFile)) { Remove-Item $PasswordFile; Write-Host 'Saved password removed' }
$savedPass = $false
if (Test-Path $PasswordFile) {
    try { $storePass = Plain (Import-Clixml $PasswordFile); $savedPass = $true; Write-Host "Using saved password ($PasswordFile)" }
    catch { Write-Host 'Saved password unreadable; asking again' -ForegroundColor Yellow }
}
if (-not $savedPass) { $storePass = Plain (Read-Host "Keystore password" -AsSecureString) }
$keyPass = if ($SeparateKeyPassword) { Plain (Read-Host "Key password" -AsSecureString) } else { $storePass }

$env:DISCIPLINE_KEYSTORE = (Resolve-Path $Keystore).Path
$env:DISCIPLINE_KEY_ALIAS = $KeyAlias
$env:DISCIPLINE_KEYSTORE_PASSWORD = $storePass
$env:DISCIPLINE_KEY_PASSWORD = $keyPass
try {
    $ksInfo = & $keytool '-J-Duser.language=en' -list -v -keystore $env:DISCIPLINE_KEYSTORE -alias $KeyAlias -storepass:env DISCIPLINE_KEYSTORE_PASSWORD 2>&1 | Out-String
    if ($LASTEXITCODE -ne 0) {
        if ($savedPass) { Remove-Item $PasswordFile -ErrorAction SilentlyContinue }
        Fail "Could not open the keystore (wrong password or alias '$KeyAlias')"
    }
    if (-not $savedPass -and -not $SeparateKeyPassword) {
        if ((Read-Host "Save the password (encrypted for your Windows user) so you don't type it next time? (y/N)") -match '^[yYsS]') {
            ConvertTo-SecureString $storePass -AsPlainText -Force | Export-Clixml $PasswordFile
            Write-Host "Saved to $PasswordFile (remove with -ForgetPassword)"
        }
    }
    if ($ksInfo -notmatch 'SHA256:\s*([0-9A-Fa-f:]+)') { Fail 'Could not read the keystore certificate fingerprint' }
    $expectedCert = ($Matches[1] -replace ':', '').ToLower()

    # --- Build -------------------------------------------------------------
    Step 'Building release APK (clean build)'
    & .\gradlew.bat --no-daemon clean :androidApp:assembleRelease "-PappVersionName=$Version"
    if ($LASTEXITCODE -ne 0) { Fail 'Gradle build failed' }
}
finally {
    Remove-Item Env:DISCIPLINE_KEYSTORE_PASSWORD, Env:DISCIPLINE_KEY_PASSWORD -ErrorAction SilentlyContinue
    $storePass = $null; $keyPass = $null
}

# --- Verify ----------------------------------------------------------------
$apk = Join-Path $PSScriptRoot 'androidApp\build\outputs\apk\release\androidApp-release.apk'
if (-not (Test-Path $apk)) { Fail "APK not found: $apk" }
Step 'Verifying APK'
$badging = & $aapt dump badging $apk 2>&1 | Out-String
if ($badging -notmatch "package: name='com\.baiest\.discipline' versionCode='$code' versionName='$([regex]::Escape($Version))'") {
    Fail "APK package/version mismatch:`n$(($badging -split "`n")[0])"
}
$certs = & $apksigner verify --print-certs $apk 2>&1 | Out-String
if ($LASTEXITCODE -ne 0) { Fail "apksigner verify failed:`n$certs" }
if ($certs -notmatch 'certificate SHA-256 digest:\s*([0-9a-f]+)') { Fail 'Could not read the APK signer' }
if ($Matches[1].ToLower() -ne $expectedCert) { Fail 'APK is NOT signed with your keystore; refusing to publish' }
if ($badging -match 'debuggable') { Fail 'APK is debuggable; refusing to publish' }
$sizeMb = [math]::Round((Get-Item $apk).Length / 1MB, 1)
Write-Host "OK: com.baiest.discipline $Version ($code), signed with your key, $sizeMb MB" -ForegroundColor Green

# --- Publish ---------------------------------------------------------------
if ($Ask) {
    $answer = Read-Host "Publish $tag at $($head.Substring(0,7)) to GitHub now? (y/N)"
    if ($answer -notmatch '^[yYsS]') { Write-Host "Not published. APK: $apk"; exit 0 }
}
Step "Publishing $tag at $($head.Substring(0,7))"

$asset = Join-Path $env:TEMP "discipline-$Version.apk"
Copy-Item $apk $asset -Force
$ghArgs = @('release', 'create', $tag, $asset, '--title', "Discipline $Version", '--target', $head)
if ($NotesFile) { $ghArgs += @('--notes-file', $NotesFile) }
elseif ($Notes) { $ghArgs += @('--notes', $Notes) }
else { $ghArgs += '--generate-notes' }
gh @ghArgs
if ($LASTEXITCODE -ne 0) { Fail 'gh release create failed' }
Remove-Item $asset -ErrorAction SilentlyContinue
Step "Published $tag"
