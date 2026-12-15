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
	f.opts = r.Options{Exposure: .72, Bloom: .085, ShadowRadius: 8.2, ShadowCenter: v(0, 2, -2), KeyAzimuthDegrees: 12}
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

func (f *frame) mask(p V, q Q) {
	f.section = "Colombina"
	g := group{f, p, q}
	for _, s := range signs {
		w := "wingR"
		if s < 0 {
			w = "wingL"
		}
		g.part(w, "milk", O, I, u(1))
		for i := range inside {
			j := (i + 1) % len(inside)
			mir := func(v V) V { v.X *= s; return v }
			g.line("ink", mir(inside[i]), mir(inside[j]), .028)
			g.line("gold", mir(outside[i]), mir(outside[j]), .028)
		}
		arc := []V{{.168, .265, .245}, {.391, .432, .194}, {.643, .457, .105}, {1.037, .622, -.145}, {1.253, .82, -.275}}
		for j := 1; j < len(arc); j++ {
			g.line("ink", mirX(arc[j-1], s), mirX(arc[j], s), .038)
		}
		g.part("bill", "scarlet", v(s*.57, -.35, .126), ry(12*s), v(.111, .195, .049))
		g.part("bill", "gold", v(s*.99, .387, -.094), ry(18*s).Mul(rz(-s*32)), v(.063, .13, .045))
		g.pearl("gold", v(s*1.355, .96, -.344), .056)
		for j := range 4 {
			a := float64(j) / 3
			g.pearl("gold", v(s*(.272+a*.42), .504+.044*a, .207-.119*a), .029)
		}
	}
	g.part("bridge", "white", O, I, u(1))
	g.part("bill", "scarlet", v(0, .375, .354), I, v(.159, .264, .068))
	g.pearl("gold", v(0, .379, .427), .047)
	g.line("gold", v(0, .096, .424), v(0, -.44, .837), .022)
	g.line("gold", v(0, -.44, .837), v(0, -.723, .915), .018)
}
func mirX(a V, s float64) V { a.X *= s; return a }
func (f *frame) room() {
	f.section = "Chamber"
	f.put("curtain", "wall", v(0, 4, -10), I, v(42, 28, 1))
	for _, s := range signs {
		f.put("cube", "night", v(s*10.9, 3, -9.45), I, v(8, 24, .7))
		f.put("cube", "steel", v(s*6.88, 3, -9.09), I, v(.036, 22, .035))
		f.put("cube", "slate", v(s*6.42, 3, -9.48), I, v(.025, 22, .025))
	}
	f.section = "Table"
	f.put("cube", "wood", v(0, -.22, -.15), I, v(17, .44, 6))
	f.put("cube", "gold", v(0, -.165, 2.856), I, v(16.99, .026, .018))
	for _, s := range signs {
		f.put("cube", "night", v(s*6.06, -3.25, 1.5), I, v(.72, 6, .76))
	}
	f.bar("reed", "gold", v(-1.83, .0001, 1.73), v(-.91, .0001, 1.42), .008, .008)
	f.bar("reed", "gold", v(-1.66, .0001, 1.57), v(-1.36, .0001, 1.68), .009, .009)
}
func (f *frame) actor(head V, orient Q, blink float64) {
	f.section = "Arlecchino"
	g := group{f, head, orient}
	f.put("coat", "cloth", v(0, 0, -4.13), I, u(1))
	f.bar("sleeve", "skin", v(0, 2.76, -4.1), head.Add(v(0, -.56, -.08)), .544, .49)
	for _, s := range signs {
		f.bar("cube", "lining", v(s*1.146, 2.61, -3.444), v(s*.054, .852, -3.202), .29, .075)
		f.bar("reed", "gold", v(s*1.08, 2.61, -3.388), v(s*.035, .935, -3.13), .021, .021)
	}
	for j := range 4 {
		f.bead("gold", v(0, .48+.359*float64(j), -3.1), .078, .078, .048)
	}
	f.put("disc", "rouge", v(0, 3.132, -4.078), I, v(.637, .488, .636))
	for j := range 28 {
		theta := 2 * pi * float64(j) / 28
		if f.lod == 2 && j%2 != 0 {
			continue
		}
		a := v(.52*sin(theta), 3.25, -4.08+.52*cos(theta))
		b := v(1.24*sin(theta), 2.825-.19*cos(theta), -4.08+1.23*cos(theta))
		f.bar("digit", "white", a, b, .194+.064*float64(f.lod), .18+.039*float64(f.lod))
	}
	f.put("bill", "scarlet", v(0, 2.421, -2.919), I, v(.278, .455, .12))
	f.bead("gold", v(0, 2.41, -2.797), .098, .098, .055)
	f.section = "Portrait"
	g.part("faceform", "face", O, I, u(1))
	if f.lod < 2 {
		g.part("nose", "skin", O, I, u(1))
	}
	g.part("mane", "ink", O, I, u(1))
	for _, s := range signs {
		g.part("round", "skin", v(.962*s, -.188, -.013), rz(-7*s), v(.197, .322, .194))
		g.part("round", "mouth", v(1.027*s, -.18, .142), rz(-8*s), v(.079, .171, .055))
		g.part("round", "ink", v(.913*s, .33, .175), rz(-8*s), v(.165, .539, .27))
		if blink > .025 {
			g.part("round", "skin", v(s*.419, 0, .765), ry(s*24), v(.305, .154*blink, .044))
			g.part("round", "ink", v(s*.419, -.047*blink, .806), ry(s*24), v(.251, .019, .016))
		}
	}
	g.pearl("gold", v(1.024, -.44, .138), .083)
	g.part("bill", "gold", v(1.03, -.692, .137), I, v(.089, .206, .094))
	for j := range 5 {
		if f.lod == 2 && j > 0 {
			break
		}
		a := float64(j)
		g.part("round", "ink", v(-.201-.088*a, 1.12-.069*a, .46+.05*a), rz(21+3*a), v(.897-.088*a, .298, .482-.023*a))
	}
	g.part("round", "ink", v(.719, .887, .465), rz(-39), v(.494, .25, .365))
	if f.lod < 2 {
		g.part("round", "ink", v(-.69, .674, .71), rz(-21), v(.219, .356, .174))
	}
}

