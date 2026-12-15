package main

import (
	"fmt"
	"math"
)

var inks = []struct{ name, hex string }{
	{"charcoal", "#0a061e"}, {"pool", "#153a42"}, {"blueblack", "#0c182e"}, {"evergreen", "#104348"},
	{"stage", "#140934"}, {"berry", "#530930"}, {"garnet", "#a50a2a"}, {"lacquer", "#e41528"},
	{"rouge", "#fc2946"}, {"salmon", "#ff6993"}, {"sherbet", "#ff9271"}, {"amber", "#ffb427"},
	{"lemon", "#ffe13b"}, {"cream", "#fff2c5"}, {"milkglass", "#fffde4"}, {"rain", "#33dee7"},
	{"jade", "#0096a6"}, {"violet", "#54259d"}, {"iris", "#b598ff"}, {"shade", "#28144b"},
	{"crushed", "#420722"}, {"redsilk", "#7d0c25"}, {"darkfold", "#22081a"}, {"goldleaf", "#ca7a2d"},
}

func rosette(n int, inner float64) S {
	var g G
	for j := 0; j < 2*n; j++ {
		a := pi * float64(j) / float64(n)
		size := 1.
		if j%2 != 0 {
			size = inner
		}
		g.Vertices = append(g.Vertices, v(cos(a)*size, sin(a)*size, 0))
	}
	g.Vertices = append(g.Vertices, v(0, 0, .5), v(0, 0, -.5))
	for i := range 2 * n {
		j := (i + 1) % (2 * n)
		g.Faces = append(g.Faces, F{i, j, 2 * n}, F{j, i, 2*n + 1})
	}
	return shape(g, 2)
}
func dart() S {
	g := G{Vertices: []V{{-.5, .5, 0}, {0, -.5, 0}, {.5, .5, 0}, {0, .33, -.5}}, Faces: []F{{0, 1, 2}, {0, 3, 1}, {2, 1, 3}, {2, 3, 0}}}
	return shape(g, 3)
}
func (g group) sub(p V, q Q) group                     { return group{g.frame, g.at(p), g.q.Mul(q)} }
func (g group) flat(m string, p V, x, y, z float64)    { g.part("cube", m, p, I, v(x, y, z)) }
func (g group) lozenge(m string, p V, x, y, d float64) { g.part("iris", m, p, rz(d), v(x, y, .012)) }
func (g group) flash(m string, p V, x, y, d float64)   { g.part("spark", m, p, rz(d), v(x, y, .02)) }
func (f *frame) dye(id int, from, via, to string, mix, settle float64) string {
	name := fmt.Sprintf("paint%02d", id)
	m := f.scene.Materials[f.sw[from]]
	m.Name = name
	m.Unlit = mix > .01
	m.BaseColor = m.BaseColor.Lerp(f.scene.Materials[f.sw[via]].BaseColor, mix).Lerp(f.scene.Materials[f.sw[to]].BaseColor, settle)
	f.sw[name] = len(f.scene.Materials)
	f.scene.Materials = append(f.scene.Materials, m)
	return name
}

type tile struct {
	p    V
	q    Q
	size V
}

func (t tile) blend(b tile, k float64) tile {
	return tile{t.p.Lerp(b.p, k), t.q.Slerp(b.q, k), t.size.Lerp(b.size, k)}
}

func (f *frame) take(n float64) {
	rush := ease(n, 65, 90)
	lean := ease(n, 4, 15) - ease(n, 16, 31)
	camera := eye.Add(v(-.121, -.586, -.659).Mul(lean)).Lerp(v(0, 3.15, 5.165), rush)
	gaze := look.Slerp(rx(-37.71), lean).Slerp(rx(-1.71), rush)
	twist := key(n, 42, 0, 54, 2.5, 63, -8, 78, 4, 94, 0)
	gaze = gaze.Mul(rz(twist))
	lens := 42. - 2.43*lean + 19*rush + key(n, 41, 0, 54, -3.1, 63, 4.731, 81, 0)
	f.camera(camera, gaze, lens)
	f.opts.Exposure = .87 + .799*ease(n, 48, 61)
	f.opts.DisableShadows = n >= 54
	f.opts.ShadowCenter = v(0, 0, 0)
	f.opts.ShadowRadius = 6.71
	f.opts.Bloom = -1
	if n <= 59 {
		for _, id := range []string{"crushed", "darkfold", "redsilk"} {
			m := &f.scene.Materials[f.sw[id]]
			m.BaseColor = m.BaseColor.Mul(.514 + .486*ease(n, 47, 59))
		}
	}
	f.section = "Wings"
	if n < 75 {
		f.oldStage(n)
	}
	for id := range 48 {
		f.panel(id, n)
	}
	if n < 37 {
		f.pickup(n, camera, gaze)
	}
	if n > 47 {
		f.joke(n)
	}
}

