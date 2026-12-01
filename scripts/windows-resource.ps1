# Compiles the Windows icon and version resource into a .syso file that
# `go build` links automatically. Run it after changing packaging/VERSION or
# packaging/icons/pc-closer.ico. Requires windres from MinGW-w64 binutils.
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true

$project = Split-Path -Parent $PSScriptRoot
$version = (Get-Content -Raw -LiteralPath (Join-Path $project 'packaging/VERSION')).Trim()
if ($version -notmatch '^(\d+)\.(\d+)\.(\d+)$') { throw "Invalid version: $version" }
$major, $minor, $patch = $Matches[1], $Matches[2], $Matches[3]

# Works in Windows PowerShell 5.1 and PowerShell 7.
$stage = New-Item -ItemType Directory -Path (Join-Path ([IO.Path]::GetTempPath()) ('pc-closer-rc-' + [guid]::NewGuid()))
try {
    $template = Get-Content -Raw -LiteralPath (Join-Path $project 'packaging/windows/pc-closer.rc.in')
    $rc = $template.Replace('@VERSION@', $version).Replace('@MAJOR@', $major).Replace('@MINOR@', $minor).Replace('@PATCH@', $patch)
    $rcPath = Join-Path $stage.FullName 'pc-closer.rc'
    [IO.File]::WriteAllText($rcPath, $rc)
    Copy-Item -LiteralPath (Join-Path $project 'packaging/icons/pc-closer.ico') -Destination $stage.FullName
    $output = Join-Path $project 'cmd/pc-closer/rsrc_windows_amd64.syso'
    windres --input-format=rc --output-format=coff --target=pe-x86-64 --include-dir $stage.FullName -i $rcPath -o $output
    Write-Output $output
} finally {
    Remove-Item -LiteralPath $stage.FullName -Recurse -Force
}
