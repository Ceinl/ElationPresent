package main

import (
	"image"
	"image/color"
	"math"

	aa "github.com/Ceinl/elation/assetanim"
	bp "github.com/Ceinl/elation/assetblueprint"
	a "github.com/Ceinl/elation/assets/animation"
)

// Reusable geometry, face and room paint, and the three tessellation levels.
type V = a.Vec3
type Q = a.Quat
type G = bp.Geometry
type S = bp.Shape
type F = [3]int
type P = [2]float64

const pi = math.Pi

var sin, cos, abs = math.Sin, math.Cos, math.Abs

func v(x, y, z float64) V { return V{x, y, z} }

var X, Y, Z, O, I = v(1, 0, 0), v(0, 1, 0), v(0, 0, 1), V{}, a.QIdentity()

func u(s float64) V             { return v(s, s, s) }
func rot(axis V, deg float64) Q { return a.AxisAngle(axis, deg*pi/180) }
func rx(d float64) Q            { return rot(X, d) }
func ry(d float64) Q            { return rot(Y, d) }
func rz(d float64) Q            { return rot(Z, d) }
func tr(q Q, p V) V             { return a.TRS(a.Transform{Rotation: q, Scale: u(1)}).Vector(p) }
func align(d V) Q {
	d = d.Unit()
	if d.Y < -.999999 {
		return rx(180)
	}
	if d.Y > .999999 {
		return I
	}
	return a.AxisAngle(Y.Cross(d).Unit(), math.Acos(d.Y))
}
func length(p V) float64 { return math.Sqrt(p.Dot(p)) }
func ok(e error) {
	if e != nil {
		panic(e)
	}
}
func clamp(x float64) float64      { return min(1., max(0., x)) }
func ease(t, l, h float64) float64 { x := clamp((t - l) / (h - l)); return x * x * (3 - 2*x) }
func key(t float64, k ...float64) float64 {
	z := k[1]
	for i := 2; i < len(k); i += 2 {
		z += (k[i+1] - k[i-1]) * ease(t, k[i-2], k[i])
	}
	return z
}
func quad(g *G, a, b, c, d int) { g.Faces = append(g.Faces, F{a, b, c}, F{a, c, d}) }
func shape(g G, deg float64) S {
	s := g.Shape()
	s.Geometry.Shading = &aa.ShadingSpec{CreaseDegrees: &deg}
	return s
}

type row struct{ y, x, z, d, w float64 }

var level int

func ring(n int, rows ...row) G {
	if level > 0 {
		n = max(4, n/(level+1))
		if n%2 != 0 {
			n++
		}
		if level == 2 && len(rows) >= 4 {
			rows = []row{rows[0], rows[len(rows)/2], rows[len(rows)-1]}
		}
	}
	var g G
	for j, b := range rows {
		for i := range n {
			h := 2 * pi * float64(i) / float64(n)
			g.Vertices = append(g.Vertices, v(b.w+sin(h)*b.x, b.y, b.d+cos(h)*b.z))
			if j > 0 {
				l := (j-1)*n + i
				k := (j-1)*n + (i+1)%n
				quad(&g, l, k, k+n, l+n)
			}
		}
	}
	end := (len(rows) - 1) * n
	for i := 1; i < n-1; i++ {
		g.Faces = append(g.Faces, F{0, i + 1, i}, F{end, end + i, end + i + 1})
	}
	return g
}
func orb(n, m int) G {
	if level > 0 {
		m = max(3, m/(level+1))
	}
	var p []row
	for i := 0; i <= m; i++ {
		t := 1.5 * (float64(i)*2/float64(m) - 1)
		p = append(p, row{sin(t), cos(t), cos(t), 0, 0})
	}
	return ring(n, p...)
}
func skin(s S, w, h float64) S {
	s.Geometry.UVProjection = &aa.UVProjection{Origin: [3]float64{-w / 2, h / 2, 0}, U: [3]float64{w, 0, 0}, V: [3]float64{0, -h, 0}, HiddenUV: &P{.01, .01}}
	return s
}

