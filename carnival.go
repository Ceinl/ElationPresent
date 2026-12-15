package main

import (
	bp "github.com/Ceinl/elation/assetblueprint"
	"math"
)

// A white cyclorama and kinetic cut-paper shapes. All marks are real meshes.
var colors = []string{"flame", "pink", "blue", "jade", "gold", "violet"}

func (g group) disc(m string, p V, x, y float64) { g.part("disc", m, p, rx(90), v(x, .035, y)) }
func (g group) star(m string, p V, angle, s float64) {
	for j := 0; j < 2; j++ {
		g.part("bill", m, p, rz(angle+90*float64(j)), v(s*.229, s, s*.194))
	}
}
func (f *frame) burst(center V, t, size float64, seed int, trail bool) {
	if t < -.37 || t > 1.497 {
		return
	}
	f.section = "Sparks"
	g := group{f, center, I}
	if t < 0 {
		if !trail {
			return
		}
		p := v(-.31*sin(t*8), t*18, 0)
		g.line(colors[seed%6], p, p.Add(v(.056, -1.084, 0)), .05)
		g.star("gold", p, 45, .285)
		return
	}
	s := size * (1 - math.Exp(-3.25*t))
	for j := range 40 {
		h := random(j*23 + seed*17)
		a := 2 * pi * (float64(j) + .4*random(j+seed)) / 40
		radius := s * (.46 + .65*h)
		point := v(sin(a), cos(a), .21*sin(a*3)).Mul(radius).Add(v(.235*t, -t*t*(.64+1.84*(1-h)), 0))
		q := point.Mul(max(.1, 1-.67*math.Exp(-1.37*t)))
		color := colors[(seed+int(h*3))%6]
		fade := 1 - ease(t, .359+.181*h, .814+.647*h)
		if fade < .01 {
			continue
		}
		g.line(color, point, q, .061*fade)
		if j%4 == 0 {
			g.star(color, point, 120*t, .222*fade)
		} else {
			g.pearl(color, point, .073*fade)
		}
		if j%3 == 1 {
			g.pearl(color, q.Sub(point.Mul(.093)), .047*fade)
		}
	}
}
func (g group) crown(p V, size, turn float64) {
	h := group{g.frame, g.at(p), g.q.Mul(rz(turn))}
	h.part("cube", "gold", O, I, v(size, .22*size, size*.45))
	for i := -1; i <= 1; i++ {
		x := float64(i)
		p := v(x*.43, .67-abs(x)*.12, 0).Mul(size)
		h.part("bill", "gold", v(x*.331, .249, 0).Mul(size), rz(-x*16), v(.222, .437, .175).Mul(size))
		h.pearl("flame", p, .107*size)
	}
	h.pearl("blue", v(0, .07, .24).Mul(size), .113*size)
}

