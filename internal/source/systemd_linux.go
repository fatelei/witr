//go:build linux

package source

import (
	"github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
)

func detectSystemd(ancestry []model.Process) *model.Source {
	// Check if systemd (PID 1) is in the ancestry
	hasSystemd := false
	for _, p := range ancestry {
		if p.PID == 1 && p.Command == "systemd" {
			hasSystemd = true
			break
		}
	}

	if !hasSystemd {
		return nil
	}

	if len(ancestry) > 0 {
		target := ancestry[len(ancestry)-1]
		unitInfo, err := proc.GetSystemdUnitPath(target.PID)
		if err == nil && unitInfo != nil {
			source := &model.Source{
				Type:    model.SourceSystemd,
				Name:    unitInfo.UnitName,
				Details: make(map[string]string),
			}

			if unitInfo.Fragment != "" {
				source.Details["unit"] = unitInfo.Fragment
			}

			return source
		}
	}

	// Fall back to basic systemd detection
	return &model.Source{
		Type: model.SourceSystemd,
		Name: "systemd",
	}
}
