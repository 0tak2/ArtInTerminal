package gallery

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDiscoverMultipleModels(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"alpha", "beta"} {
		dir := filepath.Join(root, name)
		if err := os.Mkdir(dir, 0755); err != nil {
			t.Fatal(err)
		}
		metadata := `{"name":"` + name + `","source":"test","license":"CC0","model":"mesh.obj"}`
		if err := os.WriteFile(filepath.Join(dir, "model.json"), []byte(metadata), 0644); err != nil {
			t.Fatal(err)
		}
		mesh := "v 0 0 0\nv 2 0 0\nv 0 2 0\nf -3 -2 -1\n"
		if err := os.WriteFile(filepath.Join(dir, "mesh.obj"), []byte(mesh), 0644); err != nil {
			t.Fatal(err)
		}
	}
	models, err := Discover(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(models) != 2 || models[0].Name != "alpha" || models[1].Name != "beta" {
		t.Fatalf("unexpected models: %+v", models)
	}
	for _, entry := range models {
		model, err := entry.Load()
		if err != nil {
			t.Fatal(err)
		}
		if len(model.Triangles) != 1 {
			t.Fatalf("expected triangle in %s", entry.Name)
		}
	}
}

func TestDemoTextureAndMaterials(t *testing.T) {
	model, err := LoadOBJ("../../assets/models/demo/model.obj")
	if err != nil {
		t.Fatal(err)
	}
	if len(model.Triangles) != 12 {
		t.Fatalf("expected 12 triangles, got %d", len(model.Triangles))
	}
	textured := 0
	for _, triangle := range model.Triangles {
		if triangle.Material.Texture != nil {
			textured++
		}
	}
	if textured != 2 {
		t.Fatalf("expected two textured triangles, got %d", textured)
	}
}
