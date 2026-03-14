@echo off
echo Setting Windows system proxy to localhost:8080...
netsh winhttp set proxy localhost:8080
reg add "HKCU\Software\Microsoft\Windows\CurrentVersion\Internet Settings" /v ProxyServer /t REG_SZ /d "localhost:8080" /f >nul 2>&1
reg add "HKCU\Software\Microsoft\Windows\CurrentVersion\Internet Settings" /v ProxyEnable /t REG_DWORD /d 1 /f >nul 2>&1
echo Proxy configured. Browser traffic will route through LOWNET.