// Articulated palms and jointed fingers; e is the direction across the knuckles.
func (f *frame) hand(wrist, tip, e V, side, curl, spread float64, mat string) {
	d := tip.Sub(wrist).Unit()
	e = e.Sub(d.Mul(d.Dot(e))).Unit()
	if length(e) < .7 {
		e = d.Cross(Z).Unit()
	}
	n := e.Cross(d).Mul(side).Unit()
	end := wrist.Add(d.Mul(.673))
	f.bar("palm", mat, wrist, end, .384, .31)
	for i := range 4 {
		l := []float64{.58, .677, .614, .487}[i]
		h := float64(i) - 1.5
		b := end.Add(e.Mul(h * .158)).Sub(d.Mul(.091 + .038*abs(h)))
		k := b.Add(d.Mul(.55 * l)).Add(e.Mul(h * .12 * spread)).Add(n.Mul(curl * .07))
		p := k.Add(d.Mul(.46 * l * cos(curl*1.29))).Add(n.Mul(.46 * l * sin(curl*1.29))).Add(e.Mul(h * .08 * spread))
		if f.lod == 2 {
			f.bar("digit", mat, b, p, .104, .104)
			continue
		}
		f.bar("digit", mat, b.Lerp(k, -.11), k, .087, .092)
		f.bar("digit", mat, k.Lerp(b, .104), p, .082, .082)
	}
	b := wrist.Add(d.Mul(.21)).Sub(e.Mul(.18))
	k := b.Add(d.Mul(.18)).Sub(e.Mul(.234)).Add(n.Mul(.115))
	p := k.Add(d.Mul(.305)).Add(n.Mul(.126)).Sub(e.Mul(.056))
	f.bar("digit", mat, b, k, .132, .142)
	f.bar("digit", mat, k, p, .111, .115)
}
func (f *frame) arm(side float64, w V) {
	f.section = "Sleeves"
	shoulder := v(1.69*side, 2.392, -4.088)
	elbow := shoulder.Lerp(w, .494).Add(v(1.18*side, -1.41, -.171))
	elbow.Y = max(.33, elbow.Y)
	f.put("round", "cloth", shoulder, I, v(.611, .613, .618))
	f.bar("sleeve", "cloth", shoulder, elbow, .628, .62)
	f.put("round", "cloth", elbow, I, u(.431))
	f.bar("sleeve", "cloth", elbow, elbow.Lerp(w, .81), .497, .506)
	f.bar("sleeve", "rouge", elbow.Lerp(w, .726), elbow.Lerp(w, 1.04), .394, .391)
	f.bar("reed", "gold", elbow.Lerp(w, .856), elbow.Lerp(w, .917), .407, .407)
}
func (f *frame) glove(side float64, w, tip, e V, curl, spread float64) {
	f.section = "POV"
	a := w.Add(v(side*.791, -1.49, 2.4))
	a = w.Add(v(side*.847, .18, 2.63)).Lerp(a, ease(w.Y, .42, 2.23))
	f.bar("sleeve", "night", w.Lerp(a, .17), a, .448, .458)
	f.bar("reed", "white", w.Lerp(a, -.043), w.Lerp(a, .218), .318, .318)
	f.bar("reed", "gold", w.Lerp(a, .084), w.Lerp(a, .128), .333, .333)
	f.hand(w, tip, e, -side, curl, spread, "white")
}
func (f *frame) play(t float64) {
	f.room()
	// The performer locks mid-gesture. The lens is fixed once the mask closes.
	lift := ease(t, 1.392, 2.958)
	set := ease(t, 2.4, 3.14)
	grab := ease(t, .39, 1.32)
	free := ease(t, 3.105, 3.894)
	bow := key(t, 0, -1, .89, 14, 1.46, 20, 2.637, -3, 3.112, 0)
	head := v(-.043*sin(lift*pi), 5.07-.289*sin(pi*grab)-.093*sin(pi*lift), -4.023+.206*grab*(1-lift))
	f.actor(head, rx(bow), key(t, 0, 0, .389, 0, .474, 1, .581, 0, 1.98, 0, 2.047, 1, 2.158, 0))
	gap := ease(t, 5.76, 6.497)
	flip := ease(t, 6.44, 7.53)
	wear := ease(t, 7.42, 8.236)
	reach := ease(t, 4.42, 5.705)
	lensZ := 6.97 - .927*lift - 2.713*reach + 2.577*ease(t, 5.802, 7.407)
	cam := v(-.19*(1-lift)+.108*sin(reach*pi), 4.94-.41*grab+.265*lift-.29*reach+.25*flip, lensZ)
	tilt := key(t, 0, 8.5, .98, 32.4, 1.48, 31, 2.685, 8.46, 4.236, 5.97, 5.67, 1.23, 6.54, 6.56, 7.44, 9.56, 8.14, 10.76)
	lens := key(t, 0, 39.8, 1.378, 37, 2.55, 43.8, 4.39, 38.1, 5.57, 38.25, 6.915, 43, 7.84, 46.4)
	if t < 8.26 {
		f.opts.Exposure *= 1 - .994*ease(t, 7.988, 8.241)
	}
	f.camera(cam, rx(-tilt).Mul(rz(-1.89*sin(reach*pi)+1.9*sin(flip*pi))), lens)
	mask := v(0, .426, -.576).Lerp(v(0, 5.07, -1.894), lift).Sub(Z.Mul(1.127 * set))
	mask.Z += .544 * sin(lift*pi)
	angle := -90 * (1 - ease(t, 1.54, 2.685))
	pitch := rx(angle)
	for _, s := range signs {
		base := v(2.421*s, .355, -2.429)
		w := base.Lerp(mask.Add(v(1.785*s, .077, -.636)), grab)
		w.Y = max(.39, w.Y)
		d := v(-.28*s, -.027, 1).Lerp(v(-.656*s, .042, .765), grab)
		e := v(s, 0, 0).Lerp(v(0, -1, 0), ease(t, 1.347, 2.453))
		if s < 0 {
			w = w.Lerp(v(-2.392, 3.272, -2.45), free)
			w.X -= .516 * sin(free*pi)
			d = d.Lerp(v(.207, 1, .307), free)
			e = e.Lerp(v(-1, .321, 0), free)
		} else {
			w = w.Lerp(v(2.345, .411, -2.107), free)
			w.X += .627 * sin(free*pi)
			d = d.Lerp(v(-.376, -.031, 1), free)
			e = e.Lerp(v(1, 0, 0), free)
		}
		f.arm(s, w)
		f.hand(w, w.Add(d), e, s, .41+.39*grab-.609*free, .15+.76*free, "scarlet")
	}
	if t > 8.26 {
		return
	}
	mask = mask.Lerp(v(-.128, 3.576, .13), gap).Lerp(v(-.082, 4.088, 2.726), flip)
	mask = mask.Lerp(cam.Add(v(0, 0, -.021)), wear)
	pitch = ry(180 * flip).Mul(rx(angle + 9*sin(gap*pi) + 10.93*flip)).Mul(rz(-7 * sin(flip*pi)))
	f.mask(mask, pitch)
	for _, s := range signs {
		side := reach
		if s < 0 {
			side = ease(t, 4.729, 5.757)
		}
		resting := v(3.299*s, .373, 2.09)
		waiting := v(3.8*s, .354, 3.77)
		w := resting.Lerp(waiting, ease(t, 1, 2.62))
		z := v(-s*.266, -.041, -1)
		target := mask.Add(v(s*1.777, -.152, .663+.255*ease(flip, .22, .85)))
		if s > 0 {
			target = target.Lerp(mask.Add(v(.65, 1.256, .617)), ease(t, 6.05, 6.47)*(1-ease(t, 7.34, 7.746)))
		} else {
			target = target.Add(v(-.532, -.863, 0).Mul(sin(pi * flip)))
		}
		w = w.Lerp(target, side)
		w.Y += .27 * sin(side*pi)
		d := z.Lerp(mask.Add(v(1.003*s, -.025, -.154+.482*ease(flip, .22, .85))).Sub(target).Unit(), side)
		top := ease(t, 6.05, 6.47) * (1 - ease(t, 7.34, 7.746))
		if s > 0 {
			d = d.Lerp(v(-.853, -.579, -.61), top)
		}
		across := v(s, 0, 0).Lerp(v(0, -1, 0), side)
		if s > 0 {
			across = across.Lerp(v(.46, -.837, 0), top)
		}
		f.glove(s, w, w.Add(d), across, .166+.49*side, .238+.453*sin(pi*side))
	}
}
