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
	g.line("gold", v(0, .452, .249), crest, .038)
	g.pearl("gold", crest, .13)
	g.part("bill", "gold", v(0, .708, .24), I, v(.097, .268, .082))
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

// Lift the prop and both contact frames as a single assembly.
type carrier struct {
	p V
	q Q
}

func (c carrier) grip(s float64, actor, back bool) grasp {
	if back {
		return rim(s, false, true).world(c.p, c.q.Mul(ry(-180)))
	}
	return rim(s, actor, false).world(c.p, c.q)
}
func (c carrier) knob() V { return c.p.Add(tr(c.q, crest)) }
func (f *frame) arm(side float64, shoulder V, h grasp, arc float64) {
	f.section = "Sleeves"
	delta := h.w.Sub(shoulder)
	// Swing the elbow along the outside of the chest, leaving room for the table.
	pole := v(side*(.85+.26*arc), -1.49, -.69)
	out := pole.Sub(delta.Unit().Mul(pole.Dot(delta.Unit()))).Unit()
	elbow := shoulder.Lerp(h.w, .514).Add(out.Mul(1.29 + .36*arc))
	elbow.Y = .47 + .5*(elbow.Y-.47+length(v(elbow.Y-.47, .12, 0)))
	f.put("round", "cloth", shoulder, I, v(.61, .594, .61))
	f.bar("sleeve", "cloth", shoulder, elbow, .575, .572)
	f.put("round", "cloth", elbow, I, u(.401))
	f.bar("sleeve", "cloth", elbow, elbow.Lerp(h.w, .823), .459, .476)
	f.bar("sleeve", "rouge", elbow.Lerp(h.w, .751), elbow.Lerp(h.w, 1.015), .336, .34)
	f.bar("reed", "gold", elbow.Lerp(h.w, .869), elbow.Lerp(h.w, .907), .353, .353)
	f.put("bead", "scarlet", h.w, I, v(.244, .226, .241))
	f.wearGlove(h, side, true)
}
func (f *frame) forearm(s float64, h grasp, reach float64) {
	f.section = "POV"
	w := h.w
	a := w.Add(v(s*(.439+.825*reach), .073-1.91*ease(w.Y, .37, 3.34), 2.843))
	f.bar("sleeve", "night", w.Lerp(a, .14), a, .405, .406)
	f.bar("sleeve", "white", w.Lerp(a, -.029), w.Lerp(a, .222), .27, .273)
	f.bar("reed", "gold", w.Lerp(a, .105), w.Lerp(a, .131), .283, .283)
	f.put("bead", "white", w, I, v(.225, .202, .225))
	f.wearGlove(h, s, false)
}
func rest(side float64, actor bool) grasp {
	if actor {
		return grasp{v(2.458*side, .355, -2.612), ry(69 * side).Mul(rx(-87)), relaxed(true, .238, .41)}
	}
	return grasp{v(3.021*side, .302, 2.246), ry(-66 * side).Mul(rx(-89)), relaxed(false, .181, .37)}
}
func (f *frame) play(t float64) {
	f.room()
	// Carriage, head and gesture share one clock. Stop it in the upswing.
	const stop = 4.805
	a := min(stop, t)
	bend := ease(a, .489, 1.966) - ease(a, 2.203, 3.891)
	breath := .041 * sin(3.62*a)
	tilt := key(a, 0, -1, .477, -3.1, 1.799, 12, 2.292, 12.5, 3.272, -3.2, 3.855, 0, 4.331, -1.87, 5.125, 2.78)
	base := v(0, 0, -4.13)
	lean := rx(7.52*bend + .51*sin(3.64*a)).Mul(rz(-1.46*sin(3.11*a) + .43))
	shift := v(.063*sin(2.341*a), breath-.154*bend, 0)
	body := func(q V) V { return base.Add(shift).Add(tr(lean, q.Sub(base))) }
	head := body(v(.027*sin(a*3.716), 5.073-.106*bend, -4.023))
	nod := lean.Mul(rx(tilt)).Mul(ry(3.5 * cos(a*2.824))).Mul(rz(2.14 * sin(a*2.21)))
	start := len(f.scene.Nodes)
	f.actor(head, nod, key(a, 0, 0, .515, 0, .599, 1, .723, 0, 2.091, 0, 2.174, 1, 2.283, 0))
	for j := start; j < len(f.scene.Nodes); j++ {
		n := &f.scene.Nodes[j]
		if n.Name[:8] == "Portrait" {
			break
		}
		n.Local.Translation = body(n.Local.Translation)
		n.Local.Rotation = lean.Mul(n.Local.Rotation)
	}
	lift := ease(a, 2.089, 3.918)
	spin := ease(a, 2.274, 3.516)
	seat := head.Add(tr(nod, v(0, .009, 1.017)))
	prop := carrier{v(0, .422, -.58).Lerp(seat, lift), rx(-90*(1-spin)).Mul(rz(-6*sin(spin*pi))).Slerp(nod, ease(a, 3.341, 3.91))}
	prop.p = prop.p.Add(v(-.159*sin(2*pi*lift), .211*sin(lift*pi), 1.478*sin(lift*pi)))
	for _, s := range signs {
		lag := .06 * (s + 1)
		take := ease(a, .784+lag, 1.878+lag)
		recoil := ease(a, .484, .84+lag) - ease(a, .86+lag, 1.19+lag)
		initial := rest(s, true).move(v(.068*s, .075, -.113).Mul(recoil))
		hand := initial.mix(prop.grip(s, true, false), take)
		hand = hand.move(v(.147*s, .423, .104).Mul(sin(pi * take)))
		release := ease(a, 4.001+lag, 5.002+lag)
		if s < 0 {
			dest := grasp{v(-2.497, 3.437, -2.501), ry(193).Mul(rz(78)), tableau()}
			hand = hand.mix(dest, release).move(v(-.35, .032, .493).Mul(sin(release * pi)))
		} else {
			down := ease(a, 4.033, 5.022)
			hand = hand.mix(rest(s, true).move(v(.13, .09, .5)), down).move(v(.561, .14, .614).Mul(sin(pi * down)))
		}
		shoulder := body(v(1.665*s, 2.411, -4.09)).Add(v(.051*s, .152, .289).Mul(take * (1 - release)))
		f.arm(s, shoulder, hand, sin(pi*lift)+.341*sin(take*pi))
	}
	reach := ease(t, 5.626, 7.157)
	pull := ease(t, 7.361, 8.342)
	turn := ease(t, 8.366, 9.507)
	wear := ease(t, 9.669, 10.774)
	// Keep the lens continuous. Only the final contact with the mask blacks it out.
	cam := v(-.158+.154*ease(t, .34, 3.288)+.092*sin(reach*pi), 4.871-.391*bend-.225*reach+.221*pull,
		6.919-.842*lift-2.169*reach+2.205*ease(t, 7.353, 9.589))
	pitch := key(t, 0, 8.09, .351, 7.882, 1.642, 32.5, 2.239, 32.3, 3.591, 8.386, 4.988, 6.421, 5.54, 6.448, 7.191, 2.374, 8.534, 7.714, 9.417, 8.961, 10.754, 10.73)
	lens := key(t, 0, 39.86, 1.747, 38.212, 3.338, 43.91, 5.32, 38.983, 7.4, 38.665, 9.63, 46.39)
	if t < 10.8 {
		f.opts.Exposure *= 1 - .999*ease(t, 10.464, 10.767)
	}
	f.camera(cam, rx(-pitch).Mul(rz(-.644*sin(reach*pi)+.934*sin(turn*pi))), lens)
	if t >= 10.8 {
		return
	}
	// Clear the nose before lowering. Pinch the ornament, turn about it, and
	// let go only when the left hand has caught the reverse-side rim.
	prop.p = prop.p.Add(v(-.186*pull, -1.078*ease(t, 7.599, 8.342), 3.076*pull))
	prop.q = prop.q.Slerp(rz(-4.8), pull)
	pivot := prop.knob()
	if t >= 8.366 {
		pivot = pivot.Add(v(.217*turn+.131*sin(pi*turn), .163*turn+.241*sin(pi*turn), 2.224*turn))
		prop.q = rz(-4.8 + 4.8*turn - 6.1*sin(turn*pi)).Mul(ry(180 * turn)).Mul(rx(9.97 * turn))
		prop.p = pivot.Sub(tr(prop.q, crest))
	}
	prop.p = prop.p.Lerp(cam.Add(v(0, .012, -.075)), wear).Add(v(-.107, .093, 0).Mul(sin(pi * wear)))
	f.mask(prop.p, prop.q)
	for _, s := range signs {
		h := rest(s, false)
		anticipation := ease(t, 5.446, 5.926) - ease(t, 5.927, 6.266)
		h = h.move(v(.036*s, .039, -.151).Mul(anticipation))
		progress := ease(t, 5.753+.092*(1-s), 6.987+.121*(1-s))
		// Hold the near edge until the crest is secure. The old contact is
		// expressed in world space during the release, never on the far side.
		front := prop
		if t > 8.366 {
			front = carrier{seat.Add(v(-.186, -1.078, 3.076)), rz(-4.8)}
		}
		h = h.mix(front.grip(s, false, false), progress).move(v(.259*s, .378, .218).Mul(sin(progress * pi)))
		back := prop.grip(s, false, true)
		if s > 0 {
			up := ease(t, 7.662, 8.274)
			h = h.mix(swivel(prop.knob()), up).move(v(.215, .376, .42).Mul(sin(up * pi)))
			down := ease(t, 9.58, 10.078)
			h = h.mix(back, down).move(v(.24, .153, .425).Mul(sin(pi * down)))
		} else {
			open := ease(t, 8.266, 8.865)
			free := grasp{v(-2.273, 3.134, 1.958), ry(26).Mul(rz(28)), relaxed(false, .474, .574)}
			h = h.mix(free, open).move(v(-.218, -.044, .244).Mul(sin(pi * open)))
			catch := ease(t, 8.988, 9.558)
			h = h.mix(back, catch).move(v(-.266, .12, .277).Mul(sin(pi * catch)))
		}
		f.forearm(s, h, progress)
	}
}
