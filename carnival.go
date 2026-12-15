package main

import (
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
func (f *frame) fish(t float64) {
	if t < .55 || t > 4.682 {
		return
	}
	f.section = "Sovereign"
	x := key(t, .55, -12.3, 2.072, -2.962, 2.55, -3.125, 3.44, -2.756, 4.682, 13.5)
	q := rz(6*sin(5*t) + 23*sin(pi*ease(t, 3.61, 4.411))).Mul(ry(-13 + 8*cos(7*t)))
	g := group{f, v(x, .393*sin(5*t)-.338, 1.547), q}
	tail := v(-1.548, 0, .297*sin(8*t))
	for _, s := range signs {
		g.part("round", "flame", tail.Add(v(-.375, s*.454, 0)), rz(s*32+9*sin(8*t)), v(.337, .957, .185))
		g.part("round", "gold", v(-.55, .143*s, -.29), rz(s*29), v(.66, 1.282, .16))
	}
	g.part("round", "flame", O, I, v(1.789, 1.189, .899))
	g.part("round", "gold", v(.146, -.278, .039), I, v(1.568, .924, .924))
	g.part("round", "flame", v(-.239, .156, .12), I, v(1.528, .976, .888))
	for j := range 3 {
		g.part("round", "pink", v(-.834+.312*float64(j), .173, .893), rz(16), v(.086, .517, .092))
	}
	g.part("round", "blue", v(-.551, -.285, 1.023), rz(-7+29*sin(9*t)), v(.688, .273, .145))
	g.disc("eye", v(.84, .266, .885), .541, .56)
	g.disc("deep", v(1.014, .262, .95), .273, .311)
	g.disc("eye", v(1.049, .354, 1.021), .081, .081)
	g.disc("pink", v(.78, -.313, .898), .19, .097)
	for _, s := range signs {
		g.part("round", "pink", v(1.685, -.097+s*(.124+.077*sin(12*t)), .094), rz(15*s), v(.266, .134, .184))
	}
	g.crown(v(.086, 1.13, 0), 1.025, 9*sin(7*t))
}
func (f *frame) bubbles(t float64) {
	f.section = "Bubbles"
	for j := range 4 {
		dt := t - (1.941 + .263*float64(j))
		if dt <= 0 || dt > 2.23 {
			continue
		}
		c := v(-1.294+dt*(1.377+.533*float64(j)), .121+dt*dt*2.31, .66)
		radius := .064 + .21*math.Sqrt(dt) + .064*float64(j)
		if j == 3 {
			c = v(-1.269, .031, .632).Lerp(v(0, 0, 0), ease(dt, 0, 1.048))
			radius = (.089 + 1.48*ease(dt, 0, 1.051)) * (1 - ease(dt, 1.018, 1.31))
		}
		if radius < .02 {
			continue
		}
		g := group{f, c, I}
		g.part("halo", "blue", O, rx(90), v(radius, 1.5, radius))
		g.part("halo", "jade", v(.027, .027, .009), rx(90), v(radius, 1, radius))
		g.star("blue", v(-.608, .702, .088).Mul(radius), 16, .217*radius)
	}
}

// The iris closes once, then becomes the O in the final word.
func (f *frame) flower(t float64) {
	if t < 3.708 {
		return
	}
	f.section = "Daydream"
	end := ease(t, 5.5, 6.543)
	h := group{f, v(0, 0, 0).Lerp(v(3.525, 0, .199), end), I}
	b := ease(t, 3.708, 4.121)
	if b <= .004 {
		return
	}
	open := 1 - .96*key(t, 4.262, 0, 4.418, 1, 4.543, 0, 7.391, 0, 7.532, 1, 7.702, 0)
	bloom := ease(t, 3.851, 4.547)
	for j := range 18 {
		phase := float64(j)*20 + 53*t + 123*end
		radial := tr(rz(phase), Y)
		size := bloom * (1 - ease(t, 5.358, 6.254))
		if size < .004 {
			continue
		}
		point := radial.Mul(1.551 + 1.088*bloom + 7.831*end + .164*sin(6*t+float64(j))).Add(v(0, 0, -.494-.114*float64(j%2)))
		h.part("round", []string{"pink", "flame", "gold"}[j%3], point, rz(phase), v(.547, 1.515, .29).Mul(size))
		h.star(colors[(j+1)%6], radial.Mul(4.681+end*3.05), phase+15, .242*size)
	}
	radius := b * (1.77 - .824*end)
	h.disc("deep", O, radius, radius)
	h.disc("eye", v(0, 0, .072), radius*.796, radius*.786*open)
	delta := v(.33*sin(t*7), .098*cos(t*7), .09).Mul(radius)
	if open > .065 {
		h.disc("blue", delta, radius*.493, radius*.52*open)
		h.disc("deep", delta.Add(v(0, 0, .094)), radius*.272, radius*.296*open)
		h.disc("eye", delta.Add(v(-.124*radius, .127*radius, .153)), radius*.104, .104*radius*open)
	}
	for j := -2; j <= 2; j++ {
		a := float64(j) * 24
		d := tr(rz(a), Y)
		h.line("deep", d.Mul(radius*.93), d.Mul(radius*(1.252+.074*cos(t*8))), .046*radius)
	}
}
func (f *frame) title(t float64) {
	f.section = "Elation"
	paths := [][][4]float64{
		{{-.55, -.815, -.55, .815}, {-.55, .815, .57, .815}, {-.55, 0, .389, 0}, {-.55, -.815, .57, -.815}},
		{{-.55, -.815, -.55, .815}, {-.55, -.815, .48, -.815}},
		{{-.68, -.815, 0, .815}, {0, .815, .68, -.815}, {-.442, -.27, .442, -.27}},
		{{-.655, .815, .655, .815}, {0, .815, 0, -.815}},
		{{0, -.815, 0, .815}}, nil,
		{{-.58, -.815, -.58, .815}, {-.58, .815, .58, -.815}, {.58, -.815, .58, .815}}}
	for i, strokes := range paths {
		if i == 5 {
			continue
		}
		dt := t - 5.624 - .102*float64(i)
		if dt <= 0 {
			continue
		}
		k := key(dt, 0, .01, .392, 1.092, .582, 1)
		h := group{f, v([]float64{-5.393, -3.61, -1.579, .188, 1.718, 3.525, 5.624}[i], (1-ease(dt, 0, .417))*(-5.803)+.097*sin(dt*9)*math.Exp(-dt*1.581), .199), rz(18 * (1 - k))}
		for _, p := range strokes {
			a := h.at(v(p[0]*k, p[1]*k, 0))
			b := h.at(v(p[2]*k, p[3]*k, 0))
			f.bar("cube", "deep", a, b, .345*k, .318*k)
			f.put("cube", "deep", a, I, u(.343*k))
			f.put("cube", "deep", b, I, u(.343*k))
		}
	}
	if t > 6.408 {
		p := key(t, 6.408, 5.841, 7.03, 1.038, 7.222, 1.311, 7.401, 1.078)
		h := group{f, v(-1.583, p, .253), I}
		h.crown(O, 1.068, -12+366*(1-ease(t, 6.408, 7.03)))
	}
}
func (f *frame) finale(t float64) {
	f.camera(v(0, 0, 12), I, 43)
	f.opts.Exposure = 6
	f.opts.Bloom = -1
	f.opts.DisableShadows = true
	f.light("milk", u(1))
	for _, name := range []string{"deep", "gold", "eye", "flame", "pink", "jade", "violet", "blue"} {
		c := f.scene.Materials[f.sw[name]].BaseColor
		f.light(name, c.Mul(.149))
	}
	f.light("eye", u(1))
	f.section = "White"
	f.put("cube", "milk", v(0, 0, -9), I, v(64, 45, .1))
	if t < 0 {
		return
	}
	f.burst(v(-2.746, 1.25, 0), t-.357, 3.863, 2, true)
	f.burst(v(3.443, .739, -.684), t-.597, 4.116, 0, true)
	f.burst(v(.431, -1.41, -.893), t-.98, 3.015, 3, true)
	f.burst(v(5.507, 1.785, -1.677), t-2.735, 2.417, 4, true)
	f.burst(v(-5.334, -1.515, -.867), t-3.619, 2.05, 1, false)
	f.burst(v(5.267, 2.417, -1.414), t-4.684, 1.934, 3, false)
	f.fish(t)
	f.bubbles(t)
	f.flower(t)
	f.title(t)
}
