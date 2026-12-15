param(
    [switch]$Force,
    [string]$HFToken = "",
    [ValidateSet("small", "medium")]
    [string]$Model = "small"
)

$ErrorActionPreference = "Stop"
if ($HFToken) {
    $env:HF_TOKEN = $HFToken
}
$Root = Split-Path -Parent $MyInvocation.MyCommand.Path
$VenvDir = Join-Path $Root ".venv"
$PythonExe = Join-Path $VenvDir "Scripts\python.exe"
$ModelRepo = "vinai/PhoWhisper-$Model"
$ModelsRoot = Join-Path $env:LOCALAPPDATA "Kabin\stt-models"
$TargetModelDir = Join-Path $ModelsRoot "PhoWhisper-$Model-ct2"

Write-Host "==> Checking Python 3.11..."
$pyVer = & python --version 2>&1
if ($LASTEXITCODE -ne 0 -or $pyVer -notmatch "Python 3\.11") {
    throw "Python 3.11.x is required (found: $pyVer)."
}

if (-not (Test-Path $PythonExe)) {
    Write-Host "==> Creating virtual environment at $VenvDir..."
    & python -m venv $VenvDir
    if ($LASTEXITCODE -ne 0) { throw "Failed to create venv." }
}

& $PythonExe -m pip install --upgrade pip

$hasNvidia = $false
try {
    & nvidia-smi 2>$null | Out-Null
    if ($LASTEXITCODE -eq 0) { $hasNvidia = $true }
} catch {}

if ($hasNvidia) {
    Write-Host "==> NVIDIA GPU detected. Installing CUDA 12 runtime libraries..."
    & $PythonExe -m pip install nvidia-cublas-cu12 nvidia-cudnn-cu12
    if ($LASTEXITCODE -ne 0) { throw "Failed to install CUDA 12 runtime libraries." }
} else {
    Write-Host "==> No NVIDIA GPU detected. Using CPU int8 runtime."
}

Write-Host "==> Installing runtime dependencies..."
& $PythonExe -m pip install -r (Join-Path $Root "requirements.txt")
if ($LASTEXITCODE -ne 0) { throw "Failed to install requirements.txt." }

if ($Force -and (Test-Path $TargetModelDir)) {
    Remove-Item -Recurse -Force $TargetModelDir
}

if (-not (Test-Path (Join-Path $TargetModelDir "model.bin"))) {
    Write-Host "==> Downloading & converting $ModelRepo to CTranslate2 (int8_float16)..."
    New-Item -ItemType Directory -Force -Path $ModelsRoot | Out-Null
    $TempModelDir = Join-Path $ModelsRoot ("PhoWhisper-$Model-ct2.tmp-" + [guid]::NewGuid().ToString("N"))

    & $PythonExe -m pip install transformers huggingface-hub torch --index-url https://pypi.org/simple
    if ($LASTEXITCODE -ne 0) { throw "Failed to install model conversion tools." }

    $hfTokenPath = Join-Path $env:USERPROFILE ".cache\huggingface\token"
    if (-not $env:HF_TOKEN -and -not (Test-Path $hfTokenPath)) {
        Write-Host ""
        Write-Host "Repo $ModelRepo tren Hugging Face yeu cau xac thuc (gated repo)." -ForegroundColor Yellow
        Write-Host "1. Mo https://huggingface.co/vinai/PhoWhisper-small va bam 'Agree and access repository'."
        Write-Host "2. Tao token 'Read' tai https://huggingface.co/settings/tokens"
        Write-Host "3. Chay lai: .\Kabin-Speech-To-Text\setup.ps1 -HFToken hf_xxx"
        throw "Thieu Hugging Face token cho gated repo $ModelRepo."
    }

    try {
        & (Join-Path $VenvDir "Scripts\ct2-transformers-converter.exe") `
            --model $ModelRepo `
            --output_dir $TempModelDir `
            --quantization int8_float16 `
            --copy_files tokenizer.json preprocessor_config.json vocab.json merges.txt normalizer.json added_tokens.json special_tokens_map.json `
            --force
        if ($LASTEXITCODE -ne 0) { throw "Model conversion failed." }
        if (Test-Path $TargetModelDir) { Remove-Item -Recurse -Force $TargetModelDir }
        Move-Item -Path $TempModelDir -Destination $TargetModelDir
    } finally {
        if (Test-Path $TempModelDir) { Remove-Item -Recurse -Force $TempModelDir }
    }
} else {
    Write-Host "==> Cached CTranslate2 model found at $TargetModelDir"
}

Write-Host "==> Kabin-Speech-To-Text setup complete."
