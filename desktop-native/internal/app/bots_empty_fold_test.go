package app

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/yetone/alma/desktop-native/internal/api"
)

// beApp is the sidebar of someone with no bot but Alma, whose card leads
// the list: Bots has none to list.
func beApp(t *testing.T) (*App, *ui.Tester) {
	t.Helper()
	a := shgApp(t, "project")
	a.sb.pers.id = "t1"
	a.bots.rooms = nil
	a.rcRoot().settingsTree = map[string]any{}
	if !a.sbBotsUnderCard() {
		t.Fatal("Alma's card is not drawn")
	}
	if n := len(a.sbBotsListed()); n != 0 {
		t.Fatalf("%d bots listed, want none", n)
	}
	a.sbTouch()
	tt := ui.NewTester(a.View, 1200, 800)
	mvFrames(tt, 10)
	return a, tt
}

// A click on a group's header folds it, whatever the group holds. Bots with
// no bot to list opened the Settings window instead, under an arrow that
// said it unfolds.
func TestBotsHeaderFoldsWithNoBots(t *testing.T) {
	a, tt := beApp(t)
	click := func(s string) {
		t.Helper()
		if err := tt.Click(s); err != nil {
			t.Fatal(err)
		}
		mvFrames(tt, 80)
	}
	if tt.HasText("New bot") {
		t.Fatal("an empty Bots is open before anyone opened it")
	}
	mvShot(t, tt, "bots-empty-shut")
	click("Bots")
	if a.settingsOpen {
		t.Fatal("a click on Bots opened Settings")
	}
	if !tt.HasText("New bot") || !a.sbBotsOpen("bots") {
		t.Fatalf("Bots did not unfold: %q", tt.Texts())
	}
	mvShot(t, tt, "bots-empty-open")
	click("Bots")
	if a.settingsOpen || tt.HasText("New bot") || a.sbBotsOpen("bots") {
		t.Fatalf("a second click did not fold Bots (settings open %v): %q", a.settingsOpen, tt.Texts())
	}

	// New bot is what opens Settings, on its form.
	click("Bots")
	click("New bot")
	if !a.settingsOpen || a.settingsTab != "bots" || !pageState[botsSettingsState](&a.sw, "bots").newOpen {
		t.Fatalf("New bot: settings open %v, tab %q", a.settingsOpen, a.settingsTab)
	}
}

// The bots waiting for a yes are what "(1 new)" counts: the group shows
// where they are.
func TestBotsEmptyShowsProposed(t *testing.T) {
	a, tt := beApp(t)
	a.bots.proposals = []api.BotProposal{{ID: "p1", Status: "pending"}}
	mvFrames(tt, 80)
	mvShot(t, tt, "bots-empty-proposed")
	if err := tt.Click("Proposed bots"); err != nil {
		t.Fatal(err)
	}
	mvFrames(tt, 2)
	if !a.settingsOpen || a.settingsTab != "bots" || pageState[botsSettingsState](&a.sw, "bots").newOpen {
		t.Fatalf("Proposed bots: settings open %v, tab %q", a.settingsOpen, a.settingsTab)
	}
}
