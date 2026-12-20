// Package render implements the terminal-independent software 3D renderer.
package render

import (
	"image/color"
	"math"

	"art-in-terminal/internal/gallery"
)

type Cell struct {
	Glyph rune
	RGB   [3]uint8
}

type Camera struct {
	Yaw, Pitch, Zoom float64
}

func DefaultCamera() Camera { return Camera{Yaw: .25, Pitch: .15, Zoom: 1} }

func (c *Camera) Rotate(yaw, pitch float64) {
	c.Yaw = math.Remainder(c.Yaw+yaw, 2*math.Pi)
	c.Pitch = clamp(c.Pitch+pitch, -math.Pi/2, math.Pi/2)
}

func (c *Camera) Magnify(factor float64) {
	c.Zoom = clamp(c.Zoom*factor, .3, 3)
}

type Frame struct {
	Width, Height int
	Cells         []Cell
	depth         []float64
}

func (f *Frame) resize(width, height int) {
	if f.Width != width || f.Height != height {
		f.Width, f.Height = width, height
		f.Cells = make([]Cell, width*height)
		f.depth = make([]float64, width*height)
	}
	clear(f.Cells)
	clear(f.depth)
}

type point struct {
	x, y, invZ       float64
	position, normal gallery.Vec3
	uv               gallery.UV
}

type rotation struct{ cy, sy, cp, sp float64 }

func (r rotation) apply(v gallery.Vec3) gallery.Vec3 {
	x, z := r.cy*v.X+r.sy*v.Z, -r.sy*v.X+r.cy*v.Z
	return gallery.Vec3{X: x, Y: r.cp*v.Y - r.sp*z, Z: r.sp*v.Y + r.cp*z}
}

func (f *Frame) Render(model *gallery.Model, camera Camera, width, height int) {
	if width < 1 || height < 1 {
		return
	}
	f.resize(width, height)
	if model == nil {
		return
	}
	r := rotation{math.Cos(camera.Yaw), math.Sin(camera.Yaw), math.Cos(camera.Pitch), math.Sin(camera.Pitch)}
	distance := 3.5
	focal := math.Min(float64(width)/2, float64(height)) * .42 * distance * camera.Zoom
	for _, triangle := range model.Triangles {
		var points [3]point
		for i, vertex := range triangle.Vertices {
			position := r.apply(vertex.Position)
			invZ := 1 / (distance - position.Z)
			points[i] = point{
				x:    float64(width)*.5 + position.X*focal*invZ*2,
				y:    float64(height)*.5 - position.Y*focal*invZ,
				invZ: invZ, position: position, normal: r.apply(vertex.Normal), uv: vertex.UV,
			}
		}
		f.triangle(points, triangle.Material)
	}
}

func clamp(value, min, max float64) float64 { return math.Max(min, math.Min(max, value)) }

func sub(a, b gallery.Vec3) gallery.Vec3 {
	return gallery.Vec3{X: a.X - b.X, Y: a.Y - b.Y, Z: a.Z - b.Z}
}
func cross(a, b gallery.Vec3) gallery.Vec3 {
	return gallery.Vec3{X: a.Y*b.Z - a.Z*b.Y, Y: a.Z*b.X - a.X*b.Z, Z: a.X*b.Y - a.Y*b.X}
}
func unit(v gallery.Vec3) gallery.Vec3 {
	length := math.Sqrt(v.X*v.X + v.Y*v.Y + v.Z*v.Z)
	if length < 1e-9 {
		return gallery.Vec3{}
	}
	return gallery.Vec3{X: v.X / length, Y: v.Y / length, Z: v.Z / length}
}
func dot(a, b gallery.Vec3) float64 { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }

func edge(a, b point, x, y float64) float64 { return (x-a.x)*(b.y-a.y) - (y-a.y)*(b.x-a.x) }

const ramp = ".:-=+*#%@"

