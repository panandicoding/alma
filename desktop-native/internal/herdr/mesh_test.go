package herdr

import (
	"net/http"
	"slices"
	"sync"
	"testing"
	"time"
)

// meshState is a computer that answers, with an agent for each
// {pane, terminal, core, status}.
func meshState(panes ...[4]string) *State {
	var tabs, list []any
	for _, p := range panes {
		tabs = append(tabs, map[string]any{"tab_id": "tab:" + p[0], "workspace_id": "w"})
		list = append(list, map[string]any{"pane_id": p[0], "workspace_id": "w", "tab_id": "tab:" + p[0], "agent": "codex",
			"terminal_id": p[1], "machine_id": p[2], "agent_status": p[3], "terminal_title_stripped": "Fix the build"})
	}
	return &State{Available: AvailYes, HerdrOnline: true, Connected: true, Live: true, Snapshot: ParseSnapshot(map[string]any{"tabs": tabs, "panes": list})}
}

// Who speaks for a terminal two computers list: its own one while it
// answers, and always somebody.
func TestMeshTellers(t *testing.T) {
	down := func(s *State) *State { s.Connected = false; return s }
	mac := func() *State {
		return meshState([4]string{"hc:t3", "t3", "A", "idle"}, [4]string{"hc:box/t7", "box/t7", "B", "done"})
	}
	studio := func() *State {
		return meshState([4]string{"hc:t7", "t7", "B", "done"}, [4]string{"hc:t3", "t3", "B", "idle"})
	}
	for _, c := range []struct {
		name  string
		hosts []*State
		want  string // the panes another computer speaks for
	}{
		{"both answer", []*State{mac(), studio()}, "0:hc:box/t7"},
		{"the Studio is away", []*State{mac(), down(studio())}, "1:hc:t7"},
		{"neither answers", []*State{down(mac()), down(studio())}, "0:hc:box/t7"},
		{"a third computer two others reach", []*State{meshState([4]string{"hc:box/t7", "box/t7", "C", "idle"}), meshState([4]string{"hc:lab/t7", "lab/t7", "C", "idle"})}, "1:hc:lab/t7"},
		{"an older Alma says no core", []*State{meshState([4]string{"hc:box/t7", "box/t7", "", "done"}), studio()}, ""},
		{"another computer's t7", []*State{meshState([4]string{"hc:pc/t7", "pc/t7", "C", "done"}), studio()}, ""},
		{"each has a t7", []*State{meshState([4]string{"hc:t7", "t7", "A", "done"}), studio()}, ""},
		{"one computer", []*State{mac()}, ""},
	} {
		var hosts []MeshHost
		for i, s := range c.hosts {
			hosts = append(hosts, MeshHost{string(rune('0' + i)), s})
		}
		tellers, got := MeshTellersOf(hosts), ""
		for i, h := range hosts {
			for j := range h.State.Snapshot.Panes {
				if p := &h.State.Snapshot.Panes[j]; tellers.Elsewhere(i, p) {
					got += h.ID + ":" + p.ID
				}
			}
		}
		if got != c.want {
			t.Errorf("%s: %q is another's to tell, want %q", c.name, got, c.want)
		}
	}

	hosts := []MeshHost{{"local", mac()}, {"studio", studio()}}
	if got := MeshTwins(hosts, "local", "hc:box/t7"); !slices.Equal(got, []MeshPane{{"studio", "hc:t7"}}) {
		t.Errorf("the copy's twin: %v", got)
	}
	if got := MeshTwins(hosts, "studio", "hc:t7"); !slices.Equal(got, []MeshPane{{"local", "hc:box/t7"}}) {
		t.Errorf("the owner's twin: %v", got)
	}
	if got := MeshTwins(hosts, "local", "hc:t3"); got != nil {
		t.Errorf("this Mac's t3 and the Studio's: %v", got)
	}
}

// The Dock counts a question once and it is told once, by the computer it
// was asked on; once that one is away, by the one that still reaches it.
func TestNotifierTellsAMeshChatOnce(t *testing.T) {
	var mu sync.Mutex
	var moves, alerts []string
	badge := -1
	n := &Notifier{reg: NewRegistry("http://127.0.0.1:1", nil, nil), watched: map[string]func(){}, stores: map[string]*Store{}, last: -1}
	n.badge = func(c int) { mu.Lock(); badge = c; mu.Unlock() }
	n.alert = func(a Alert) { mu.Lock(); alerts = append(alerts, a.HostID+" "+a.PaneID); mu.Unlock() }
	n.OnMove(func(m Move) { mu.Lock(); moves = append(moves, m.HostID+" "+m.PaneID+" "+string(m.Now)); mu.Unlock() })
	for _, id := range []string{LocalHostID, "studio"} {
		n.stores[id] = NewStore(&Backend{HostID: id, Base: "http://127.0.0.1:1", HTTP: &http.Client{Timeout: 200 * time.Millisecond}})
	}
	for id, s := range n.stores {
		defer n.watch(id, s)()
	}
	set := func(id, status string) {
		p := [4]string{"hc:t9", "t9", "B", status}
		if id == LocalHostID {
			p = [4]string{"hc:box/t9", "box/t9", "B", status}
		}
		n.stores[id].update(func(s *State) {
			seq := s.Seq
			*s = *meshState(p)
			s.Seq = seq + 1
		})
	}
	want := func(step string, count int, move, alert []string) {
		t.Helper()
		for end := time.Now().Add(3 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
			mu.Lock()
			ok := len(alerts) >= len(alert)
			mu.Unlock()
			if ok {
				break
			}
		}
		time.Sleep(50 * time.Millisecond)
		mu.Lock()
		defer mu.Unlock()
		if badge != count || !slices.Equal(moves, move) || !slices.Equal(alerts, alert) {
			t.Fatalf("%s: the badge says %d, moves %q, alerts %q; want %d, %q, %q", step, badge, moves, alerts, count, move, alert)
		}
		moves, alerts = nil, nil
	}
	set(LocalHostID, "idle")
	set("studio", "idle")
	want("the first look", 0, nil, nil)
	// Whichever of the two hears of it first.
	set(LocalHostID, "blocked")
	set("studio", "blocked")
	want("a question", 1, []string{"studio hc:t9 blocked"}, []string{"studio hc:t9"})
	set("studio", "idle")
	set(LocalHostID, "idle")
	want("answered", 0, nil, nil)
	set("studio", "blocked")
	set(LocalHostID, "blocked")
	want("asked again", 1, []string{"studio hc:t9 blocked"}, []string{"studio hc:t9"})
	set("studio", "idle")
	set(LocalHostID, "idle")
	n.stores["studio"].update(func(s *State) { s.Connected = false })
	set(LocalHostID, "blocked")
	want("the Studio is away", 1, []string{LocalHostID + " hc:box/t9 blocked"}, []string{LocalHostID + " hc:box/t9"})
}