// Every colored panel is made from two opposed triangular prisms. The same
// solids that form the sides of the closed toy fly off when the key unwinds.
func (f *frame) paperKit() {
	panel := G{Vertices: []V{v(-.5, -.5, -.5), v(.5, -.5, -.5), v(-.5, .5, -.5), v(-.5, -.5, .5), v(.5, -.5, .5), v(-.5, .5, .5)}, Faces: []F{{0, 2, 1}, {3, 4, 5}}}
	for j := range 3 {
		k := (j + 1) % 3
		quad(&panel, j, k, k+3, j+3)
	}
	src := bp.New("Carnival paper", 16, bp.Material{Name: "Paper", Color: "#ffffff"})
	src.Add("fold", shape(panel, 18), "Paper", O)
	build, e := src.Build(bp.Options{})
	ok(e)
	local := *f.library
	local.Meshes = append(local.Meshes[:len(local.Meshes):len(local.Meshes)], build.Scene.Meshes[0])
	f.library = &local
	f.catalog["fold"] = len(local.Meshes) - 1
}
func (g group) sub(p V, q Q) group { return group{g.frame, g.at(p), g.q.Mul(q)} }
func (g group) ball(m string, p V, x, y float64, angle float64) {
	g.part("round", m, p, rz(angle), v(x, y, .158*min(x, y)))
}
func (g group) rod(m string, p, q V, r float64) {
	g.line(m, p, q, r)
	g.pearl(m, p, r)
	g.pearl(m, q, r)
}
func (g group) arc(m string, p, q, r V, d float64) {
	a := p
	for i := 1; i <= 8; i++ {
		k := float64(i) / 8
		b := p.Lerp(q, k).Lerp(q.Lerp(r, k), k)
		g.rod(m, a, b, d)
		a = b
	}
}
func (g group) ring(m string, p V, r float64) {
	for j := range 20 {
		t := float64(j) * pi / 10
		b := t + pi/10
		g.rod(m, p.Add(v(r*sin(t), r*cos(t), 0)), p.Add(v(r*sin(b), r*cos(b), 0)), r*.151)
	}
}
func (g group) shatter(index int, t float64) group {
	if t <= 0 {
		return g
	}
	r := random(index + 237)
	force := v((random(index+133)-.5)*28, 5+14*r, random(index+45)*9-3)
	return group{g.frame, g.p.Add(force.Mul(t)).Add(v(0, -16*t*t, 0)), g.q.Mul(rx((r - .51) * 931 * t)).Mul(rz((random(index+9) - .5) * 750 * t))}
}
func (f *frame) jack(t float64) {
	if t > 6.38 {
		return
	}
	f.section = "Winding"
	fall := key(t, 0, 9.7, .65, -1.632, .896, -.973, 1.169, -1.632, 1.33, -1.496, 1.52, -1.632)
	wind := ease(t, 1.266, 2.778)
	jump := key(t, 2.736, 0, 3.212, 1.004, 3.57, .86, 3.841, .95, 4.107, .85, 4.582, 0)
	hit := t - 4.69
	turn := 9*(1-ease(t, .45, 1.4)) + 3*sin(17*t)*sin(wind*pi) + 1.92*sin(t*41)*ease(t, 4.339, 4.703)
	g := group{f, v(-.465+.465*ease(t, 4.33, 4.68), fall+.065*abs(turn)/3, -.77), rz(turn).Mul(rx(10)).Mul(ry(-17))}
	s := 1 - ease(hit, .355, .935)
	if s > .002 {
		f.put("round", "slate", v(-.406, -3.42, -.752), I, v(2.916, .216, .17).Mul(s))
	}
	for j := range 4 {
		p := g.sub(O, ry(float64(j)*90)).sub(Z.Mul(1.544), I)
		for col := range 4 {
			for row := range 4 {
				center := v((float64(col)-1.5)*.77, (float64(row)-1.5)*.77, 0)
				for b := range 2 {
					index := j*32 + col*8 + row*2 + b
					color := []string{"blue", "deep", "blue", "violet"}[(col+row+b)%4]
					if row == 0 || row == 3 {
						color = []string{"pink", "flame", "gold", "eye"}[(b+col+row)%4]
					}
					a := p.sub(center, rz(float64(b)*180)).shatter(index, hit)
					a.part("fold", color, O, I, v(.772, .772, .067))
				}
			}
		}
		edge := p.sub(v(-1.502, 0, .038), I).shatter(155+j, hit)
		edge.part("cube", "gold", O, I, v(.091, 3.112, .123))
		for k := range 4 {
			edge.pearl("deep", v(0, (float64(k)-1.5)*.831, .084), .05)
		}
		for _, y := range signs {
			p.sub(v(0, y*.831, .059), I).shatter(157+int(y)*2+j, hit).part("cube", "gold", O, I, v(3.052, .093, .081))
		}
	}
	face := g.sub(v(0, 0, 1.647), I).shatter(170, hit)
	face.part("bill", "gold", O, I, v(.769, .754, .089))
	face.part("bill", "flame", v(0, 0, .09), I, v(.582, .582, .071))
	face.star("eye", v(0, 0, .178), 0, .356)
	for _, a := range signs {
		g.sub(v(a*1.09, 0, 1.62), I).shatter(181+int(a), hit).star("eye", O, 29, .171)
	}
	// The key loops rotate in depth. A brief recoil precedes the lid.
	keyturn := key(t, 1.185, 0, 1.892, 214, 2.047, 202, 2.68, 534, 2.82, 521, 3.59, -5)
	h := g.sub(v(1.6, -.139, .522), rx(keyturn)).shatter(169, hit)
	h.line("gold", O, v(1.554, 0, 0), .121)
	h.pearl("gold", v(.14, 0, 0), .28)
	for _, a := range signs {
		h.ring("gold", v(1.42, a*.421, 0), .454)
	}
	lid := g.sub(v(0, 1.576, -1.554), rx(-key(t, 2.69, 0, 3.006, 119, 3.297, 96, 3.616, 106, 4.431, 111))).sub(v(0, 0, 1.551), I).shatter(14, hit)
	lid.part("cube", "deep", O, I, v(3.286, .249, 3.298))
	lid.part("cube", "gold", v(0, .086, 0), I, v(3.314, .061, 3.319))
	lid.part("cube", "flame", v(0, .174, 0), I, v(3.164, .159, 3.158))
	for _, s := range signs {
		for j := -2; j <= 2; j++ {
			lid.pearl("gold", v(s*1.421, -.158, float64(j)*.647), .052)
		}
	}
	if jump < .004 {
		return
	}
	jack := g.sub(v(.13*sin(12*t), .176+jump*4.283, 0), rz(14*sin(t*8)).Mul(ry(13)))
	for j := range 36 {
		coil := func(i int) V {
			k := float64(i) / 36
			return v(.361*sin(8*pi*k), .315+k*(4.184*jump-.643), .363*cos(8*pi*k))
		}
		g.line("gold", coil(j), coil(j+1), .071)
	}
	jack.part("round", "white", v(0, -.09, 0), I, v(.89, .942, .729))
	for j := range 14 {
		a := float64(j) * pi / 7
		jack.pearl("eye", v(.792*sin(a), -.99, .576*cos(a)), .243)
	}
	for _, a := range signs {
		jack.part("round", "deep", v(.39*a, 0, .665), I, v(.207, .203, .06))
		jack.pearl("eye", v(.39*a+.052, .062, .721), .059)
		jack.arc("flame", v(0, .576, 0), v(.82*a, 1.769, 0), v(1.304*a, .819, 0), .199)
		jack.pearl("gold", v(1.304*a, .83, .04), .209)
	}
	jack.arc("pink", v(-.252, -.55, .597), v(0, -.813, .597), v(.252, -.55, .597), .042)
	f.light("milk", v(.142, .115, .077))
	f.mask(jack.at(v(0, 0, .811)), jack.q)
}

