param([ValidateSet('serve', 'build', 'install')][string]$Action = 'serve')
$ErrorActionPreference = 'Stop'
$projectRoot = Split-Path -Parent $PSScriptRoot
$toolsPath = Join-Path $projectRoot '.docs-tools'
$venvPath = Join-Path $projectRoot '.venv-docs'
$uv = Join-Path $toolsPath 'uv.exe'
$python = Join-Path $venvPath 'Scripts/python.exe'
$envNames = @('UV_PYTHON_INSTALL_DIR', 'UV_CACHE_DIR', 'UV_PYTHON_PREFERENCE', 'UV_LINK_MODE')
$savedEnvironment = @{}
foreach ($name in $envNames) { $savedEnvironment[$name] = [Environment]::GetEnvironmentVariable($name, 'Process') }
Push-Location $projectRoot
try {
    New-Item -ItemType Directory -Force $toolsPath | Out-Null
    $env:UV_PYTHON_INSTALL_DIR = Join-Path $toolsPath 'python'
    $env:UV_CACHE_DIR = Join-Path $toolsPath 'cache'
    $env:UV_PYTHON_PREFERENCE = 'only-managed'
    $env:UV_LINK_MODE = 'copy'
    if (-not (Test-Path -LiteralPath $uv)) {
        $archive = Join-Path $toolsPath 'uv.zip'
        Invoke-WebRequest -UseBasicParsing -Uri 'https://github.com/astral-sh/uv/releases/download/0.13.9/uv-x86_64-pc-windows-msvc.zip' -OutFile $archive
        Expand-Archive -LiteralPath $archive -DestinationPath $toolsPath -Force
        Remove-Item -LiteralPath $archive
    }
    # A venv may exist while its base interpreter has been removed or moved.
    $healthy = $false
    if (Test-Path -LiteralPath $python) {
        & $python -c 'import os,sys; expected=os.path.normcase(os.path.abspath(sys.argv[1])); actual=os.path.normcase(os.path.abspath(sys.base_prefix)); sys.exit(0 if os.path.commonpath([expected,actual]) == expected else 1)' $env:UV_PYTHON_INSTALL_DIR
        $healthy = $LASTEXITCODE -eq 0
    }
    if (-not $healthy) {
        if ([IO.Path]::GetFullPath($venvPath) -ne (Join-Path $projectRoot '.venv-docs')) { throw 'Unexpected virtual environment path' }
        & $uv venv --clear --python 3.12 $venvPath
        if ($LASTEXITCODE -ne 0) { throw 'Documentation Python setup failed' }
    }
    & $uv pip install --python $python -r requirements-docs.txt
    if ($LASTEXITCODE -ne 0) { throw 'Documentation dependency installation failed' }
    switch ($Action) {
        'build' { & $python -m mkdocs build --strict }
        'serve' { & $python -m mkdocs serve }
        'install' { return }
    }
    if ($LASTEXITCODE -ne 0) { throw 'MkDocs failed' }
} finally {
    foreach ($name in $envNames) { [Environment]::SetEnvironmentVariable($name, $savedEnvironment[$name], 'Process') }
    Pop-Location
}
