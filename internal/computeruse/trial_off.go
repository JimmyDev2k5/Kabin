//go:build !kabin_acp_trial

package computeruse

import "kabin/internal/drivers"

func SyntheticTrial(*drivers.Manager) NextStep { return nil }
