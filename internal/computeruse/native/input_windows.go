package native

func (p *winPanel) Rearm() bool {
	if p.closing.Load() || !Ready() {
		return false
	}
	p.last.Store(input())
	p.changed.Swap(false)
	p.revoked.Store(false)
	if p.changed.Load() || p.cmd.Load() != 0 {
		p.revoked.Store(true)
		return false
	}
	return true
}

// Execute on the pinned panel thread. After acceptance the sender always
// joins the callback, including when the caller has cancelled.
func (p *winPanel) invoke(fn func()) bool {
	joined := make(chan struct{})
	select {
	case <-p.done:
		return false
	case p.actions <- func() { defer close(joined); fn() }:
		<-joined
		return true
	}
}
