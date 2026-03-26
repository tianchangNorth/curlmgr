package platform

import (
	"fmt"
	"runtime"
)

func Current() (string, string, error) {
	osName, err := NormalizeOS(runtime.GOOS)
	if err != nil {
		return "", "", err
	}
	arch, err := NormalizeArch(runtime.GOARCH)
	if err != nil {
		return "", "", err
	}
	return osName, arch, nil
}

func NormalizeOS(v string) (string, error) {
	switch v {
	case "darwin", "linux":
		return v, nil
	default:
		return "", fmt.Errorf("unsupported os: %s", v)
	}
}

func NormalizeArch(v string) (string, error) {
	switch v {
	case "amd64", "x86_64":
		return "amd64", nil
	case "arm64", "aarch64":
		return "arm64", nil
	default:
		return "", fmt.Errorf("unsupported arch: %s", v)
	}
}
