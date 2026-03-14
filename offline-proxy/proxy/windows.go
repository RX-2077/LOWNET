package proxy

import (
	"fmt"
	"log"
	"os/exec"
	"runtime"
)

// SetWindowsProxy configures the system HTTP proxy using netsh.
// This sets the WinHTTP proxy (used by many apps) and also the
// Internet Settings proxy (used by browsers).
func SetWindowsProxy(port int) error {
	if runtime.GOOS != "windows" {
		log.Println("[proxy] skipping Windows proxy setup on non-Windows OS")
		return nil
	}

	proxyAddr := fmt.Sprintf("localhost:%d", port)

	// Set WinHTTP proxy
	cmd := exec.Command("netsh", "winhttp", "set", "proxy", proxyAddr)
	if out, err := cmd.CombinedOutput(); err != nil {
		log.Printf("[proxy] warning: failed to set WinHTTP proxy: %v\n%s", err, out)
	} else {
		log.Printf("[proxy] WinHTTP proxy set to %s", proxyAddr)
	}

	// Set Internet Explorer / Edge proxy via registry
	regCmd := exec.Command("reg", "add",
		`HKCU\Software\Microsoft\Windows\CurrentVersion\Internet Settings`,
		"/v", "ProxyServer", "/t", "REG_SZ", "/d", proxyAddr, "/f")
	if out, err := regCmd.CombinedOutput(); err != nil {
		log.Printf("[proxy] warning: failed to set registry proxy: %v\n%s", err, out)
	}

	enableCmd := exec.Command("reg", "add",
		`HKCU\Software\Microsoft\Windows\CurrentVersion\Internet Settings`,
		"/v", "ProxyEnable", "/t", "REG_DWORD", "/d", "1", "/f")
	if out, err := enableCmd.CombinedOutput(); err != nil {
		log.Printf("[proxy] warning: failed to enable registry proxy: %v\n%s", err, out)
	}

	log.Printf("[proxy] Windows proxy configured: %s", proxyAddr)
	return nil
}

// UnsetWindowsProxy removes the system proxy settings.
func UnsetWindowsProxy() error {
	if runtime.GOOS != "windows" {
		return nil
	}

	cmd := exec.Command("netsh", "winhttp", "reset", "proxy")
	if out, err := cmd.CombinedOutput(); err != nil {
		log.Printf("[proxy] warning: failed to reset WinHTTP proxy: %v\n%s", err, out)
	}

	disableCmd := exec.Command("reg", "add",
		`HKCU\Software\Microsoft\Windows\CurrentVersion\Internet Settings`,
		"/v", "ProxyEnable", "/t", "REG_DWORD", "/d", "0", "/f")
	if out, err := disableCmd.CombinedOutput(); err != nil {
		log.Printf("[proxy] warning: failed to disable registry proxy: %v\n%s", err, out)
	}

	log.Println("[proxy] Windows proxy settings removed")
	return nil
}
