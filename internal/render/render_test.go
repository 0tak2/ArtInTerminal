package render

import (
	"image"
	"image/color"
	"testing"

	"art-in-terminal/internal/gallery"
)

func triangle(z float64, material *gallery.Material) gallery.Triangle {
	return gallery.Triangle{
		Vertices: [3]gallery.Vertex{
			{Position: gallery.Vec3{X: -.8, Y: -.8, Z: z}},
			{Position: gallery.Vec3{X: .8, Y: -.8, Z: z}},
			{Position: gallery.Vec3{Y: .8, Z: z}},
		}, Material: material,
	}
}

func TestNearTriangleOccludesFarTriangle(t *testing.T) {
	near := triangle(.5, &gallery.Material{Color: [3]float64{1, 0, 0}})
	far := triangle(-.5, &gallery.Material{Color: [3]float64{0, 1, 0}})
	for _, triangles := range [][]gallery.Triangle{{far, near}, {near, far}} {
		var frame Frame
		frame.Render(&gallery.Model{Triangles: triangles}, Camera{Zoom: 1}, 80, 30)
		center := frame.Cells[15*80+40]
		if center.Glyph == 0 || center.RGB[0] == 0 || center.RGB[1] != 0 {
			t.Fatalf("near surface was not visible: %+v", center)
		}
	}
}

func TestUVTextureSampling(t *testing.T) {
	texture := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	texture.SetNRGBA(0, 0, color.NRGBA{R: 255, A: 255})
	texture.SetNRGBA(1, 1, color.NRGBA{B: 255, A: 255})
	texture.SetNRGBA(1, 0, color.NRGBA{G: 255, A: 0})
	material := &gallery.Material{Color: [3]float64{1, 1, 1}, Texture: texture}
	if rgb, visible := sample(material, .25, .75); !visible || rgb != ([3]float64{1, 0, 0}) {
		t.Fatalf("upper-left RGB: %v %v", rgb, visible)
	}
	if rgb, visible := sample(material, .75, .25); !visible || rgb != ([3]float64{0, 0, 1}) {
		t.Fatalf("lower-right RGB: %v %v", rgb, visible)
	}
	if _, visible := sample(material, .75, .75); visible {
		t.Fatal("transparent texture should be discarded")
	}
}

func TestRotateAndResize(t *testing.T) {
	model, err := gallery.LoadOBJ("../../assets/models/demo/model.obj")
	if err != nil {
		t.Fatal(err)
	}
	var frame Frame
	camera := DefaultCamera()
	frame.Render(model, camera, 80, 30)
	initial := append([]Cell(nil), frame.Cells...)
	camera.Rotate(.8, .4)
	frame.Render(model, camera, 80, 30)
	different := false
	for i, cell := range frame.Cells {
		if cell != initial[i] {
			different = true
			break
		}
	}
	if !different {
		t.Fatal("rotation should change the framebuffer")
	}
	frame.Render(model, camera, 30, 10)
	if len(frame.Cells) != 300 {
		t.Fatalf("invalid resized frame: %d", len(frame.Cells))
	}
}

func TestGollyongpoSeedColors(t *testing.T) {
	model, err := gallery.LoadOBJ("../../assets/models/gollyongpo/model.obj")
	if err != nil {
		t.Fatal(err)
	}
	var frame Frame
	frame.Render(model, Camera{Pitch: .1, Zoom: 1}, 120, 45)
	red, gold := 0, 0
	for _, cell := range frame.Cells {
		if cell.Glyph == 0 {
			continue
		}
		r, g, b := float64(cell.RGB[0]), float64(cell.RGB[1]), float64(cell.RGB[2])
		if r > 1.4*g && r > 1.4*b {
			red++
		}
		if r > 80 && g > 50 && r > g && g > 1.25*b {
			gold++
		}
	}
	if red < 100 || gold < 10 {
		t.Fatalf("expected both the red garment and its gold design, got red=%d gold=%d", red, gold)
	}
}

func TestPensiveBodhisattvaSeedRendering(t *testing.T) {
	model, err := gallery.LoadOBJ("../../assets/models/pensive-bodhisattva/model.obj")
	if err != nil {
		t.Fatal(err)
	}
	var frame Frame
	camera := Camera{Pitch: .1, Zoom: 1}
	frame.Render(model, camera, 120, 45)
	gold := 0
	for _, cell := range frame.Cells {
		if cell.Glyph != 0 && cell.RGB[0] > cell.RGB[1] && cell.RGB[1] > cell.RGB[2] {
			gold++
		}
	}
	if gold < 100 {
		t.Fatalf("expected the statue's gold surface to be rendered, got %d cells", gold)
	}
	initial := append([]Cell(nil), frame.Cells...)
	camera.Rotate(1.0, 0)
	frame.Render(model, camera, 120, 45)
	for i, cell := range frame.Cells {
		if cell != initial[i] {
			return
		}
	}
	t.Fatal("rotating the statue should change the frame")
}
