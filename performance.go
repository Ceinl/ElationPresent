package main

import (
	"fmt"
	"slices"

	a "github.com/Ceinl/elation/assets/animation"
	r "github.com/Ceinl/elation/assets/animation/render"
)

type frame struct {
	scene   a.Scene
	library *a.Scene
	catalog map[string]int
	sw      map[string]int
	opts    r.Options
	section string
	lod     int
	cam     int
}

func stage(k *a.Scene, lod int) *frame {
	f := &frame{library: k, catalog: map[string]int{}, sw: map[string]int{}, lod: lod}
	f.scene.Materials = slices.Clone(k.Materials)
	for i, m := range k.Materials {
		f.sw[m.Name] = i
	}
	for _, n := range k.Nodes {
		f.catalog[n.Name] = n.Mesh
	}
	f.opts = r.Options{Exposure: .76, Bloom: -.1, ShadowRadius: 6.3, ShadowCenter: v(0, 0, -2), KeyAzimuthDegrees: -11}
	return f
}
func (f *frame) camera(p V, q Q, lens float64) {
	f.cam = len(f.scene.Nodes)
	f.scene.Nodes = append(f.scene.Nodes, a.Node{Name: "Eyes", Mesh: -1, Skin: -1, Parent: -1, Local: a.Transform{Translation: p, Rotation: q, Scale: u(1)}, Camera: &a.Camera{YFOV: lens * pi / 180, Near: .016, Far: 100}})
}
func (f *frame) put(kind, paint string, p V, q Q, s V) {
	id, found := f.catalog[kind]
	if !found {
		panic(kind)
	}
	m := f.library.Meshes[id]
	mat, found := f.sw[paint]
	if !found {
		panic(paint)
	}
	m.Material = mat
	name := fmt.Sprintf("%s-%s-%03d", f.section, kind, len(f.scene.Nodes))
	m.Name = name
	f.scene.Nodes = append(f.scene.Nodes, a.Node{Name: name, Mesh: len(f.scene.Meshes), Parent: -1, Skin: -1, Local: a.Transform{Translation: p, Rotation: q, Scale: s}})
	f.scene.Meshes = append(f.scene.Meshes, m)
}
func (f *frame) bar(kind, paint string, p, b V, x, z float64) {
	d := b.Sub(p)
	if length(d) < .0001 {
		return
	}
	o := p.Lerp(b, .5)
	if kind == "reed" || kind == "disc" {
		o = p
	}
	f.put(kind, paint, o, align(d), v(x, length(d), z))
}
func (f *frame) bead(m string, p V, x, y, z float64) { f.put("bead", m, p, I, v(x, y, z)) }
func (f *frame) light(m string, c V) {
	mat := &f.scene.Materials[f.sw[m]]
	mat.Unlit = true
	mat.BaseColor = c
}

type group struct {
	*frame
	p V
	q Q
}

func (g group) at(p V) V                         { return g.p.Add(tr(g.q, p)) }
func (g group) part(k, m string, p V, q Q, s V)  { g.put(k, m, g.at(p), g.q.Mul(q), s) }
func (g group) line(m string, a, b V, r float64) { g.bar("reed", m, g.at(a), g.at(b), r, r) }
func (g group) pearl(m string, a V, r float64)   { g.part("bead", m, a, I, u(r)) }

var signs = []float64{-1, 1}

func mirX(p V, s float64) V { p.X *= s; return p }

