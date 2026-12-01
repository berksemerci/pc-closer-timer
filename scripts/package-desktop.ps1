param([string]$OutputDirectory = 'dist-go')

$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true

function Copy-LicenseFiles([string]$Source, [string]$Destination) {
    $files = Get-ChildItem -LiteralPath $Source -File |
        Where-Object Name -Match '^(LICENSE|COPYING|NOTICE|COPYRIGHT)(\b|_)'
    if (-not $files) { throw "No license files found in $Source" }
    New-Item -ItemType Directory -Path $Destination -Force | Out-Null
    foreach ($file in $files) {
        Copy-Item -LiteralPath $file.FullName -Destination $Destination
    }
}

$project = Split-Path -Parent $PSScriptRoot
Push-Location -LiteralPath $project
try {
    $targetOS, $targetArch, $hostOS, $hostArch, $cgoEnabled = go env GOOS GOARCH GOHOSTOS GOHOSTARCH CGO_ENABLED
    if ($cgoEnabled -ne '1' -or $targetOS -ne $hostOS -or $targetArch -ne $hostArch) {
        throw 'Desktop packages must be built on the target OS and architecture with CGO enabled.'
    }
    $version = (Get-Content -Raw -LiteralPath 'packaging/VERSION').Trim()
    if ($version -notmatch '^\d+\.\d+\.\d+$') {
        throw "Invalid package version: $version"
    }
    # Archive names use the platform names people know, not Go's GOOS/GOARCH.
    $platformNames = @{
        'windows-amd64' = 'windows-x64'
        'linux-amd64'   = 'linux-x64'
        'darwin-amd64'  = 'macos-intel'
        'darwin-arm64'  = 'macos-apple-silicon'
    }
    $platform = $platformNames["$targetOS-$targetArch"]
    if (-not $platform) { throw "Unsupported desktop platform: $targetOS-$targetArch" }
    $packageName = "PC-Closer-v$version-$platform"
    $extension = if ($targetOS -eq 'windows') { '.zip' } else { '.tar.gz' }
    $output = New-Item -ItemType Directory -Force -Path ([IO.Path]::GetFullPath($OutputDirectory, $project))
    $archive = Join-Path $output.FullName ($packageName + $extension)
    if (Test-Path -LiteralPath $archive) {
        throw "The output already exists: $archive"
    }

    $stage = [IO.Directory]::CreateTempSubdirectory('pc-closer-package-')
    try {
        $payload = (New-Item -ItemType Directory -Path (Join-Path $stage.FullName $packageName)).FullName
        switch ($targetOS) {
            'windows' {
                $binary = Join-Path $payload 'PC Closer.exe'
                & (Join-Path $PSScriptRoot 'windows-resource.ps1') | Out-Null
                go build -trimpath -ldflags '-H=windowsgui -linkmode=external -extldflags=-static' -o $binary ./cmd/pc-closer
                $peHeaders = objdump -p $binary | Out-String
                if ($peHeaders -notmatch 'Subsystem\s+0*2\s+\(Windows GUI\)' -or
                    $peHeaders -match 'DLL Name:\s+lib(?:winpthread|gcc_s|stdc\+\+)') {
                    throw 'The Windows binary must be a GUI executable without external MinGW runtime DLLs.'
                }
                if ($peHeaders -notmatch '\.rsrc') { throw 'The Windows binary has no icon resource.' }
                $instructions = 'Extract the ZIP and open PC Closer.exe.'
            }
            'linux' {
                $binary = Join-Path $payload 'pc-closer'
                go build -trimpath -o $binary ./cmd/pc-closer
                $linked = ldd $binary | Out-String
                if ($linked -match 'not found') { throw "Unresolved libraries:`n$linked" }
                Copy-Item -LiteralPath 'packaging/icons/pc-closer.png', 'packaging/linux/pc-closer.desktop', 'packaging/linux/install.sh' -Destination $payload
                chmod 755 (Join-Path $payload 'install.sh')
                $instructions = 'Extract the archive and run ./install.sh to add PC Closer with its icon to your applications menu, or run ./pc-closer directly from a graphical desktop. This build targets Ubuntu 24.04 and compatible distributions with the desktop graphics libraries installed.'
            }
            'darwin' {
                $bundle = Join-Path $payload 'PC Closer.app'
                $contents = Join-Path $bundle 'Contents'
                $macOS = (New-Item -ItemType Directory -Path (Join-Path $contents 'MacOS') -Force).FullName
                $resources = (New-Item -ItemType Directory -Path (Join-Path $contents 'Resources')).FullName
                $binary = Join-Path $macOS 'pc-closer'
                go build -trimpath -o $binary ./cmd/pc-closer
                $plist = (Get-Content -Raw -LiteralPath 'packaging/macos/Info.plist').Replace('@VERSION@', $version)
                Set-Content -LiteralPath (Join-Path $contents 'Info.plist') -Value $plist -Encoding utf8NoBOM
                Copy-Item -LiteralPath 'packaging/icons/pc-closer.icns' -Destination (Join-Path $resources 'Icon.icns')
                plutil -lint (Join-Path $contents 'Info.plist') | Out-Host
                codesign --force --sign - $bundle
                codesign --verify --strict $bundle
                $instructions = 'Extract the archive and open PC Closer.app. This CI build has an ad-hoc signature and is not notarized. Gatekeeper may block it when downloaded.'
            }
            default { throw "Unsupported desktop platform: $targetOS" }
        }

        $licenses = Join-Path $payload 'licenses'
        Copy-LicenseFiles (go env GOROOT) (Join-Path $licenses 'go')
        $fontLicenses = (New-Item -ItemType Directory -Path (Join-Path $licenses 'fonts') -Force).FullName
        Copy-Item -LiteralPath 'assets/fonts/Allo-OFL.txt', 'assets/fonts/GeistMono-OFL.txt' -Destination $fontLicenses
        $modules = go list -buildvcs=false -deps -f '{{with .Module}}{{if not .Main}}{{.Path}}|{{.Dir}}{{end}}{{end}}' ./cmd/pc-closer |
            Where-Object { $_ } | Sort-Object -Unique
        foreach ($entry in $modules) {
            $module, $directory = $entry -split '\|', 2
            Copy-LicenseFiles $directory (Join-Path $licenses $module)
        }

        @(
            "PC Closer $version - $platform"
            $instructions
            'The timer runs the selected power action when it reaches zero. Set PC_CLOSER_DRY_RUN=1 to test without running it.'
            'Settings and logs are stored in your user profile, so moving the program keeps them.'
            'Third-party licenses are included in the licenses directory.'
        ) | Set-Content -LiteralPath (Join-Path $payload 'README.txt')

        if ($targetOS -eq 'windows') {
            Compress-Archive -LiteralPath $payload -DestinationPath $archive
        } else {
            tar -czf $archive -C $stage.FullName $packageName
        }
        Write-Output $archive
    } finally {
        $resolvedStage = Resolve-Path -LiteralPath $stage.FullName
        if ($resolvedStage.ProviderPath -eq $stage.FullName -and
            $stage.Parent.FullName -eq [IO.Path]::TrimEndingDirectorySeparator([IO.Path]::GetTempPath()) -and
            $stage.Name.StartsWith('pc-closer-package-')) {
            Remove-Item -LiteralPath $resolvedStage.ProviderPath -Recurse -Force
        }
    }
} finally {
    Pop-Location
}
