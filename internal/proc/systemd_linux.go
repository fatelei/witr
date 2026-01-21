//go:build linux

package proc

import (
	"bytes"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

type SystemdUnitInfo struct {
	UnitName  string
	Fragment  string
	LoadState string
	Active    string
	SubState  string
}

func GetSystemdUnitPath(pid int) (*SystemdUnitInfo, error) {
	if _, err := exec.LookPath("systemctl"); err != nil {
		return nil, fmt.Errorf("systemctl not found")
	}

	unitName, err := getUnitByPID(pid)
	if err != nil {
		return nil, err
	}

	info, err := getUnitProperties(unitName)
	if err != nil {
		// Return basic info if we can't get full properties
		return &SystemdUnitInfo{UnitName: unitName}, nil
	}

	return info, nil
}

func getUnitByPID(pid int) (string, error) {
	pidStr := strconv.Itoa(pid)
	cmd := exec.Command("systemctl", "status", pidStr)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
	}

	output := out.String()

	lines := strings.Split(output, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.Contains(line, ".service") || strings.Contains(line, ".socket") ||
			strings.Contains(line, ".timer") || strings.Contains(line, ".target") {
			fields := strings.Fields(line)
			if len(fields) > 0 {
				unitName := fields[0]
				if strings.Contains(unitName, ".") {
					return unitName, nil
				}
			}
		}
	}

	cmd = exec.Command("bash", "-c", fmt.Sprintf("systemctl show --property=Id --value %s", pidStr))
	cmd.Stdout = &out
	if err := cmd.Run(); err == nil {
		unitName := strings.TrimSpace(out.String())
		if unitName != "" && strings.Contains(unitName, ".") {
			return unitName, nil
		}
	}

	return "", fmt.Errorf("no systemd unit found for pid %d", pid)
}

func getUnitProperties(unitName string) (*SystemdUnitInfo, error) {
	cmd := exec.Command("systemctl", "show", unitName,
		"--property=Id",
		"--property=FragmentPath",
		"--property=LoadState",
		"--property=ActiveState",
		"--property=SubState",
	)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return nil, err
	}

	info := &SystemdUnitInfo{UnitName: unitName}

	lines := strings.Split(out.String(), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := parts[0]
		value := parts[1]

		switch key {
		case "Id":
			info.UnitName = value
		case "FragmentPath":
			info.Fragment = value
		case "LoadState":
			info.LoadState = value
		case "ActiveState":
			info.Active = value
		case "SubState":
			info.SubState = value
		}
	}

	return info, nil
}

// ResolveSystemdService attempts to find the systemd service name associated with a port.
// It uses `systemctl list-sockets` to find the socket unit and then maps it to the service unit.
func ResolveSystemdService(port int) (string, error) {
	// check if systemctl is available
	if _, err := exec.LookPath("systemctl"); err != nil {
		return "", fmt.Errorf("systemctl not found")
	}

	cmd := exec.Command("systemctl", "list-sockets", "--no-legend", "--full")
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return "", err
	}

	portStr := fmt.Sprintf(":%d", port)
	lines := strings.Split(out.String(), "\n")

	var socketUnit string

	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		listen := fields[0]

		if strings.HasSuffix(listen, portStr) {
			socketUnit = fields[1]
			service := fields[2]
			return service, nil
		}
	}

	if socketUnit != "" {
		if strings.HasSuffix(socketUnit, ".socket") {
			return strings.TrimSuffix(socketUnit, ".socket") + ".service", nil
		}
	}

	return "", fmt.Errorf("no systemd service found for port %d", port)
}
