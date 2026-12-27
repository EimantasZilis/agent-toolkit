package install

import (
	"context"
	"encoding/json"
	"os"
	"strings"

	"github.com/EimantasZilis/agent-toolkit/internal/catalog"
)

// Status reads saved preferences and observed ownership without writing files.
func (s *Service) Status(ctx context.Context) (Status, error) {
	if err := ctx.Err(); err != nil {
		return Status{}, err
	}
	desired, applied, installed, err := s.state()
	if err != nil {
		return Status{}, err
	}
	status := Status{Installed: installed, Desired: desired, Applied: applied, Observed: map[string][]string{}, Guidance: map[string]GuidanceStatus{}}
	for _, provider := range providerIDs {
		names, err := s.observed(provider)
		if err != nil {
			return Status{}, err
		}
		status.Observed[provider] = names
		_, path := s.destinations(provider)
		status.Guidance[provider] = s.guidanceStatus(path)
	}
	status.Revision, err = s.revision()
	if err != nil {
		return Status{}, err
	}
	c, err := s.Catalog()
	if err != nil {
		return Status{}, err
	}
	var selected []string
	for _, provider := range desired.Providers {
		p := desired.ForProvider(provider)
		names := append(p.Requested, p.Retained...)
		if p.Concise {
			names = append(names, "concise-output")
		}
		if len(names) > 0 {
			expanded, selectErr := c.Select(strings.Join(names, " "), false)
			if selectErr == nil {
				names = expanded
			}
		}
		selected = append(selected, names...)
	}
	selected = unique(selected)
	status.Native, err = s.nativeNotice(c, selected)
	return status, err
}

func (s *Service) nativeNotice(c *catalog.Catalog, selected []string) (NativeOverlap, error) {
	notice := NativeOverlap{Status: "unknown"}
	if s.NativeInventory == "" {
		return notice, nil
	}
	if err := regularOrAbsent(s.NativeInventory); err != nil {
		return notice, err
	}
	data, err := os.ReadFile(s.NativeInventory)
	if err != nil {
		return notice, err
	}
	var exported struct {
		Installed []struct {
			PluginID string `json:"pluginId"`
		} `json:"installed"`
	}
	if err := json.Unmarshal(data, &exported); err != nil {
		return notice, err
	}
	if exported.Installed == nil {
		return notice, nil
	}
	notice.Status = "reported"
	for _, plugin := range exported.Installed {
		name, ok := strings.CutSuffix(plugin.PluginID, "@agent-toolkit")
		if !ok {
			continue
		}
		name = strings.TrimPrefix(name, "bundle-")
		names, err := c.Select(name, false)
		if err != nil {
			continue
		}
		notice.Skills = append(notice.Skills, names...)
	}
	notice.Skills = unique(notice.Skills)
	for _, name := range notice.Skills {
		if contains(selected, name) {
			notice.Overlaps = append(notice.Overlaps, name)
		}
	}
	if len(notice.Overlaps) > 0 {
		notice.Message = "Reported native packages overlap with this selection; manage them in the provider."
	}
	return notice, nil
}

func (s *Service) guidanceStatus(path string) GuidanceStatus {
	_, block, count, guideErr := s.guidanceParts(path)
	guide := GuidanceStatus{Path: path, State: "Not installed"}
	if guideErr != nil {
		guide.State = "Needs review"
	} else if count > 0 {
		guide.State = "Installed"
		guide.CodingPath = guidanceTarget(block, "Coding guidance")
		guide.DocumentationPath = guidanceTarget(block, "Documentation guidance")
		guide.FullTemplate = guide.CodingPath != ""
		guide.Documentation = guide.DocumentationPath != ""
		guide.Concise = guidanceTarget(block, "Concise output") != ""
		guide.Output = guidanceTarget(block, "Markdown output") != ""
		guide.ConcisePath = guidanceTarget(block, "Concise output")
		guide.OutputPath = guidanceTarget(block, "Markdown output")
		if _, tail, ok := strings.Cut(block, "Markdown artifact location: `"); ok {
			guide.Location, _, _ = strings.Cut(tail, "`")
		}
	}
	return guide
}
