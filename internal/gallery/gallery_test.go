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

func TestGollyongpoSeed(t *testing.T) {
	entries, err := Discover("../../assets/models")
	if err != nil {
		t.Fatal(err)
	}
	if entries[0].Demo {
		t.Fatal("a real heritage model should precede the demo")
	}
	var entry Entry
	for _, candidate := range entries {
		if filepath.Base(candidate.Directory) == "gollyongpo" {
			entry = candidate
			break
		}
	}
	if entry.Name != "경복궁 곤룡포(왕)" || entry.Demo {
		t.Fatalf("expected the installed Gollyongpo model, got %+v", entry)
	}
	model, err := entry.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(model.Triangles) != 11058 {
		t.Fatalf("expected 11,058 triangles, got %d", len(model.Triangles))
	}
	for _, triangle := range model.Triangles {
		texture := triangle.Material.Texture
		if texture == nil || texture.Bounds().Dx() != 2048 || texture.Bounds().Dy() != 2048 {
			t.Fatal("expected the original 2048x2048 base-color texture")
		}
	}
}

func TestPensiveBodhisattvaSeed(t *testing.T) {
	const path = "../../assets/models/pensive-bodhisattva"
	model, err := LoadOBJ(filepath.Join(path, "model.obj"))
	if err != nil {
		t.Fatal(err)
	}
	if len(model.Triangles) != 11000 {
		t.Fatalf("expected 11,000 triangles after mesh decimation, got %d", len(model.Triangles))
	}
	for _, triangle := range model.Triangles {
		texture := triangle.Material.Texture
		if texture == nil || texture.Bounds().Dx() != 1024 || texture.Bounds().Dy() != 1024 {
			t.Fatal("expected the original 1024x1024 base-color texture")
		}
	}

	var size int64
	err = filepath.WalkDir(path, func(file string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		size += info.Size()
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if size > 5*1024*1024 {
		t.Fatalf("seed model must remain comparable in size to Gollyongpo, got %d bytes", size)
	}
}