// A two-leaf table is the lid of a very shallow puppet stage.
func (f *frame) oldStage(n float64) {
	sink := ease(n, 53, 67)
	g := group{f, v(0, -sink*8, 0), I}
	g.flat("blueblack", v(0, -.481, 0), 9.51, .578, 5.28)
	g.flat("goldleaf", v(0, -.283, 0), 9.56, .05, 5.34)
	g.flat("goldleaf", v(0, -.686, 0), 9.56, .057, 5.34)
	g.flat("crushed", v(0, -.14, 0), 9.536, .033, 5.301)
	for _, s := range signs {
		g.flat("blueblack", v(s*4.26, -2.4, 2.226), .327, 4, .347)
		g.flat("amber", v(s*4.26, -.811, 2.226), .429, .224, .445)
	}
	for i := -13; i <= 13; i++ {
		g.lozenge("amber", v(float64(i)*.34, -.491, 2.654), .058, .058, 0)
	}
	g.flat("darkfold", v(0, -3.83, -4), 41, .1, 24)
	back := group{f, v(0, 0, -5.86-12*ease(n, 57, 74)), I}
	back.flat("darkfold", O, 55, 29, .19)
	for i := -23; i <= 23; i++ {
		x := float64(i) * .72
		c := []string{"crushed", "redsilk", "crushed", "darkfold"}[(i+24)%4]
		back.part("bulb", c, v(x, 4, .437+.112*sin(x*3)), rz(sin(x*.51)*2.91), v(.504, 12, .592))
		if i%4 == 1 {
			back.flat("goldleaf", v(x, -.2, 1.036), .023, 17, .025)
		}
	}
}

