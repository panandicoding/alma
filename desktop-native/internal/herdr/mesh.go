package herdr

// One chat, told once. Computers whose cores are connected (`hc machine
// add`) each list the other's terminals among their own, so with such a
// computer paired to this app as well, an agent's change came from both:
// two alerts, and two on the Dock. Rows are the same terminal when MeshKey
// says so, never by title. The sidebar's rule is app/hds_once.go.

// MeshHost is one of the computers followed and what it says it runs.
type MeshHost struct {
	ID    string
	State *State
}

// MeshPane is a pane on one of them.
type MeshPane struct{ Host, Pane string }

// MeshTellers is, for every terminal of hosts, the place in hosts of the one
// that speaks for it: its own computer while that one answers, else the
// first that answers and reaches it, else its own again, as last seen. nil
// when none of hosts lists another computer's terminals.
type MeshTellers map[MeshKey]int

func MeshTellersOf(hosts []MeshHost) MeshTellers {
	if len(hosts) < 2 || !meshReaches(hosts) {
		return nil
	}
	type pick struct{ host, rank int }
	best := map[MeshKey]pick{}
	for i, h := range hosts {
		s := h.State
		answers := s.Available == AvailYes && s.Connected && s.Live && s.HerdrOnline
		for j := range s.Snapshot.Panes {
			k, own, ok := s.Snapshot.Panes[j].MeshKey()
			if !ok {
				continue
			}
			rank := 1
			switch {
			case own && answers:
				rank = 4
			case answers:
				rank = 3
			case own:
				rank = 2
			}
			if rank > best[k].rank {
				best[k] = pick{i, rank}
			}
		}
	}
	out := make(MeshTellers, len(best))
	for k, b := range best {
		out[k] = b.host
	}
	return out
}

func meshReaches(hosts []MeshHost) bool {
	for _, h := range hosts {
		for j := range h.State.Snapshot.Panes {
			if _, own, ok := h.State.Snapshot.Panes[j].MeshKey(); ok && !own {
				return true
			}
		}
	}
	return false
}

// Elsewhere is whether another computer than hosts[i], which lists p, speaks
// for it.
func (m MeshTellers) Elsewhere(i int, p *Pane) bool {
	if len(m) == 0 {
		return false
	}
	k, _, ok := p.MeshKey()
	if !ok {
		return false
	}
	at, ok := m[k]
	return ok && at != i
}

// MeshTwins is where else hosts list the terminal that pane runs in on host.
func MeshTwins(hosts []MeshHost, host, pane string) []MeshPane {
	var key MeshKey
	known := false
	for _, h := range hosts {
		if h.ID == host {
			if p := h.State.Snapshot.FindPane(pane); p != nil {
				key, _, known = p.MeshKey()
			}
		}
	}
	if !known {
		return nil
	}
	var out []MeshPane
	for _, h := range hosts {
		if h.ID == host {
			continue
		}
		for j := range h.State.Snapshot.Panes {
			p := &h.State.Snapshot.Panes[j]
			if k, _, ok := p.MeshKey(); ok && k == key {
				out = append(out, MeshPane{h.ID, p.ID})
			}
		}
	}
	return out
}