func (f *Frame) triangle(p [3]point, material *gallery.Material) {
	area := edge(p[0], p[1], p[2].x, p[2].y)
	if math.Abs(area) < 1e-9 {
		return
	}
	minX := int(math.Max(0, math.Floor(math.Min(p[0].x, math.Min(p[1].x, p[2].x)))))
	maxX := int(math.Min(float64(f.Width-1), math.Ceil(math.Max(p[0].x, math.Max(p[1].x, p[2].x)))))
	minY := int(math.Max(0, math.Floor(math.Min(p[0].y, math.Min(p[1].y, p[2].y)))))
	maxY := int(math.Min(float64(f.Height-1), math.Ceil(math.Max(p[0].y, math.Max(p[1].y, p[2].y)))))
	face := unit(cross(sub(p[1].position, p[0].position), sub(p[2].position, p[0].position)))
	light := gallery.Vec3{X: -.36, Y: .56, Z: .75}
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			px, py := float64(x)+.5, float64(y)+.5
			a := edge(p[1], p[2], px, py) / area
			b := edge(p[2], p[0], px, py) / area
			c := 1 - a - b
			if a < -1e-9 || b < -1e-9 || c < -1e-9 {
				continue
			}
			z := a*p[0].invZ + b*p[1].invZ + c*p[2].invZ
			i := y*f.Width + x
			if z <= f.depth[i] {
				continue
			}
			// Perspective-correct interpolation of UVs and normals.
			a, b, c = a*p[0].invZ/z, b*p[1].invZ/z, c*p[2].invZ/z
			u := a*p[0].uv.U + b*p[1].uv.U + c*p[2].uv.U
			v := a*p[0].uv.V + b*p[1].uv.V + c*p[2].uv.V
			rgb, visible := sample(material, u, v)
			if !visible {
				continue
			}
			normal := unit(gallery.Vec3{
				X: a*p[0].normal.X + b*p[1].normal.X + c*p[2].normal.X,
				Y: a*p[0].normal.Y + b*p[1].normal.Y + c*p[2].normal.Y,
				Z: a*p[0].normal.Z + b*p[1].normal.Z + c*p[2].normal.Z,
			})
			if normal == (gallery.Vec3{}) {
				normal = face
			}
			if normal.Z < 0 {
				normal = gallery.Vec3{X: -normal.X, Y: -normal.Y, Z: -normal.Z}
			}
			shade := .32 + .68*math.Max(0, dot(normal, light))
			luma := .2126*rgb[0] + .7152*rgb[1] + .0722*rgb[2]
			density := clamp(.65*shade+.35*luma, 0, 1)
			cell := Cell{Glyph: rune(ramp[int(density*float64(len(ramp)-1))])}
			for j, value := range rgb {
				cell.RGB[j] = uint8(clamp(value*shade, 0, 1)*255 + .5)
			}
			f.Cells[i], f.depth[i] = cell, z
		}
	}
}

func sample(mat *gallery.Material, u, v float64) ([3]float64, bool) {
	if mat == nil {
		return [3]float64{.8, .8, .8}, true
	}
	rgb := mat.Color
	if mat.Texture == nil {
		return rgb, true
	}
	bounds := mat.Texture.Bounds()
	u -= math.Floor(u)
	v -= math.Floor(v)
	x := bounds.Min.X + int(u*float64(bounds.Dx()))
	y := bounds.Min.Y + int((1-v)*float64(bounds.Dy()))
	if y >= bounds.Max.Y {
		y = bounds.Max.Y - 1
	}
	pixel := color.NRGBAModel.Convert(mat.Texture.At(x, y)).(color.NRGBA)
	if pixel.A < 128 {
		return rgb, false
	}
	rgb[0] *= float64(pixel.R) / 255
	rgb[1] *= float64(pixel.G) / 255
	rgb[2] *= float64(pixel.B) / 255
	return rgb, true
}
