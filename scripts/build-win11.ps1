[CmdletBinding()]
param(
    [string]$Tools = 'E:\gua\.tools',
    [switch]$Diagnose
)

$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
$project = Split-Path -Parent $PSScriptRoot
$savedVariables = @{}
$buildVariables = @{
    PATH = "$(Join-Path $Tools 'go\bin');$(Join-Path $Tools 'bun');$env:PATH"
    GOPATH = Join-Path $Tools 'gopath'
    GOMODCACHE = Join-Path $Tools 'gomodcache'
    GOCACHE = Join-Path $Tools 'gocache'
    CGO_ENABLED = '0'
}

function Copy-VerifiedFile($Source, $Destination, $Hash) {
    if ((Get-FileHash -LiteralPath $Source -Algorithm SHA256).Hash -ne $Hash) {
        throw "校验失败：$Source"
    }
    Copy-Item -LiteralPath $Source -Destination $Destination -Force
}

function Assert-NativeSuccess($Operation) {
    if ($LASTEXITCODE -ne 0) { throw "$Operation 失败，退出码 $LASTEXITCODE" }
}

Push-Location -LiteralPath $project
try {
    foreach ($variable in $buildVariables.GetEnumerator()) {
        $savedVariables[$variable.Key] = [Environment]::GetEnvironmentVariable($variable.Key, 'Process')
        [Environment]::SetEnvironmentVariable($variable.Key, $variable.Value, 'Process')
    }
    go version
    Assert-NativeSuccess 'Go 工具链检查'
    bun --version
    Assert-NativeSuccess 'Bun 工具链检查'
    $prototype = Join-Path $project 'design-ref\index.html'
    $prototypeHash = '55346F906F6DF75EA06EC1B7B04604F982621406CD6CDBB03EAF08BDF05F4E57'
    if ((Get-FileHash -LiteralPath $prototype -Algorithm SHA256).Hash -ne $prototypeHash) {
        throw 'v3 参考原稿的 SHA256 校验失败'
    }
    bun install --frozen-lockfile
    Assert-NativeSuccess '安装前端依赖'
    go test ./...
    Assert-NativeSuccess 'Go 单元测试'
    bun run typecheck
    Assert-NativeSuccess 'TypeScript 类型检查'
    go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.7 vet .
    Assert-NativeSuccess 'MyGo 静态检查'
    bun run build -platform windows/amd64 -skip-installer
    Assert-NativeSuccess 'MyGo Windows amd64 构建'

    $exe = Join-Path $project 'build\windows-amd64\PetitPlanetSuite.exe'
    if (-not (Test-Path -LiteralPath $exe -PathType Leaf)) { throw 'MyGo 未生成 Windows amd64 程序' }
    $release = Join-Path $project 'release'
    $bundle = Join-Path $release '星布谷地手柄助手_v2'
    $licenses = Join-Path $bundle 'licenses'
    New-Item -ItemType Directory -Force -Path $licenses | Out-Null
    $bundleExe = Join-Path $bundle '星布谷地手柄助手.exe'
    Copy-Item -LiteralPath $exe -Destination $bundleExe -Force
    Copy-VerifiedFile (Join-Path $Tools 'sdl3\SDL3.dll') (Join-Path $bundle 'SDL3.dll') '6CFFCF8ABEA2D0368AC7685E1E9BDF02A4F8D02BC33F623801F5898DE70C9AA1'
    Copy-VerifiedFile (Join-Path $Tools 'libusb\MinGW64\dll\libusb-1.0.dll') (Join-Path $bundle 'libusb-1.0.dll') '5F9B026847DADFF2EE0891E1B6B607CD9A5E89EEF4FADEF17A25C72E781D5A3C'
    Copy-Item -LiteralPath (Join-Path $project 'docs\使用说明.txt') -Destination $bundle -Force
    foreach ($name in @('SDL3.txt','libusb.txt','libusb-source.txt','MyGo.txt')) {
        Copy-Item -LiteralPath (Join-Path $project "resources\licenses\$name") -Destination $licenses -Force
    }
    if ($Diagnose) {
        $report = Join-Path $release 'diagnose-win11.json'
        $process = Start-Process -FilePath $bundleExe -WorkingDirectory $bundle -ArgumentList @('--diagnose',"`"$report`"") -WindowStyle Hidden -PassThru
        if (-not $process.WaitForExit(20000)) { throw '只读诊断未在 20 秒内完成' }
        if ($process.ExitCode -ne 0) { throw "只读诊断失败：$($process.ExitCode)" }
        $diagnostic = Get-Content -LiteralPath $report -Raw | ConvertFrom-Json
        if (-not $diagnostic.sdlAvailable -or -not $diagnostic.libusbLoadable -or $diagnostic.inputSent -or $diagnostic.elevationRequested -or $diagnostic.windowsCreated -ne 0) {
            throw '只读诊断的运行库或输入安全检查未通过'
        }
        $diagnostic | Select-Object sdlVersion,libusbLoadable,sdlHidapiLibusbHint,status
    }
    $zip = Join-Path $release '星布谷地手柄助手_v2_Win11.zip'
    $relativeFiles = @('星布谷地手柄助手.exe', 'SDL3.dll', 'libusb-1.0.dll', '使用说明.txt')
    $relativeFiles += @('SDL3.txt','libusb.txt','libusb-source.txt','MyGo.txt') | ForEach-Object { "licenses/$_" }
    $tempZip = "$zip.tmp"
    $stream = [IO.File]::Create($tempZip)
    try {
        $archive = [IO.Compression.ZipArchive]::new(
            $stream, [IO.Compression.ZipArchiveMode]::Create, $true, [Text.Encoding]::UTF8
        )
        try {
            foreach ($relative in $relativeFiles) {
                $source = Join-Path $bundle $relative
                $entry = "$(Split-Path -Leaf $bundle)/$relative"
                $zipEntry = $archive.CreateEntry($entry, [IO.Compression.CompressionLevel]::Optimal)
                $zipEntry.LastWriteTime = [DateTimeOffset]::new(2026, 1, 1, 0, 0, 0, [TimeSpan]::Zero)
                $fileStream = [IO.File]::OpenRead($source)
                try {
                    $entryStream = $zipEntry.Open()
                    try {
                        $fileStream.CopyTo($entryStream)
                    } finally {
                        $entryStream.Dispose()
                    }
                } finally {
                    $fileStream.Dispose()
                }
            }
        } finally {
            $archive.Dispose()
        }
    } finally {
        $stream.Dispose()
    }
    Move-Item -LiteralPath $tempZip -Destination $zip -Force
    Get-FileHash -LiteralPath $zip -Algorithm SHA256
} finally {
    Pop-Location
    foreach ($variable in $savedVariables.GetEnumerator()) {
        [Environment]::SetEnvironmentVariable($variable.Key, $variable.Value, 'Process')
    }
}