// Front portrait paint in local face coordinates. Crown, nose, jaw and hair have their own planes.
func portrait() *image.NRGBA {
	const n = 768
	im := image.NewNRGBA(image.Rect(0, 0, n, n))
	inside := func(x, y float64, p ...P) bool {
		b := false
		for i, a := range p {
			z := p[(i+1)%len(p)]
			if (a[1] > y) != (z[1] > y) && x < (z[0]-a[0])*(y-a[1])/(z[1]-a[1])+a[0] {
				b = !b
			}
		}
		return b
	}
	for j := 0; j < n; j++ {
		y := 3 * (.5 - float64(j)/n)
		for i := 0; i < n; i++ {
			x := 3 * (float64(i)/n - .5)
			w := abs(x)
			c := 0xb86143
			if inside(w, y, P{.08, .27}, P{.41, .39}, P{.82, .22}, P{.74, .09}, P{.46, .16}, P{.18, .13}) {
				c = 0x74312c
			}
			if inside(w, y, P{.11, .27}, P{.43, .46}, P{.79, .28}, P{.47, .34}, P{.16, .2}) {
				c = 0x261525
			}
			if inside(w, y, P{.13, -.03}, P{.31, .124}, P{.49, .13}, P{.75, .07}, P{.53, -.095}, P{.32, -.13}) {
				c = 0x291424
			}
			if inside(w, y, P{.165, -.037}, P{.32, .053}, P{.49, .062}, P{.648, .024}, P{.504, -.076}, P{.32, -.095}) {
				c = 0xffecd0
				if math.Hypot(w-.395, y+.008) < .115 {
					c = 0x341921
				}
				if math.Hypot(x-.395*math.Copysign(1, x)+.025, y-.024) < .027 {
					c = 0xfff6e0
				}
			}
			if inside(w, y, P{.3, -.17}, P{.67, -.105}, P{.54, -.18}) {
				c = 0x9e3c35
			}
			if math.Hypot(x-.607, y+.24) < .027 {
				c = 0x49202a
			}
			if inside(w, y, P{0, -.643}, P{.105, -.61}, P{.328, -.63}, P{.137, -.755}, P{0, -.78}) {
				c = 0x8d2027
			}
			if inside(w, y, P{0, -.657}, P{.32, -.638}, P{.14, -.69}, P{0, -.69}) {
				c = 0x3a1220
			}
			if inside(w, y, P{0, -.72}, P{.17, -.71}, P{.1, -.75}, P{0, -.75}) {
				c = 0xee8060
			}
			im.SetNRGBA(i, j, color.NRGBA{byte(c >> 16), byte(c >> 8), byte(c), 255})
		}
	}
	return im
}
func wall() *image.NRGBA {
	im := image.NewNRGBA(image.Rect(0, 0, 512, 512))
	for j := range 512 {
		for i := range 512 {
			x, y := float64(i)/512-.5, float64(j)/512-.5
			g := math.Exp(-40 * (x*x + y*y))
			im.SetNRGBA(i, j, color.NRGBA{byte(7 + 14*g), byte(12 + 42*g), byte(22 + 54*g), 255})
		}
	}
	return im
}

// The two mirrored eye surrounds have true openings and an inset, bevelled lip.
var outside = []V{{.025, .23, .3}, {.26, .66, .155}, {.6, .70, .025}, {1.36, .97, -.34}, {1.18, .305, -.30}, {1.08, -.125, -.235}, {.8, -.33, -.06}, {.59, -.59, .038}, {.335, -.32, .147}, {.145, -.38, .302}, {.015, -.195, .414}, {.0, .035, .385}}
var inside = []V{{.126, .035, .204}, {.24, .145, .166}, {.454, .188, .117}, {.704, .18, .014}, {.93, .22, -.085}, {.803, .046, -.012}, {.673, -.093, .048}, {.48, -.17, .11}, {.331, -.15, .144}, {.222, -.115, .168}, {.158, -.07, .19}, {.132, -.028, .198}}

