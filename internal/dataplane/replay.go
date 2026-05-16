package dataplane

type ReplayWindow struct {
	maxSeen uint64
	seen    map[uint64]struct{}
	window  uint64
}

func NewReplayWindow(window uint64) *ReplayWindow {
	return &ReplayWindow{
		seen:   make(map[uint64]struct{}),
		window: window,
	}
}

func (r *ReplayWindow) Accept(counter uint64) bool {
	if len(r.seen) == 0 {
		r.maxSeen = counter
		r.seen[counter] = struct{}{}
		return true
	}
	if counter > r.maxSeen {
		r.maxSeen = counter
		r.seen[counter] = struct{}{}
		r.gc()
		return true
	}
	if r.maxSeen-counter > r.window {
		return false
	}
	if _, ok := r.seen[counter]; ok {
		return false
	}
	r.seen[counter] = struct{}{}
	return true
}

func (r *ReplayWindow) gc() {
	floor := uint64(0)
	if r.maxSeen > r.window {
		floor = r.maxSeen - r.window
	}
	for k := range r.seen {
		if k < floor {
			delete(r.seen, k)
		}
	}
}
