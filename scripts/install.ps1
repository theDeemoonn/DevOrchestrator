$ErrorActionPreference = "Stop"

$Repo = "theDeemoonn/DevOrchestrator"
$Binary = "devorchestrator.exe"
$InstallDir = if ($env:INSTALL_DIR) { $env:INSTALL_DIR } else { Join-Path $env:LOCALAPPDATA "Programs\DevOrchestrator" }

$Arch = if ([System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture -eq "Arm64") { "arm64" } else { "amd64" }
$Tag = if ($env:VERSION) { $env:VERSION } else {
    (Invoke-RestMethod -Uri "https://api.github.com/repos/$Repo/releases/latest").tag_name
}

if (-not $Tag) {
    throw "Could not determine latest release tag for $Repo"
}

$Ver = $Tag.TrimStart("v")
$Archive = "DevOrchestrator_${Ver}_windows_${Arch}.zip"
$BaseUrl = "https://github.com/$Repo/releases/download/$Tag"

$TmpDir = Join-Path ([System.IO.Path]::GetTempPath()) ([System.Guid]::NewGuid().ToString())
New-Item -ItemType Directory -Path $TmpDir | Out-Null

try {
    $ArchivePath = Join-Path $TmpDir $Archive
    $ChecksumsPath = Join-Path $TmpDir "checksums.txt"

    Write-Host "Downloading $Archive ($Tag)..."
    Invoke-WebRequest -Uri "$BaseUrl/$Archive" -OutFile $ArchivePath
    Invoke-WebRequest -Uri "$BaseUrl/checksums.txt" -OutFile $ChecksumsPath

    $Line = Get-Content $ChecksumsPath | Where-Object { $_ -match "\s+$Archive$" } | Select-Object -First 1
    if (-not $Line) {
        throw "Checksum entry not found for $Archive"
    }
    $Expected = ($Line -split "\s+")[0].ToLower()
    $Actual = (Get-FileHash -Path $ArchivePath -Algorithm SHA256).Hash.ToLower()
    if ($Expected -ne $Actual) {
        throw "Checksum mismatch! expected=$Expected actual=$Actual"
    }

    Expand-Archive -Path $ArchivePath -DestinationPath $TmpDir -Force
    New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
    Copy-Item -Path (Join-Path $TmpDir $Binary) -Destination (Join-Path $InstallDir $Binary) -Force

    Write-Host "Installed $Binary $Tag to $InstallDir\$Binary"
    if ($env:PATH -notlike "*$InstallDir*") {
        Write-Host "Add $InstallDir to your user PATH to run 'devorchestrator' from anywhere."
    }
} finally {
    Remove-Item -Path $TmpDir -Recurse -Force -ErrorAction SilentlyContinue
}