func wing(sign float64) S {
	var g G
	n := len(inside)
	for j := range 6 {
		for i, p := range inside {
			b := outside[i]
			q := []V{p, p.Lerp(b, .11).Add(Z.Mul(.035)), b.Lerp(p, .065).Add(Z.Mul(.026)), b, b.Sub(Z.Mul(.08)), p.Sub(Z.Mul(.08))}[j]
			q.X *= sign
			g.Vertices = append(g.Vertices, q)
			a := j*n + i
			b1 := j*n + (i+1)%n
			c := (b1 + n) % (6 * n)
			d := (a + n) % (6 * n)
			if sign > 0 {
				quad(&g, a, b1, c, d)
			} else {
				quad(&g, d, c, b1, a)
			}
		}
	}
	return shape(g, 28)
}
func kit() *bp.Source {
	s := bp.New("Intermezzo", 18000)
	for _, p := range [][2]string{{"cloth", "#102234"}, {"lining", "#283e52"}, {"night", "#09101d"}, {"ink", "#100d1b"}, {"skin", "#ba6143"}, {"mouth", "#622229"}, {"rouge", "#a81024"}, {"scarlet", "#cf1425"}, {"white", "#ffeac2"}, {"milk", "#fff4df"}, {"gold", "#e39732"}, {"steel", "#4d7590"}, {"wood", "#48353a"}, {"slate", "#203048"}, {"jade", "#1adac1"}, {"acid", "#faec54"}, {"flame", "#ff4a25"}, {"pink", "#f42978"}, {"blue", "#1b299e"}, {"violet", "#421069"}, {"eye", "#fffcec"}, {"deep", "#100c40"}, {"face", "#ffffff"}, {"wall", "#ffffff"}} {
		m := bp.Material{Name: p[0], Color: p[1]}
		rough := .82
		m.Roughness = &rough
		if p[0] == "gold" {
			m.Metallic = .56
			rough = .33
		}
		if p[0] == "face" {
			m.Atlas = "face.png"
			s.Images[m.Atlas] = portrait()
		}
		if p[0] == "wall" {
			m.Atlas = "wall.png"
			m.Unlit = true
			s.Images[m.Atlas] = wall()
		}
		s.Assembly.Materials = append(s.Assembly.Materials, m)
	}
	add := func(n string, b S, m string) { s.Add(n, b, m, O) }
	add("cube", bp.Box(1, 1, 1), "night")
	add("disc", bp.Cylinder(1, 1, 96), "gold")
	add("round", shape(orb(14, 9), 80), "skin")
	add("bead", shape(orb(8, 5), 60), "milk")
	add("reed", bp.Cylinder(1, 1, 7), "scarlet")
	add("bill", shape(ring(4, row{-1, .012, .012, 0, 0}, row{0, 1, 1, 0, 0}, row{1, .012, .012, 0, 0}), 15), "white")
	add("wingR", wing(1), "white")
	add("wingL", wing(-1), "white")
	add("bridge", shape(ring(6, row{-.73, .021, .038, .877, 0}, row{-.42, .187, .285, .553, 0}, row{-.265, .212, .25, .366, 0}, row{.094, .16, .145, .256, 0}, row{.34, .141, .102, .234, 0}, row{.53, .014, .013, .232, 0}), 22), "white")
	add("curtain", skin(bp.Box(1, 1, .01), 1, 1), "wall")
	add("faceform", skin(shape(ring(16, row{-1.131, .31, .29, .373, 0}, row{-1.04, .5, .52, .246, 0}, row{-.70, .746, .715, .087, 0}, row{-.276, .93, .866, .003, 0}, row{.045, .959, .855, 0, 0}, row{.425, .983, .91, -.024, 0}, row{.836, .878, .86, -.105, 0}, row{1.12, .61, .71, -.097, 0}, row{1.234, .35, .45, -.07, 0}), 54), 3, 3), "face")
	add("nose", shape(ring(6, row{-.478, .058, .041, .821, 0}, row{-.43, .172, .135, .882, 0}, row{-.35, .15, .177, .912, 0}, row{.123, .095, .069, .841, 0}), 28), "skin")
	add("mane", shape(ring(15, row{-.90, .499, .37, -.475, 0}, row{-.47, .856, .675, -.387, 0}, row{.275, 1.025, .892, -.22, 0}, row{.80, 1.078, 1.01, -.132, -.06}, row{1.148, .914, .89, -.051, -.113}, row{1.368, .55, .53, -.1, -.199}), 42), "ink")
	add("coat", shape(ring(12, row{-2, 1.44, .89, 0, 0}, row{.27, 1.25, .78, 0, 0}, row{1.84, 1.638, 1.036, 0, 0}, row{2.49, 1.865, .931, 0, 0}, row{2.822, 1.64, .792, 0, 0}, row{3.04, .65, .628, 0, 0}), 38), "cloth")
	add("sleeve", shape(ring(10, row{-.558, .66, .68, 0, 0}, row{-.407, 1, 1, 0, 0}, row{.238, .88, .88, 0, 0}, row{.485, .67, .67, 0, 0}, row{.57, .5, .5, 0, 0}), 44), "cloth")
	add("digit", shape(ring(8, row{-.565, .55, .55, 0, 0}, row{-.465, 1, 1, 0, 0}, row{.366, .885, .885, 0, 0}, row{.503, .66, .66, 0, 0}, row{.562, .25, .25, 0, 0}), 76), "white")
	add("palm", shape(ring(10, row{-.53, .62, .773, 0, 0}, row{-.25, .928, .98, 0, 0}, row{.287, 1, 1, 0, 0}, row{.484, .863, .769, 0, 0}), 52), "rouge")
	add("halo", shape(bp.Lathe([]bp.RadialPoint{{.98, -.01}, {1, -.01}, {1, .01}, {.98, .01}}, 112), 8), "jade")
	// Keep the material swatches addressable after native export.
	for i, p := range s.Assembly.Materials {
		add("swatch"+p.Name, bp.Box(.01, .01, .01), p.Name)
		s.Assembly.Parts[len(s.Assembly.Parts)-1].Pivot = [3]float64{float64(i) * .02, -4, 0}
	}
	return s
}
