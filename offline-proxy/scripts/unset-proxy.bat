@echo off
echo Removing Windows system proxy...
netsh winhttp reset proxy
reg add "HKCU\Software\Microsoft\Windows\CurrentVersion\Internet Settings" /v ProxyEnable /t REG_DWORD /d 0 /f >nul 2>&1
echo Proxy settings removed. Direct internet connection restored.
