//go:build !linux

package proc

import "fmt"

type SystemdUnitInfo struct {
	UnitName  string
	Fragment  string
	LoadState string
	Active    string
	SubState  string
}

func GetSystemdUnitPath(pid int) (*SystemdUnitInfo, error) {
	return nil, fmt.Errorf("systemd is only supported on Linux")
}

func ResolveSystemdService(port int) (string, error) {
	return "", fmt.Errorf("systemd is only supported on Linux")
}
