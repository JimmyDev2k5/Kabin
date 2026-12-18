package computeruse

import (
	"context"
	"errors"
	"slices"
	"strings"

	"kabin/internal/computeruse/native"
	"kabin/internal/store"
)

type AppOption struct {
	Key     string `json:"key"`
	Name    string `json:"name"`
	Path    string `json:"path"`
	Allowed bool   `json:"allowed"`
	Missing bool   `json:"missing,omitempty"`
	Browser bool   `json:"browser,omitempty"`
}

func eligible(a native.Application) bool {
	return validLabel(a.Name) && !blockedUI.MatchString(a.Name) && safeText(a.Path, 1024)
}

// Both the UI and planner revalidate stored paths. Missing apps remain
// revocable, but are never offered to the model. Keep system ordering stable.
func grantedApps(installed []native.Application, p store.ComputerPreferences) []native.Application {
	var apps, custom []native.Application
	for _, a := range installed {
		if p.Allowed[a.Key] && eligible(a) {
			apps = append(apps, a)
		}
	}
	for path, name := range p.Applications {
		a, err := native.CustomApplication(path)
		if err == nil && a.Name == name && a.Path == path && eligible(a) {
			custom = append(custom, a)
		}
	}
	slices.SortFunc(custom, func(a, b native.Application) int { return strings.Compare(a.Name, b.Name) })
	return append(apps, custom...)
}

func (s *Service) installed() []native.Application {
	if provider, ok := s.Device.(interface{ Applications() []native.Application }); ok {
		return provider.Applications()
	}
	return nil
}

func (s *Service) AppOptions(p store.ComputerPreferences) []AppOption {
	installed := s.installed()
	options := []AppOption{}
	seen := map[string]bool{}
	add := func(a native.Application, allowed, missing bool) {
		if seen[a.Path] {
			return
		}
		seen[a.Path] = true
		key := a.Key
		if key == "other" {
			key = "application:" + a.Path
		}
		options = append(options, AppOption{Key: key, Name: a.Name, Path: a.Path, Allowed: allowed, Missing: missing, Browser: a.Key == "chrome"})
	}
	for _, a := range grantedApps(installed, p) {
		add(a, true, false)
	}
	for _, a := range installed {
		if eligible(a) {
			add(a, false, false)
		}
	}
	for path, name := range p.Applications {
		add(native.Application{Key: "other", Path: path, Name: name}, false, true)
	}
	for _, path := range native.CandidatePaths() {
		if seen[path] {
			continue
		}
		if a, err := native.CustomApplication(path); err == nil && eligible(a) {
			add(a, false, false)
		}
	}
	slices.SortFunc(options, func(a, b AppOption) int {
		if a.Allowed != b.Allowed {
			if a.Allowed {
				return -1
			}
			return 1
		}
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	return options
}

func (s *Service) SetPreference(key string, on bool) error {
	s.start.Lock()
	defer s.start.Unlock()
	ctx := context.Background()
	p, err := s.DB.ComputerPreferences(ctx)
	if err != nil {
		return err
	}
	switch key {
	case "localAI":
		p.DisableAI = !on
	case "autoCodex":
		if on && s.Next == nil {
			return ErrProfile
		}
		p.AutoCodex = on
	default:
		if path, custom := strings.CutPrefix(key, "application:"); custom {
			if on {
				// A UI toggle cannot provide an arbitrary executable path.
				if !slices.Contains(native.CandidatePaths(), path) {
					return native.ErrApplication
				}
				return s.grant(path, p)
			}
			if p.Applications[path] == "" {
				return ErrHelp
			}
			delete(p.Applications, path)
		} else {
			if !slices.ContainsFunc(s.installed(), func(a native.Application) bool { return a.Key == key && a.Key != "other" && eligible(a) }) {
				return ErrHelp
			}
			p.Allowed[key] = on
		}
	}
	if !on {
		s.stop("")
	}
	return s.DB.SaveComputerPreferences(ctx, p)
}

// Only a native picker can grant a path outside the discovered catalog.
func (s *Service) GrantApplication(path string) error {
	for _, a := range s.installed() {
		if path == a.Path {
			return s.SetPreference(a.Key, true)
		}
	}
	s.start.Lock()
	defer s.start.Unlock()
	p, e := s.DB.ComputerPreferences(context.Background())
	if e != nil {
		return e
	}
	return s.grant(path, p)
}
func (s *Service) grant(path string, p store.ComputerPreferences) error {
	a, e := native.CustomApplication(path)
	if e != nil || !eligible(a) {
		return native.ErrApplication
	}
	if p.Applications == nil {
		p.Applications = map[string]string{}
	}
	if p.Applications[a.Path] == a.Name {
		return nil
	}
	if len(p.Applications) >= 24 {
		return errors.New("Đã cấp quyền cho 24 ứng dụng bổ sung. Hãy gỡ một ứng dụng trước khi thêm.")
	}
	for _, other := range append(s.installed(), grantedApps(nil, p)...) {
		if strings.EqualFold(other.Name, a.Name) {
			return errors.New("Đã có ứng dụng cùng tên. Hãy gỡ quyền cũ trước.")
		}
	}
	p.Applications[a.Path] = a.Name
	return s.DB.SaveComputerPreferences(context.Background(), p)
}
