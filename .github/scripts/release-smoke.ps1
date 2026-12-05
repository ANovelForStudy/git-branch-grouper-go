param (
    [Parameter(Mandatory)]
    [string]$ArchiveDirectory
)

$ErrorActionPreference = 'Stop'

function Invoke-Checked {
    param (
        [string]$Program,
        [string[]]$Arguments
    )

    & $Program @Arguments
    if ($LASTEXITCODE -ne 0) {
        throw "$Program exited with status $LASTEXITCODE."
    }
}

if ($IsWindows) {
    $platform = 'windows'
    $extension = 'zip'
    $binaryName = 'git-branch-grouper.exe'
} else {
    $platform = if ($IsMacOS) { 'darwin' } else { 'linux' }
    $extension = 'tar.gz'
    $binaryName = 'git-branch-grouper'
}

$architecture = switch ([Runtime.InteropServices.RuntimeInformation]::OSArchitecture.ToString()) {
    'X64' { 'amd64' }
    'Arm64' { 'arm64' }
    default { throw "Unsupported runner architecture: $_." }
}

$suffix = "_${platform}_${architecture}.$extension"
$archives = @(Get-ChildItem -LiteralPath $ArchiveDirectory -File |
    Where-Object { $_.Name.StartsWith('git-branch-grouper_') -and $_.Name.EndsWith($suffix) })
if ($archives.Count -ne 1) {
    throw "Expected one $platform/$architecture archive, found $($archives.Count)."
}

$archive = $archives[0]
$versionPrefix = 'git-branch-grouper_'
$version = $archive.Name.Substring($versionPrefix.Length, $archive.Name.Length - $versionPrefix.Length - $suffix.Length)

$tempRoot = (Resolve-Path -LiteralPath ([IO.Path]::GetTempPath())).ProviderPath.TrimEnd([IO.Path]::DirectorySeparatorChar)
$tempName = 'git-branch-grouper-smoke-' + [guid]::NewGuid().ToString('N')
$workspace = Join-Path $tempRoot $tempName
New-Item -Path $workspace -ItemType Directory | Out-Null
try {
    $package = Join-Path $workspace 'package'
    if ($IsWindows) {
        Expand-Archive -LiteralPath $archive.FullName -DestinationPath $package
    } else {
        New-Item -Path $package -ItemType Directory | Out-Null
        Invoke-Checked 'tar' @('-xzf', $archive.FullName, '-C', $package)
    }

    $binary = Join-Path $package $binaryName
    if ((Invoke-Checked $binary @('--version')) -cne "git-branch-grouper $version") {
        throw 'The packaged binary version does not match the archive name.'
    }
    $help = (Invoke-Checked $binary @('--help')) -join "`n"
    if ($help -notmatch '--format' -or $help -notmatch '--repo') {
        throw 'The packaged binary did not print the expected help output.'
    }

    $repository = Join-Path $workspace 'repo'
    $config = Join-Path $workspace 'smoke.toml'
    New-Item -Path $config -ItemType File | Out-Null
    Invoke-Checked 'git' @('init', '--quiet', '--initial-branch=main', $repository)
    Invoke-Checked 'git' @('-C', $repository, '-c', 'user.name=Release smoke', '-c', 'user.email=smoke@example.invalid',
        '-c', 'commit.gpgsign=false', 'commit', '--quiet', '--allow-empty', '-m', 'Create smoke fixture')
    Invoke-Checked 'git' @('-C', $repository, 'branch', 'feature/login')

    $json = Invoke-Checked $binary @('--repo', $repository, '--config', $config, '--format', 'json')
    $branches = @($json | ConvertFrom-Json)
    if ($branches.Count -ne 2 -or ($branches.name -join ',') -cne 'feature/login,main' -or
        $branches[0].active -ne $false -or $branches[1].active -ne $true) {
        throw "Unexpected packaged CLI branch list: $json"
    }

    Write-Output "Verified $($archive.Name)"
} finally {
    $resolved = (Resolve-Path -LiteralPath $workspace).ProviderPath
    if ([IO.Path]::GetDirectoryName($resolved) -eq $tempRoot -and [IO.Path]::GetFileName($resolved) -eq $tempName) {
        Remove-Item -LiteralPath $resolved -Recurse -Force
    }
}
