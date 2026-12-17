package computeruse

import "context"

type targets struct{ editor, chrome, autoCodex bool }

// Derive access from the validated plan before touching an application,
// reading a selection, calling the planner or writing a file.
func (p plan) targets() targets {
	if c := p.agent; c != nil {
		return targets{editor: c.launch || c.editor || c.read && c.site == "", chrome: c.site != ""}
	}
	return targets{editor: p.open || p.editor || p.lookup || p.selection && p.site == "", chrome: p.site != ""}
}

func (s *Service) SetPreference(key string, on bool) error {
	s.start.Lock()
	defer s.start.Unlock()
	ctx := context.Background()
	pref, err := s.DB.ComputerPreferences(ctx)
	if err != nil {
		return err
	}
	s.mu.Lock()
	var used targets
	if s.task != nil && s.task.Running {
		used = s.task.targets
	}
	s.mu.Unlock()
	var affected bool
	switch key {
	case "editor":
		pref.Editor, affected = on, used.editor
	case "chrome":
		pref.Chrome, affected = on, used.chrome
	case "autoCodex":
		if on && s.Next == nil {
			return ErrProfile
		}
		pref.AutoCodex, affected = on, used.autoCodex
	default:
		return ErrHelp
	}
	if !on && affected {
		s.stop("")
	}
	return s.DB.SaveComputerPreferences(ctx, pref)
}
