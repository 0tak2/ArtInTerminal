// Package gallery loads independently packaged textured OBJ models.
package gallery

import (
	"bufio"
	"encoding/json"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Vec3 struct{ X, Y, Z float64 }
type UV struct{ U, V float64 }
type Vertex struct {
	Position Vec3
	Normal   Vec3
	UV       UV
}
type Material struct {
	Color   [3]float64
	Texture image.Image
}
type Triangle struct {
	Vertices [3]Vertex
	Material *Material
}
type Model struct {
	Triangles []Triangle
}
type Entry struct {
	Name      string `json:"name"`
	Source    string `json:"source"`
	License   string `json:"license"`
	File      string `json:"model"`
	Demo      bool   `json:"demo,omitempty"`
	Directory string `json:"-"`
}

func Discover(root string) ([]Entry, error) {
	dirs, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	var entries []Entry
	for _, dir := range dirs {
		if !dir.IsDir() {
			continue
		}
		path := filepath.Join(root, dir.Name(), "model.json")
		data, err := os.ReadFile(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		var entry Entry
		if err := json.Unmarshal(data, &entry); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		if entry.Name == "" || entry.File == "" || entry.Source == "" || entry.License == "" {
			return nil, fmt.Errorf("%s: name, model, source and license are required", path)
		}
		if !filepath.IsLocal(entry.File) || strings.ToLower(filepath.Ext(entry.File)) != ".obj" {
			return nil, fmt.Errorf("%s: model must be a local OBJ path", path)
		}
		entry.Directory = filepath.Dir(path)
		entries = append(entries, entry)
	}
	if len(entries) == 0 {
		return nil, fmt.Errorf("no models found in %s", root)
	}
	// Prefer heritage models over the included renderer demonstration.
	for i, entry := range entries {
		if !entry.Demo {
			entries[0], entries[i] = entries[i], entries[0]
			break
		}
	}
	return entries, nil
}

func (e Entry) Load() (*Model, error) {
	return LoadOBJ(filepath.Join(e.Directory, e.File))
}

func fields(line string) []string {
	return strings.Fields(strings.SplitN(line, "#", 2)[0])
}

func numbers(words []string, n int) ([]float64, error) {
	if len(words) < n {
		return nil, fmt.Errorf("expected %d values", n)
	}
	out := make([]float64, n)
	for i := range out {
		v, err := strconv.ParseFloat(words[i], 64)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, fmt.Errorf("invalid number %q", words[i])
		}
		out[i] = v
	}
	return out, nil
}

func index(s string, size int) (int, error) {
	i, err := strconv.Atoi(s)
	if err != nil || i == 0 {
		return 0, fmt.Errorf("invalid index %q", s)
	}
	if i < 0 {
		i += size
	} else {
		i--
	}
	if i < 0 || i >= size {
		return 0, fmt.Errorf("index %q out of range", s)
	}
	return i, nil
}

func scan(path string, consume func([]string) error) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	s.Buffer(make([]byte, 4096), 4*1024*1024)
	line := 0
	for s.Scan() {
		line++
		words := fields(s.Text())
		if len(words) == 0 {
			continue
		}
		if err := consume(words); err != nil {
			return fmt.Errorf("%s:%d: %w", path, line, err)
		}
	}
	return s.Err()
}

func materialLibrary(path string, materials map[string]*Material) error {
	var current *Material
	return scan(path, func(w []string) error {
		switch w[0] {
		case "newmtl":
			if len(w) < 2 {
				return fmt.Errorf("missing material name")
			}
			current = &Material{Color: [3]float64{1, 1, 1}}
			materials[strings.Join(w[1:], " ")] = current
		case "Kd":
			if current == nil {
				return fmt.Errorf("Kd before newmtl")
			}
			values, err := numbers(w[1:], 3)
			if err != nil {
				return err
			}
			for i, v := range values {
				current.Color[i] = math.Max(0, math.Min(1, v))
			}
		case "map_Kd":
			if current == nil || len(w) < 2 {
				return fmt.Errorf("missing material or texture")
			}
			name := strings.Join(w[1:], " ")
			if !filepath.IsLocal(name) {
				return fmt.Errorf("texture path must be local: %s", name)
			}
			f, err := os.Open(filepath.Join(filepath.Dir(path), name))
			if err != nil {
				return err
			}
			img, _, err := image.Decode(f)
			f.Close()
			if err != nil {
				return err
			}
			current.Texture = img
		}
		return nil
	})
}