func (f *frame) mask(p V, q Q) {
	f.section = "Colombina"
	g := group{f, p, q.Mul(ry(180))}
	for _, s := range signs {
		name := "wingR"
		if s < 0 {
			name = "wingL"
		}
		g.part(name, "milk", O, I, u(1))
		for j, a := range inside {
			g.line("ink", mirX(a, s), mirX(inside[(j+1)%len(inside)], s), .019)
		}
		brow := []V{{.168, .265, .245}, {.391, .432, .194}, {.643, .457, .105}, {1.037, .622, -.145}, {1.253, .82, -.275}}
		for j := 1; j < len(brow); j++ {
			g.line("ink", mirX(brow[j-1], s), mirX(brow[j], s), .034)
		}
		for j, p := range outside {
			if j < 4 || j > 5 {
				g.line("amber", mirX(p, s), mirX(outside[(j+1)%len(outside)], s), .018)
			}
		}
		g.part("spark", "amber", v(s*1.379, .37, .093), I, v(.109, .231, .025))
		g.part("bill", "scarlet", v(s*.57, -.35, .109), ry(12*s), v(.118, .215, .056))
		name = "tabR"
		if s < 0 {
			name = "tabL"
		}
		g.part(name, "milk", O, I, u(1))

	}
	g.part("bridge", "milk", v(0, -.021, .096), I, v(1, .84, .603))
}
func grip(s float64) grasp {
	w := v(2.242, .304, -.271)
	var h palmPose
	h[0] = [5]V{{.153, 0, 0}, {-.058, -.053, -.006}, {-.279, -.127, -.057}, {-.467, -.18, -.07}, {-.596, -.215, -.061}}
	for i := range 4 {
		y := .284 - .15*float64(i)
		x := []float64{1.287, 1.196, 1.268, 1.394}[i]
		h[i+1] = [5]V{v(1.739, y+.112, -.331).Sub(w), v(1.618, y+.046, -.32).Sub(w), v(x+.175, y+.013, -.273).Sub(w), v(x+.072, y, -.191).Sub(w), v(x, y, -.12598).Sub(w)}
	}
	h[5] = [5]V{{2.12, .321, -.243}, {1.936, .342, -.117}, {1.737, .296, .046}, {1.591, .172, .154}, {1.39, .073, .09291}}
	for j, p := range h[5] {
		h[5][j] = p.Sub(w)
	}
	return grasp{mirX(w, s), I, h}
}
func (f *frame) gloved(s float64, h grasp) {
	f.section = "POV"
	w := h.w
	a := w.Add(v(s*3.92, -4.23*ease(w.Y, 1, 4), 5.511))
	f.bar("sleeve", "night", w.Lerp(a, .031), a, .397, .404)
	f.bar("sleeve", "ink", w.Lerp(a, -.016), w.Lerp(a, .082), .235, .237)
	f.wearGlove(h, s)
}

var eye = v(0, 5.655, 7.711)
var look = rx(-35.85)

func (f *frame) pickup(n float64, cam V, gaze Q) {
	t := .716 + n*.104
	base := v(-.204, .33031, .572)
	lift := ease(n, 14, 36)
	p := base.Lerp(cam.Add(tr(gaze, v(-.408, .014, -.161))), lift).Add(v(.099, .176, .224).Mul(sin(lift * pi)))
	q := ry(21).Mul(rx(81.404)).Slerp(gaze, ease(n, 14.212, 30.727))
	f.mask(p, q)
	for _, s := range signs {
		a := ease(t, .963-.096*s, 2.013-.078*s)
		if a <= 0 {
			continue
		}
		h := grip(s)
		open := h
		open.w = open.w.Add(v(.49*s, .228, -.017))
		for i := 1; i < 5; i++ {
			for j := 1; j < 5; j++ {
				open.pose[i][j].Z -= float64(j) * .037
			}
		}
		for j := 1; j < 5; j++ {
			open.pose[5][j].Z += float64(j) * .021
		}
		h = open.mix(h, ease(a, .576, 1))
		for j := 1; j < 5; j++ {
			h.pose[5][j].Z += float64(j) * .246 * (1 - a) * ease(a, .735, .902)
		}
		h = h.world(p, q)
		h = h.move(v(s*1.66, .227, 3.934).Mul(1 - a).Add(v(.084*s, .286, .041).Mul(sin(pi * a))))
		f.gloved(s, h)
	}
}
func (f *frame) addStrip(name string, m a.Mesh) {
	f.scene.Nodes = append(f.scene.Nodes, a.Node{Name: name, Mesh: len(f.scene.Meshes), Skin: -1, Parent: -1, Local: a.IdentityTransform()})
	f.scene.Meshes = append(f.scene.Meshes, m)
}
