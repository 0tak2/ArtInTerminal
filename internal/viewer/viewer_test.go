package viewer

import (
	"os"
	"path/filepath"
	"testing"

	"art-in-terminal/internal/gallery"
	"github.com/gdamore/tcell/v2"
)

func TestViewerNavigationAndDrag(t *testing.T) {
	root := t.TempDir()
	for _, id := range []string{"alpha", "beta"} {
		dir := filepath.Join(root, id)
		if err := os.Mkdir(dir, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "model.json"), []byte(`{"name":"`+id+`","source":"test","license":"CC0","model":"mesh.obj"}`), 0644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "mesh.obj"), []byte("v 0 0 0\nv 2 0 0\nv 0 2 0\nf 1 2 3\n"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	entries, err := gallery.Discover(root)
	if err != nil {
		t.Fatal(err)
	}
	v, err := New(entries, 0)
	if err != nil {
		t.Fatal(err)
	}
	key := func(k tcell.Key, r rune) { v.handle(tcell.NewEventKey(k, r, tcell.ModNone)) }
	key(tcell.KeyTab, 0)
	key(tcell.KeyDown, 0)
	key(tcell.KeyEnter, 0)
	if v.current != 1 || v.menu {
		t.Fatal("gallery did not switch models")
	}
	yaw := v.camera.Yaw
	v.handle(tcell.NewEventMouse(2, 2, tcell.Button1, tcell.ModNone))
	v.handle(tcell.NewEventMouse(5, 4, tcell.Button1, tcell.ModNone))
	if v.camera.Yaw == yaw {
		t.Fatal("drag did not rotate camera")
	}
	v.handle(tcell.NewEventMouse(5, 4, tcell.ButtonNone, tcell.ModNone))
	yaw = v.camera.Yaw
	v.handle(tcell.NewEventMouse(8, 8, tcell.ButtonNone, tcell.ModNone))
	if v.camera.Yaw != yaw {
		t.Fatal("pointer motion without pressed button rotated camera")
	}
	zoom := v.camera.Zoom
	v.handle(tcell.NewEventMouse(8, 8, tcell.WheelUp, tcell.ModNone))
	if v.camera.Zoom <= zoom {
		t.Fatal("wheel did not zoom")
	}
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(80, 25)
	v.draw(screen)
	cells, _, _ := screen.GetContents()
	hasASCII := false
	for i := 80; i < 80*21; i++ {
		if len(cells[i].Runes) > 0 && cells[i].Runes[0] != ' ' {
			hasASCII = true
			break
		}
	}
	if !hasASCII {
		t.Fatal("simulation screen contains no rendered model")
	}
}