func LoadOBJ(path string) (*Model, error) {
	var positions, normals []Vec3
	var uvs []UV
	model := &Model{}
	materials := make(map[string]*Material)
	current := &Material{Color: [3]float64{.8, .8, .8}}
	err := scan(path, func(w []string) error {
		switch w[0] {
		case "v", "vn":
			values, err := numbers(w[1:], 3)
			if err != nil {
				return err
			}
			v := Vec3{values[0], values[1], values[2]}
			if w[0] == "v" {
				positions = append(positions, v)
			} else {
				normals = append(normals, v)
			}
		case "vt":
			values, err := numbers(w[1:], 2)
			if err != nil {
				return err
			}
			uvs = append(uvs, UV{values[0], values[1]})
		case "mtllib":
			if len(w) < 2 {
				return fmt.Errorf("missing material library")
			}
			name := strings.Join(w[1:], " ")
			if !filepath.IsLocal(name) {
				return fmt.Errorf("material library path must be local")
			}
			return materialLibrary(filepath.Join(filepath.Dir(path), name), materials)
		case "usemtl":
			name := strings.Join(w[1:], " ")
			var ok bool
			current, ok = materials[name]
			if !ok {
				return fmt.Errorf("unknown material %q", name)
			}
		case "f":
			if len(w) < 4 {
				return fmt.Errorf("face needs at least three vertices")
			}
			vertices := make([]Vertex, 0, len(w)-1)
			for _, token := range w[1:] {
				parts := strings.Split(token, "/")
				if len(parts) > 3 {
					return fmt.Errorf("invalid face vertex %q", token)
				}
				i, err := index(parts[0], len(positions))
				if err != nil {
					return err
				}
				v := Vertex{Position: positions[i]}
				if len(parts) > 1 && parts[1] != "" {
					i, err := index(parts[1], len(uvs))
					if err != nil {
						return err
					}
					v.UV = uvs[i]
				}
				if len(parts) > 2 && parts[2] != "" {
					i, err := index(parts[2], len(normals))
					if err != nil {
						return err
					}
					v.Normal = normals[i]
				}
				vertices = append(vertices, v)
			}
			for i := 1; i+1 < len(vertices); i++ {
				tri := Triangle{Vertices: [3]Vertex{vertices[0], vertices[i], vertices[i+1]}, Material: current}
				model.Triangles = append(model.Triangles, tri)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(model.Triangles) == 0 {
		return nil, fmt.Errorf("%s: no faces", path)
	}
	normalize(model)
	return model, nil
}

func normalize(model *Model) {
	min := Vec3{math.Inf(1), math.Inf(1), math.Inf(1)}
	max := Vec3{math.Inf(-1), math.Inf(-1), math.Inf(-1)}
	for _, t := range model.Triangles {
		for _, v := range t.Vertices {
			p := v.Position
			min.X, min.Y, min.Z = math.Min(min.X, p.X), math.Min(min.Y, p.Y), math.Min(min.Z, p.Z)
			max.X, max.Y, max.Z = math.Max(max.X, p.X), math.Max(max.Y, p.Y), math.Max(max.Z, p.Z)
		}
	}
	center := Vec3{(min.X + max.X) / 2, (min.Y + max.Y) / 2, (min.Z + max.Z) / 2}
	radius := 0.0
	for _, t := range model.Triangles {
		for _, v := range t.Vertices {
			p := v.Position
			radius = math.Max(radius, math.Hypot(math.Hypot(p.X-center.X, p.Y-center.Y), p.Z-center.Z))
		}
	}
	if radius == 0 {
		radius = 1
	}
	for i := range model.Triangles {
		for j := range model.Triangles[i].Vertices {
			p := &model.Triangles[i].Vertices[j].Position
			p.X, p.Y, p.Z = (p.X-center.X)/radius, (p.Y-center.Y)/radius, (p.Z-center.Z)/radius
		}
	}
}
