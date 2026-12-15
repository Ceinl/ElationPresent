package main

import (
	"image"
	"image/color"
	"math"

	aa "github.com/Ceinl/elation/assetanim"
	bp "github.com/Ceinl/elation/assetblueprint"
	a "github.com/Ceinl/elation/assets/animation"
)

// Reusable geometry, the stage lighting pattern and the paper theatre.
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

// Light falling across the plaster and charcoal tabletop.
func planePaint(table bool) *image.NRGBA {
	const n = 768
	im := image.NewNRGBA(image.Rect(0, 0, n, n))
	for j := range n {
		for i := range n {
			x, y := float64(i)/n-.5, .5-float64(j)/n
			var r, g, b float64
			if table {
				k := x - y*.228 + .067
				lit := ease(k, -.218, -.138) * (1 - ease(k, .179, .307))
				lit *= math.Exp(-6.27*(y-.193)*(y-.193) - 15*k*k)
				r, g, b = 17+93*lit, 18+80*lit, 21+69*lit
			} else {
				lit := math.Exp(-47*(x-.092)*(x-.092) - 17*(y+.073)*(y+.073))
				k := x - .317*y - .086
				lit *= .29 + .71*ease(k, -.245, -.206)*(1-ease(k, .213, .299))
				r, g, b = 10+57*lit, 13+72*lit, 17+81*lit
			}
			im.SetNRGBA(i, j, color.NRGBA{byte(r), byte(g), byte(b), 255})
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
	s := bp.New("Intermezzo", 28000)
	for _, p := range [][2]string{{"night", "#0a0e15"}, {"ink", "#10121a"}, {"scarlet", "#d81b1e"}, {"carmine", "#871311"}, {"white", "#605150"}, {"milk", "#ffe9c7"}, {"wall", "#ffffff"}, {"plaster", "#0a1014"}, {"wood", "#ffffff"}, {"paper", "#ffffff"}, {"trace", "#151722"}, {"seat", "#951e11"}, {"rim", "#f15a39"}} {
		m := bp.Material{Name: p[0], Color: p[1]}
		rough := .95
		m.Roughness = &rough
		if p[0] == "wall" || p[0] == "wood" {
			m.Atlas = p[0] + ".png"
			m.Unlit = p[0] == "wall"
			s.Images[m.Atlas] = planePaint(p[0] == "wood")
		}
		s.Assembly.Materials = append(s.Assembly.Materials, m)
	}
	for _, tone := range inks {
		s.Assembly.Materials = append(s.Assembly.Materials, bp.Material{Name: tone.name, Color: tone.hex, Unlit: true})
	}
	add := func(n string, b S, m string) { s.Add(n, b, m, O) }
	add("tabR", temple(1), "milk")
	add("tabL", temple(-1), "milk")
	add("spark", rosette(4, .219), "milk")
	add("spike", rosette(13, .577), "milk")
	add("iris", rosette(40, .996), "milk")
	add("kite", rosette(4, .71), "milk")
	add("bulb", shape(orb(12, 7), 61), "milk")
	add("leaf", dart(), "milk")
	addSmile(add)
	add("curtain", skin(bp.Box(1, 1, .01), 1, 1), "wall")
	add("top", skin(bp.Box(1, 1, .01), 1, 1), "wood")
	add("cube", bp.Box(1, 1, 1), "night")
	add("bead", shape(orb(8, 5), 60), "milk")
	add("reed", bp.Cylinder(1, 1, 7), "scarlet")
	add("bill", shape(ring(4, row{-1, .012, .012, 0, 0}, row{0, 1, 1, 0, 0}, row{1, .012, .012, 0, 0}), 15), "white")
	add("wingR", wing(1), "white")
	add("wingL", wing(-1), "white")
	add("bridge", shape(ring(6, row{-.73, .021, .038, .877, 0}, row{-.42, .187, .285, .553, 0}, row{-.265, .212, .25, .366, 0}, row{.094, .16, .145, .256, 0}, row{.34, .141, .102, .234, 0}, row{.53, .014, .013, .232, 0}), 22), "white")
	add("sleeve", shape(ring(10, row{-.558, .66, .68, 0, 0}, row{-.407, 1, 1, 0, 0}, row{.238, .88, .88, 0, 0}, row{.485, .67, .67, 0, 0}, row{.57, .5, .5, 0, 0}), 44), "night")
	// Keep the material swatches addressable after native export.
	for i, p := range s.Assembly.Materials {
		add("swatch"+p.Name, bp.Box(.01, .01, .01), p.Name)
		s.Assembly.Parts[len(s.Assembly.Parts)-1].Pivot = [3]float64{float64(i) * .02, -4, 0}
	}
	return s
}

// The flat pinch surface tapers back into the bevel of each wing.
func temple(s float64) S {
	var g G
	for i, r := range [][5]float64{{.981, -.151, .248, -.094, -.167}, {1.094, -.162, .558, .067, -.289}, {1.176, -.201, .606, .081, -.027}, {1.338, -.246, .718, .081, -.027}, {1.493, -.235, .841, .081, -.027}, {1.566, -.091, .935, .081, -.027}} {
		x, lo, hi, top, bottom := s*r[0], r[1], r[2], r[3], r[4]
		g.Vertices = append(g.Vertices, v(x, lo, top), v(x, hi, top), v(x, hi, bottom), v(x, lo, bottom))
		if i > 0 {
			for j := range 4 {
				k := 4 * (i - 1)
				l := (j + 1) % 4
				quad(&g, k+j, k+j+4, k+l+4, k+l)
			}
		}
	}
	quad(&g, 0, 1, 2, 3)
	quad(&g, 20, 23, 22, 21)
	if s < 0 {
		for i, f := range g.Faces {
			g.Faces[i] = F{f[0], f[2], f[1]}
		}
	}
	return shape(g, 16)
}