// A looping painted comet with a blinking face and the jester's bells.
func flight(t float64) V {
	if t < 5.692 {
		q := clamp((t - 4.56) / 1.132)
		return v(2.611*q*q, -1.334+4.432*sin(pi*q*.5), .151)
	}
	if t < 9.288 {
		theta := (t-5.692)/3.596*2*pi + .351
		return v(7.03*sin(theta), 3.295*cos(theta)+.834*math.Pow(math.Min(0, cos(theta)), 2), .151)
	}
	q := (t - 9.288)
	return v(2.418+11.539*q, 3.094-1.885*q+5*q*q, .151)
}
func (f *frame) comet(t float64) {
	if t < 4.615 || t > 10.65 {
		return
	}
	f.section = "Comet"
	h := flight(t)
	d := flight(t + .008).Sub(flight(t - .008))
	angle := -math.Atan2(d.X, d.Y) * 180 / pi
	size := key(t, 4.61, .161, 5.097, 1.079, 5.672, .677, 7.677, .613, 9.631, .832)
	g := group{f, h, rz(angle)}
	for j := range 24 {
		s := float64(j)
		u := t - .0121*s - .012
		if u <= 4.645 {
			continue
		}
		spot := flight(u).Sub(v(0, 0, .312))
		g.frame.beat(spot, colors[3+j%3], .083*(1-s/24))
		if j%3 == 0 {
			g.frame.beat(spot.Add(v(.217*sin(14*u), .213*cos(7*u), 0)), "pink", .062*(1-s/24))
		}
	}
	for _, s := range signs {
		g.part("round", "flame", v(s*.37, -.346, 0).Mul(size), rz(s*24), v(.192, .548, .16).Mul(size))
		g.pearl("gold", v(s*.613, -.833, 0).Mul(size), size*.104)
	}
	g.part("round", "jade", O, I, v(.424, .844, .327).Mul(size))
	g.part("bill", "flame", v(0, .577, 0).Mul(size), I, v(.439, .668, .378).Mul(size))
	g.part("disc", "gold", v(0, .42, 0).Mul(size), I, v(.436, .085, .395).Mul(size))
	g.part("round", "deep", v(0, 0, .339).Mul(size), I, v(.304, .325, .084).Mul(size))
	g.disc("eye", v(0, .003, .461).Mul(size), .234*size, .239*size)
	g.disc("deep", v(.042, .056, .526).Mul(size), .123*size, .127*size)
	g.part("bill", "gold", v(0, -1, 0).Mul(size), I, v(.234, .47+.135*sin(48*t), .19).Mul(size))
	g.part("bill", "pink", v(0, -.904, .129).Mul(size), I, v(.127, .289, .069).Mul(size))
}
func (f *frame) beat(p V, m string, size float64) { f.put("bead", m, p, I, u(size)) }
func (f *frame) finale(t float64) {
	f.camera(v(0, 0, 12), I, 43)
	f.opts.Exposure = 6
	f.opts.Bloom = -1
	f.opts.DisableShadows = true
	for _, name := range []string{"deep", "gold", "flame", "pink", "jade", "violet", "blue", "scarlet", "ink", "white", "rouge", "acid"} {
		c := f.scene.Materials[f.sw[name]].BaseColor
		f.light(name, c.Mul(.143))
	}
	f.light("eye", u(1))
	f.light("milk", u(.964))
	f.light("slate", v(.207, .219, .412))
	f.light("steel", v(.352, .424, .753))
	f.light("lining", v(.1, .03, .28))
	f.section = "White"
	f.put("cube", "eye", v(0, 0, -9), I, v(64, 45, .1))
	if t < 0 {
		return
	}
	f.paperKit()
	f.jack(t)
	f.burst(v(.297, .841, -1.128), t-4.771, 4.729, 1, false)
	f.comet(t)
	f.theatre(t)
}
