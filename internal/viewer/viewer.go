// Package viewer owns camera state, gallery navigation and terminal input.
package viewer

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"art-in-terminal/internal/gallery"
	"art-in-terminal/internal/render"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/uniseg"
)

const frameInterval = time.Second / 60

var (
	baseStyle     = tcell.StyleDefault.Background(tcell.ColorBlack).Foreground(tcell.ColorSilver)
	headingStyle  = baseStyle.Foreground(tcell.ColorWhite).Bold(true)
	selectedStyle = baseStyle.Foreground(tcell.ColorBlack).Background(tcell.ColorTeal)
)

type Viewer struct {
	entries           []gallery.Entry
	model             *gallery.Model
	current, selected int
	camera            render.Camera
	frame             render.Frame
	auto, mono, menu  bool
	dragging          bool
	mouseX, mouseY    int
	status            string
}

func New(entries []gallery.Entry, initial int) (*Viewer, error) {
	if initial < 0 || initial >= len(entries) {
		return nil, fmt.Errorf("invalid initial model")
	}
	v := &Viewer{entries: entries, camera: render.DefaultCamera()}
	if err := v.load(initial); err != nil {
		return nil, err
	}
	return v, nil
}

func (v *Viewer) load(index int) error {
	model, err := v.entries[index].Load()
	if err != nil {
		return err
	}
	v.model, v.current, v.selected = model, index, index
	v.camera = render.DefaultCamera()
	v.status = ""
	return nil
}

func (v *Viewer) change(index int) {
	if err := v.load(index); err != nil {
		v.status = fmt.Sprintf("Model could not load: %v", err)
	}
}

func (v *Viewer) step(offset int) {
	v.change((v.current + offset + len(v.entries)) % len(v.entries))
}

func (v *Viewer) handle(event tcell.Event) (quit, dirty bool) {
	switch e := event.(type) {
	case *tcell.EventResize:
		return false, true
	case *tcell.EventKey:
		if e.Key() == tcell.KeyCtrlC || e.Key() == tcell.KeyRune && (e.Rune() == 'q' || e.Rune() == 'Q') {
			return true, false
		}
		if v.menu {
			switch e.Key() {
			case tcell.KeyEscape, tcell.KeyTab:
				v.menu = false
			case tcell.KeyUp:
				v.selected = (v.selected + len(v.entries) - 1) % len(v.entries)
			case tcell.KeyDown:
				v.selected = (v.selected + 1) % len(v.entries)
			case tcell.KeyEnter:
				v.change(v.selected)
				v.menu = false
			default:
				return false, false
			}
			return false, true
		}
		switch e.Key() {
		case tcell.KeyTab:
			v.menu = true
			v.selected = v.current
			v.dragging = false
		case tcell.KeyLeft:
			v.camera.Rotate(-.12, 0)
		case tcell.KeyRight:
			v.camera.Rotate(.12, 0)
		case tcell.KeyUp:
			v.camera.Rotate(0, -.12)
		case tcell.KeyDown:
			v.camera.Rotate(0, .12)
		case tcell.KeyRune:
			switch e.Rune() {
			case 'a', 'A':
				v.camera.Rotate(-.12, 0)
			case 'd', 'D':
				v.camera.Rotate(.12, 0)
			case 'w', 'W':
				v.camera.Rotate(0, -.12)
			case 's', 'S':
				v.camera.Rotate(0, .12)
			case '+', '=':
				v.camera.Magnify(1.1)
			case '-', '_':
				v.camera.Magnify(1 / 1.1)
			case ' ':
				v.auto = !v.auto
			case 'r', 'R':
				v.camera = render.DefaultCamera()
			case 'c', 'C':
				v.mono = !v.mono
			case '[':
				v.step(-1)
			case ']':
				v.step(1)
			default:
				return false, false
			}
		default:
			return false, false
		}
		return false, true
	case *tcell.EventMouse:
		x, y := e.Position()
		buttons := e.Buttons()
		if v.menu {
			v.dragging = false
			return false, false
		}
		if buttons&tcell.WheelUp != 0 {
			v.camera.Magnify(1.1)
			return false, true
		}
		if buttons&tcell.WheelDown != 0 {
			v.camera.Magnify(1 / 1.1)
			return false, true
		}
		if buttons&tcell.Button1 == 0 {
			v.dragging = false
			return false, false
		}
		if !v.dragging {
			v.dragging = true
			v.mouseX, v.mouseY = x, y
			return false, false
		}
		v.camera.Rotate(float64(x-v.mouseX)*.045, float64(y-v.mouseY)*.085)
		v.mouseX, v.mouseY = x, y
		return false, true
	}
	return false, false
}

