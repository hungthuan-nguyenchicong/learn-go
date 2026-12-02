# https://go.dev/dl/

Environment Variables -> Path

C:\Program Files\Go\bin\go.exe
# Cài MinGW-w64 (gcc) và bật CGo để chạy webview_go

winget install BrechtSanders.WinLibs.POSIX.UCRT --source winget

Get-ChildItem "$env:LOCALAPPDATA\Microsoft\WinGet\Packages", "C:\", "D:\" -Filter "gcc.exe" -Recurse -ErrorAction SilentlyContinue | Select-Object -ExpandProperty FullName

## path
```
$gcc = Get-ChildItem "$env:LOCALAPPDATA\Microsoft\WinGet\Packages" -Filter "gcc.exe" -Recurse -ErrorAction SilentlyContinue | Select-Object -First 1

if ($gcc) {
    $binPath = $gcc.DirectoryName
    $userPath = [Environment]::GetEnvironmentVariable("Path", "User")
    if ($userPath -notlike "*$binPath*") {
        [Environment]::SetEnvironmentVariable("Path", "$userPath;$binPath", "User")
    }
    $env:Path += ";$binPath"
    Write-Host "Da them thanh cong: $binPath" -ForegroundColor Green
    gcc --version
} else {
    Write-Host "Chua tim thay gcc.exe trong WinGet\Packages" -ForegroundColor Red
}
```