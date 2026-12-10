[CmdletBinding()]
param(
    [string]$Tools = 'E:\gua\.tools',
    [string]$Release,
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

function Assert-ReleaseChild($Path, $Root) {
    $rootPath = [IO.Path]::GetFullPath($Root).TrimEnd([char[]]@('\','/')) + [IO.Path]::DirectorySeparatorChar
    $targetPath = [IO.Path]::GetFullPath($Path)
    if (-not $targetPath.StartsWith($rootPath, [StringComparison]::OrdinalIgnoreCase)) {
        throw "发布临时路径超出 release 目录：$targetPath"
    }
}

$sysoPath = $null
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
    go test -count=1 ./...
    Assert-NativeSuccess 'Go 单元测试'
    bun run test:frontend
    Assert-NativeSuccess '前端一致性测试'
    bun run typecheck
    Assert-NativeSuccess 'TypeScript 类型检查'
    go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.7 vet .
    Assert-NativeSuccess 'MyGo 静态检查'
    $existingSyso = @(Get-ChildItem -LiteralPath $project -Filter '*.syso' -File -Force -ErrorAction Stop)
    if ($existingSyso.Count -gt 0) {
        $existingNames = ($existingSyso | ForEach-Object { $_.Name }) -join ', '
        throw "仓库根目录已存在 .syso 文件（$existingNames），拒绝覆盖或误删，请先手动处理"
    }
    $sysoCandidate = Join-Path $project "zz_starbitpad_winres_${PID}_$([Guid]::NewGuid().ToString('N').Substring(0, 8))_windows_amd64.syso"
    if (Test-Path -LiteralPath $sysoCandidate) {
        throw "临时资源目标路径已存在，拒绝覆盖：$sysoCandidate"
    }
    $sysoPath = $sysoCandidate
    go run (Join-Path $project 'scripts\gen_winres.go') -ico (Join-Path $project 'assets\icons\starbitpad.ico') -out $sysoPath
    Assert-NativeSuccess '生成 Windows 图标资源 (.syso)'
    bun run build -platform windows/amd64 -skip-installer
    Assert-NativeSuccess 'MyGo Windows amd64 构建'

    $exe = Join-Path $project 'build\windows-amd64\StarbitPad.exe'
    if (-not (Test-Path -LiteralPath $exe -PathType Leaf)) { throw 'MyGo 未生成 Windows amd64 程序' }
    if ([string]::IsNullOrWhiteSpace($Release)) { $release = Join-Path $project 'release' }
    else { $release = [IO.Path]::GetFullPath($Release) }
    New-Item -ItemType Directory -Force -Path $release | Out-Null
    $bundle = Join-Path $release 'StarbitPad'
    $zip = Join-Path $release 'StarbitPad_Win11.zip'
    $tag = [Guid]::NewGuid().ToString('N')
    $stagingBundle = "$bundle.stage-$tag"
    $backupBundle = "$bundle.backup-$tag"
    $tempZip = "$zip.tmp-$tag"
    $backupZip = "$zip.backup-$tag"
    Assert-ReleaseChild $bundle $release
    Assert-ReleaseChild $zip $release
    Assert-ReleaseChild $stagingBundle $release
    Assert-ReleaseChild $backupBundle $release
    Assert-ReleaseChild $tempZip $release
    Assert-ReleaseChild $backupZip $release
    if (Test-Path -LiteralPath $bundle -PathType Container) {
        New-Item -ItemType Directory -Path $stagingBundle | Out-Null
        Copy-Item -Path (Join-Path $bundle '*') -Destination $stagingBundle -Recurse -Force
    } else { New-Item -ItemType Directory -Path $stagingBundle | Out-Null }
    $licenses = Join-Path $stagingBundle 'licenses'
    New-Item -ItemType Directory -Force -Path $licenses | Out-Null
    $bundleExe = Join-Path $stagingBundle 'StarbitPad.exe'
    Copy-Item -LiteralPath $exe -Destination $bundleExe -Force
    Copy-VerifiedFile (Join-Path $Tools 'sdl3\SDL3.dll') (Join-Path $stagingBundle 'SDL3.dll') '6CFFCF8ABEA2D0368AC7685E1E9BDF02A4F8D02BC33F623801F5898DE70C9AA1'
    Copy-VerifiedFile (Join-Path $Tools 'libusb\MinGW64\dll\libusb-1.0.dll') (Join-Path $stagingBundle 'libusb-1.0.dll') '5F9B026847DADFF2EE0891E1B6B607CD9A5E89EEF4FADEF17A25C72E781D5A3C'
    Copy-Item -LiteralPath (Join-Path $project 'docs\使用说明.txt') -Destination $stagingBundle -Force
    $projectDocs = @('README.md', 'README.en.md', 'README.ja.md', 'LICENSE')
    foreach ($name in $projectDocs) {
        Copy-Item -LiteralPath (Join-Path $project $name) -Destination $stagingBundle -Force
    }
    foreach ($name in @('SDL3.txt','libusb.txt','libusb-source.txt','MyGo.txt')) {
        Copy-Item -LiteralPath (Join-Path $project "resources\licenses\$name") -Destination $licenses -Force
    }
    if ($Diagnose) {
        $report = Join-Path $release 'diagnose-win11.json'
        $process = Start-Process -FilePath $bundleExe -WorkingDirectory $stagingBundle -ArgumentList @('--diagnose',"`"$report`"") -WindowStyle Hidden -PassThru
        if (-not $process.WaitForExit(20000)) { throw '只读诊断未在 20 秒内完成' }
        if ($process.ExitCode -ne 0) { throw "只读诊断失败：$($process.ExitCode)" }
        $diagnostic = Get-Content -LiteralPath $report -Raw | ConvertFrom-Json
        if (-not $diagnostic.sdlAvailable -or -not $diagnostic.libusbLoadable -or $diagnostic.inputSent -or $diagnostic.elevationRequested -or $diagnostic.windowsCreated -ne 0) {
            throw '只读诊断的运行库或输入安全检查未通过'
        }
        $diagnostic | Select-Object sdlVersion,libusbLoadable,sdlHidapiLibusbHint,status
    }
    $relativeFiles = @('StarbitPad.exe', 'SDL3.dll', 'libusb-1.0.dll', '使用说明.txt') + $projectDocs
    $relativeFiles += @('SDL3.txt','libusb.txt','libusb-source.txt','MyGo.txt') | ForEach-Object { "licenses/$_" }
    Add-Type -AssemblyName System.IO.Compression
    $stream = [IO.File]::Create($tempZip)
    try {
        $archive = [IO.Compression.ZipArchive]::new(
            $stream, [IO.Compression.ZipArchiveMode]::Create, $true, [Text.Encoding]::UTF8
        )
        try {
            foreach ($relative in $relativeFiles) {
                $source = Join-Path $stagingBundle $relative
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
    $hadBundle = Test-Path -LiteralPath $bundle -PathType Container
    $hadZip = Test-Path -LiteralPath $zip -PathType Leaf
    $bundleInstalled = $false
    $zipInstalled = $false
    try {
        if ($hadBundle) { Move-Item -LiteralPath $bundle -Destination $backupBundle }
        if ($hadZip) { Move-Item -LiteralPath $zip -Destination $backupZip }
        Move-Item -LiteralPath $stagingBundle -Destination $bundle
        $bundleInstalled = $true
        Move-Item -LiteralPath $tempZip -Destination $zip
        $zipInstalled = $true
    } catch {
        if ($zipInstalled -and -not $hadZip -and (Test-Path -LiteralPath $zip)) { Remove-Item -LiteralPath $zip -Force }
        if ($bundleInstalled -and -not $hadBundle -and (Test-Path -LiteralPath $bundle)) { Remove-Item -LiteralPath $bundle -Recurse -Force }
        if ($hadZip -and (Test-Path -LiteralPath $backupZip)) {
            if (Test-Path -LiteralPath $zip) { Move-Item -LiteralPath $zip -Destination $tempZip -Force }
            Move-Item -LiteralPath $backupZip -Destination $zip
        }
        if ($hadBundle -and (Test-Path -LiteralPath $backupBundle)) {
            if (Test-Path -LiteralPath $bundle) { Move-Item -LiteralPath $bundle -Destination $stagingBundle -Force }
            Move-Item -LiteralPath $backupBundle -Destination $bundle
        }
        throw
    }
    if (Test-Path -LiteralPath $backupBundle) { Remove-Item -LiteralPath $backupBundle -Recurse -Force }
    if (Test-Path -LiteralPath $backupZip) { Remove-Item -LiteralPath $backupZip -Force }
    if (Test-Path -LiteralPath $tempZip) { Remove-Item -LiteralPath $tempZip -Force }
    Get-FileHash -LiteralPath $zip -Algorithm SHA256
} finally {
    $cleanupError = $null
    try {
        if ($sysoPath -and (Test-Path -LiteralPath $sysoPath)) {
            Remove-Item -LiteralPath $sysoPath -Force -ErrorAction Stop
            if (Test-Path -LiteralPath $sysoPath) {
                throw "临时资源文件清理失败，文件仍残留：$sysoPath"
            }
        }
    } catch {
        $cleanupError = $_
    } finally {
        Pop-Location
        foreach ($variable in $savedVariables.GetEnumerator()) {
            [Environment]::SetEnvironmentVariable($variable.Key, $variable.Value, 'Process')
        }
    }
    if ($null -ne $cleanupError) {
        throw $cleanupError
    }
}