func putText(screen tcell.Screen, x, y int, text string, style tcell.Style) {
	width, height := screen.Size()
	if y < 0 || y >= height {
		return
	}
	// Iterate through grapheme clusters so Korean labels and combined characters fit.
	graphemes := uniseg.NewGraphemes(text)
	for graphemes.Next() {
		runes := graphemes.Runes()
		w := graphemes.Width()
		if len(runes) == 0 || w < 1 {
			continue
		}
		if x+w > width {
			break
		}
		// Avoid control characters from external metadata.
		if runes[0] < 32 || runes[0] == 127 {
			runes = []rune{' '}
			w = 1
		}
		screen.SetContent(x, y, runes[0], runes[1:], style)
		x += w
	}
}

func (v *Viewer) draw(screen tcell.Screen) {
	width, height := screen.Size()
	screen.SetStyle(baseStyle)
	screen.Clear()
	if width < 24 || height < 8 {
		putText(screen, 0, 0, "Resize terminal (24x8 minimum)", headingStyle)
		screen.Show()
		return
	}
	entry := v.entries[v.current]
	colors := screen.Colors()
	putText(screen, 1, 0, fmt.Sprintf("ART IN TERMINAL   [%d/%d] %s", v.current+1, len(v.entries), entry.Name), headingStyle)
	if v.menu {
		putText(screen, 1, 2, "MODEL GALLERY  •  Enter select  /  Esc close", headingStyle)
		visible := height - 6
		first := max(0, min(v.selected-visible+1, len(v.entries)-visible))
		for i := first; i < len(v.entries) && i < first+visible; i++ {
			style := baseStyle
			marker := "  "
			if i == v.selected {
				style = selectedStyle
				marker = "> "
			}
			putText(screen, 2, 3+i-first, marker+v.entries[i].Name, style)
		}
	} else {
		viewHeight := height - 5
		v.frame.Render(v.model, v.camera, width, viewHeight)
		for y := 0; y < viewHeight; y++ {
			for x := 0; x < width; x++ {
				cell := v.frame.Cells[y*width+x]
				if cell.Glyph == 0 {
					continue
				}
				style := baseStyle
				if !v.mono && colors > 0 {
					style = style.Foreground(tcell.NewRGBColor(int32(cell.RGB[0]), int32(cell.RGB[1]), int32(cell.RGB[2])))
				} else {
					style = style.Foreground(tcell.ColorWhite)
				}
				screen.SetContent(x, y+1, cell.Glyph, nil, style)
			}
		}
	}
	label := "Color"
	if v.mono || colors == 0 {
		label = "Mono"
	}
	if v.auto {
		label += " • Auto rotate"
	}
	putText(screen, 1, height-4, fmt.Sprintf("%s | Zoom %.1fx | %s", label, v.camera.Zoom, entry.License), headingStyle)
	putText(screen, 1, height-3, "Source: "+strings.ReplaceAll(entry.Source, "\n", " "), baseStyle)
	if v.status != "" {
		putText(screen, 1, height-2, v.status, baseStyle.Foreground(tcell.ColorYellow))
	} else {
		putText(screen, 1, height-2, "Arrows/WASD/Drag: rotate   +/-/Scroll: zoom   Space: auto", baseStyle)
	}
	putText(screen, 1, height-1, "Tab: gallery   [ ]: model   C: color   R: reset   Q: quit", baseStyle)
	screen.Show()
}

func (v *Viewer) Run(ctx context.Context, screen tcell.Screen) error {
	if err := screen.Init(); err != nil {
		return err
	}
	defer screen.Fini()
	screen.HideCursor()
	screen.EnableMouse(tcell.MouseButtonEvents | tcell.MouseDragEvents)
	defer screen.DisableMouse()
	events := make(chan tcell.Event, 32)
	stop := make(chan struct{})
	defer close(stop)
	go screen.ChannelEvents(events, stop)
	ticker := time.NewTicker(frameInterval)
	defer ticker.Stop()
	dirty := true
	last := time.Now()
	for {
		select {
		case <-ctx.Done():
			return nil
		case event, ok := <-events:
			if !ok {
				return nil
			}
			if _, ok := event.(*tcell.EventResize); ok {
				screen.Sync()
			}
			quit, changed := v.handle(event)
			if quit {
				return nil
			}
			dirty = dirty || changed
		case now := <-ticker.C:
			elapsed := math.Min(now.Sub(last).Seconds(), .1)
			last = now
			if v.auto && !v.menu && !v.dragging {
				v.camera.Rotate(elapsed*.65, 0)
				dirty = true
			}
			if dirty {
				v.draw(screen)
				dirty = false
			}
		}
	}
}
