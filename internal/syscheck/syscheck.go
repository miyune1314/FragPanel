// Package syscheck reports host prerequisites that SteamCMD needs.
//
// The Linux SteamCMD binary (linux32/steamcmd) is a 32-bit ELF whose
// interpreter is /lib/ld-linux.so.2. On a plain 64-bit install without
// 32-bit libraries it fails with "cannot execute: required file not
// found" and exit status 127, which gives no hint about the real cause.
package syscheck

import (
	"os"
	"runtime"
)

// Hint32BitLibs explains how to install the missing 32-bit libraries.
const Hint32BitLibs = "SteamCMD 需要 32 位运行库，当前系统缺少 /lib/ld-linux.so.2。" +
	"Debian/Ubuntu: sudo apt update && sudo apt install -y lib32gcc-s1 lib32stdc++6；" +
	"Fedora/RHEL: sudo dnf install -y glibc.i686 libstdc++.i686；" +
	"Arch: 启用 multilib 后 sudo pacman -S lib32-gcc-libs"

// LoaderPaths are the usual locations of the 32-bit dynamic loader.
// It is a variable so tests can point it at fixtures.
var LoaderPaths = []string{
	"/lib/ld-linux.so.2",
	"/lib32/ld-linux.so.2",
	"/usr/lib32/ld-linux.so.2",
	"/lib/i386-linux-gnu/ld-linux.so.2",
}

// Missing32BitLoader reports whether this host cannot run the 32-bit
// SteamCMD binary because the 32-bit dynamic loader is absent. It only
// applies to Linux on amd64; other platforms return false.
func Missing32BitLoader() bool {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		return false
	}
	for _, path := range LoaderPaths {
		if _, err := os.Stat(path); err == nil {
			return false
		}
	}
	return true
}