// Four walls of paint around a checkerboard floor. The long axis of every
// exploding tile becomes the long axis of its architectural destination.
func site(i int) (tile, string) {
	switch {
	case i < 12:
		return tile{v(float64(i)-5.5, 0, 1), rx(-90), v(1.002, 12.01, .069)}, "cream"
	case i < 28:
		j := i - 12
		s := 1.
		if j >= 8 {
			s = -1
		}
		return tile{v(s*6, 3.45, -4.25+1.5*float64(j%8)), ry(-90 * s), v(1.504, 6.91, .069)}, []string{"violet", "shade"}[j%2]
	case i < 36:
		return tile{v(-5.25+1.5*float64(i-28), 6.9, 1), rx(90), v(1.503, 12.01, .069)}, []string{"berry", "garnet"}[i%2]
	default:
		return tile{v(float64(i-36)-5.5, 3.45, -5), I, v(1.003, 6.91, .069)}, "stage"
	}
}
func (f *frame) panel(id int, n float64) {
	f.section = fmt.Sprintf("Leaf%02d", id)
	// Map polar order on the table to the same sector of the new room.
	j := []int{18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 32, 33, 34, 35, 36, 37, 38, 39, 15, 14, 13, 12, 11, 10, 9, 8, 3, 2, 1, 0, 47, 46, 45, 44, 4, 5, 6, 7, 16, 17, 30, 31, 40, 41, 42, 43}[id]
	cell := []int{3, 11, 2, 1, 10, 19, 0, 9, 8, 18, 17, 16, 24, 25, 26, 32, 33, 40, 27, 34, 41, 42, 35, 43, 44, 36, 45, 28, 37, 46, 47, 38, 39, 29, 30, 31, 23, 22, 21, 15, 14, 7, 6, 13, 20, 5, 12, 4}[j]
	col, row := cell%8, cell/8
	x := (float64(col) - 3.5) * 1.2
	z := (float64(row) - 2.5) * .9
	s := math.Copysign(1, x)
	hinge := s * 4.79
	flip := key(n, 40, 0, 44, .083, 54, 68, 57, 63)
	lift := rz(-s * flip)
	p := v(hinge, -.066, 0).Add(tr(lift, v(x-hinge, 0, z)))
	rest := tile{p, lift.Mul(rx(-90)), v(1.20002, .90002, .132)}
	dest, c := site(id)

	a := (float64(j) + .5) * 2 * pi / 48
	toward := v(-sin(a), cos(a), 0)
	burst := group{f, v(0, .753, .446), look}
	radius := 3.496 + .557*cos(a*5)
	if j%2 == 0 {
		radius += 1.228
	}
	face := rz(a * 180 / pi)
	splash := tile{burst.at(toward.Mul(radius).Add(v(0, 0, .431*sin(3*a)))), look.Mul(face).Mul(ry(17 * sin(a*9))), v(.375+.193*cos(a*4)+.179*float64(j%3), 4.315+1.21*sin(7*a), .074)}
	wait := sin(a*3) * 1.575
	pop := ease(n, 51.73+wait, 62.04+wait)
	land := ease(n, 64.165+wait, 83.306+2.721*cos(a*5))
	if id >= 36 {
		land = ease(n, 61+wait, 72+wait)
	}
	if id < 12 {
		land = ease(n, 62+.783*abs(float64(id)-5.5), 78+1.152*abs(float64(id)-5.5))
	}
	if id < 12 {
		dest.q = dest.q.Mul(rz(180))
	}

	t := rest.blend(splash, pop).blend(dest, land)
	// Give the travelling strips an open lane around the grinning portal.
	arc := sin(pi * land)
	if id >= 36 {
		t.p = t.p.Add(v(0, 0, -3.16).Mul(arc))
	} else if id < 12 {
		t.p = t.p.Add(v(.463*sin(a), -2.62, 1.17).Mul(arc))
	} else if id < 28 {
		t.p = t.p.Add(v(-2.18*math.Copysign(1, sin(a)), .265, .415).Mul(arc))
	} else {
		t.p = t.p.Add(v(0, 2.081, -.758).Mul(arc))
	}
	t.p = t.p.Add(v(0, -1.042, -1.30).Mul(sin(pi * pop)))

	shade := []string{"lacquer", "lemon", "salmon", "cream", "rouge", "rain", "amber", "garnet"}[j%8]
	ink := f.dye(id, "evergreen", shade, c, ease(n, 50+wait, 58+wait), ease(land, .135, .841))
	g := group{f, t.p, t.q}
	w, h, d := t.size.X, t.size.Y, t.size.Z
	g.flat(ink, O, w, h, d)
	trim := 1 - ease(n, 51.891, 56.28)
	if trim > .005 {
		for _, side := range signs {
			if col == 0 && side < 0 || col == 7 && side > 0 {
				g.flat("amber", v(side*.447*w, 0, .069), .024*trim, h, .009)
			}
			if row == 0 && side > 0 || row == 5 && side < 0 {
				g.flat("amber", v(0, side*.446*h, .069), w, .022*trim, .009)
			}
		}
		if col == 0 || col == 7 || row == 0 || row == 5 {
			g.flash("goldleaf", v(0, 0, .071), .106*trim, .165*trim, 0)
			if col > 0 && col < 7 {
				g.flat("goldleaf", v(-.6, 0, .074), .777*trim, .014, .008)
			}
			if row > 0 && row < 5 {
				g.flat("goldleaf", v(0, .414, .074), .011, .397*trim, .008)
			}
		}
	}
	// The finials on the travel strips return as the wall diamonds.
	if id >= 12 && id < 28 && pop > .01 {
		k := pop * (1 - land)
		if k > .006 {
			y := .034 * h
			g.flash("charcoal", v(0, y, .179), .321*k, .711*k, 13*k)
			g.flash("cream", v(0, y, .201), .252*k, .561*k, 13*k)
		}
	}
	if pop > .002 && land < .998 {
		k := pop * (1 - land)
		g.part("leaf", shade, v(0, -h*.499-.624*k, .008), I, v(w, 1.27*k, d))
		g.flat("cream", v(.371*w, 0, d*.52), .038*k, h*.953, .007)
		if j%3 == 1 {
			g.flat("charcoal", v(-.431*w, 0, d*.621), .049*k, h*.976, .015)
		}
	}
	if land > .136 {
		g.decorate(id, t.size, ease(land, .126, .923))
	}
}

func (g group) decorate(i int, size V, k float64) {
	w, h := size.X, size.Y
	z := size.Z * .5
	switch {
	case i < 12:
		for j := range 12 {
			if (i+j)%2 == 0 {
				g.flat("charcoal", v(0, h*((float64(j)+.5)/12-.5), z+.004), w*k, h/12, .011)
			}
		}
	case i < 28:
		g.flat("amber", v(-w*.494, 0, z+.009), .044, h*k, .021)
		g.flat("berry", v(0, -.388*h, z+.015), w*k, h*.224, .026)
		g.flat("amber", v(0, -.276*h, z+.034), w*k, .112, .031)
		g.flat("goldleaf", v(0, -.466*h, z+.034), w*k, .051, .031)
		for _, s := range signs {
			g.lozenge("cream", v(.259*s, -.369*h, z+.068), .086*k, .086*k, 0)
		}
		g.part("bill", "jade", v(0, .084*h, z+.029), I, v(w*.464, h*.323, .034).Mul(k))
		g.part("bill", "stage", v(0, .084*h, z+.104), I, v(w*.398, h*.257, .074).Mul(k))
		g.flash("lemon", v(0, .084*h, z+.192), .316*k, .702*k, 0)
	case i < 36:
		g.flat("amber", v(-w*.49, 0, z+.01), .058*k, h, .031)
		for j := range 8 {
			g.lozenge("cream", v(0, h*((float64(j)+.5)/8-.5), z+.043), .122*k, .122*k, 0)
		}
	default:
		g.flat("amber", v(0, -h*.467, z+.011), w*k, .127, .104)
	}
}
