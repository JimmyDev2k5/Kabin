package computeruse

import "context"

type targets struct{ editor, chrome, autoCodex, localAI bool }

// Derive access from the validated plan before touching an application,
// reading a selection, calling the planner or writing a file.
func (p plan) targets() targets {
	if p.localAI {
		return targets{localAI: true}
	}
	if len(p.batch) > 0 {
		var all targets
		for _, child := range p.batch {
			u := child.targets()
			all.editor = all.editor || u.editor
			all.chrome = all.chrome || u.chrome
		}
		return all
	}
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
	case "word":
		pref.DisableWord, affected = !on, used.localAI
	case "localAI":
		pref.DisableAI, affected = !on, used.localAI
	case "calculator":
		pref.DisableCalculator, affected = !on, used.localAI
	case "paint":
		pref.DisablePaint, affected = !on, used.localAI
	case "explorer":
		pref.DisableExplorer, affected = !on, used.localAI
	case "editor":
		pref.Editor, affected = on, used.editor || used.localAI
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
