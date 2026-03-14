@echo off
echo Building LOWNET...
cd /d "%~dp0\.."
go build -o lownet.exe .
if %errorlevel% equ 0 (
    echo Build successful: lownet.exe
) else (
    echo Build failed!
    exit /b 1
)
