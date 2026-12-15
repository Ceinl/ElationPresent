package main

import "math"

// The Punchinello, the king, and the long-necked tenor.
func (g group) eye(p V, r, blink, look float64) {
	g.disc("deep", p, r, r)
	g.disc("eye", p.Add(Z.Mul(.046)), .85*r, .86*r*blink)
	if blink > .14 {
		c := p.Add(v(r*look, .033, .103))
		g.disc("deep", c, r*.473, r*.534*blink)
		g.disc("eye", c.Add(v(.109*r, .193*r, .06)), r*.126, .136*r*blink)
	}
}
func (g group) frill(p V, size float64) {
	for i := -5; i <= 5; i++ {
		ang := float64(i) * .267
		g.ball([]string{"white", "eye"}[(i+5)%2], p.Add(v(.895*sin(ang), -.336*cos(ang), .066).Mul(size)), .145*size, .305*size, ang*36)
	}
}
func (g group) hat(p V, k float64) {
	g.ball("ink", p, .958*k, .154*k, 0)
	g.part("cube", "ink", p.Add(v(0, .309*k, 0)), I, v(1.212*k, .66*k, .182*k))
	g.part("cube", "flame", p.Add(v(0, .189*k, .136*k)), I, v(1.219*k, .164*k, .121*k))
	g.star("gold", p.Add(v(.335*k, .234*k, .242*k)), 15, .169*k)
}
func (g group) stocking(hip, knee, toe V, size float64) {
	for i, span := range [][2]V{{hip, knee}, {knee, toe}} {
		for j := range 6 {
			c := []string{"eye", "blue"}[j%2]
			p, q := span[0], span[1]
			g.line(c, p.Lerp(q, float64(j)/6), p.Lerp(q, (float64(j)+1.093)/6), (.133-.021*float64(i))*size)
		}
	}
	g.pearl("gold", knee, .147*size)
	turn := 15. - 35*(toe.Y+2.734)
	h := g.sub(toe, rz(turn))
	h.ball("flame", v(.178, -.121, 0).Mul(size), .371*size, .158*size, 0)
	h.rod("flame", v(.337, -.157, 0).Mul(size), v(.587, .038, 0).Mul(size), .086*size)
	h.pearl("gold", v(.603, .085, .027).Mul(size), .105*size)
}
func (f *frame) fishKing(t float64) {
	f.section = "Sovereign"
	if t <= 8.495 {
		return
	}
	birth := ease(t, 8.495, 9.041)
	crownHop := sin(pi * ease(t, 9.215, 10.178))
	kick := ease(t, 11.976, 12.692) - ease(t, 12.692, 13.303)
	cancan := ease(t, 11.348, 12.2) - ease(t, 13.311, 13.552)
	step := (t - 11.388) * 9.32
	leap := sin(pi * ease(t, 13.413, 14.416))
	snap := ease(t, 14.4, 15.76)
	Opos := v(3.529, 0, .184)
	pivot := v(-.667+.399*sin(3*t)*cancan, key(t, 8.495, -3.381, 9.172, .095, 9.642, -1.667, 9.914, -1.318, 10.076, -1.663, 10.678, .307, 11.236, -.354, 11.746, .048)+.203*abs(sin(step))*cancan+.772*leap, .421)
	pivot = pivot.Lerp(Opos, snap).Add(v(-.416, 1.26, 0).Mul(sin(pi * snap)))
	intensity := birth * (1 - .985*snap)
	if intensity < .002 {
		return
	}
	g := group{f, pivot, rz(6*sin(t*6) + 11*sin(t*8)*cancan - 19*kick - 360*ease(t, 13.454, 14.391))}
	tailFlex := sin(12 * t)
	legScale := ease(t, 9.618, 10.276) * (1 - ease(t, 14.41, 14.93))
	if legScale > .003 {
		for _, side := range signs {
			h := v(.487*side, -.5, -.156)
			length := .126 + (pivot.Y+2.267)*legScale
			k := max(0., side*sin(step)) * cancan
			extra := 0.
			if side > 0 {
				extra = kick
			}
			toe := v(.569*side+.431*k, -.43-length+.915*k+.911*leap, -.073).Lerp(v(2.426, -.453, -.131), extra)
			knee := h.Lerp(toe, .51).Add(v(.17+.425*k+.46*leap, -.084-.295*extra, 0))
			g.stocking(h, knee, toe, legScale)
		}
	}
	k := intensity
	for _, s := range signs {
		g.ball("flame", v(-1.76, s*.409, -.178).Mul(k), .375*k, .872*k, s*39+11*tailFlex)
		g.ball("gold", v(-.49, s*.586, -.205).Mul(k), .583*k, .75*k, s*48)
	}
	g.ball("gold", O, 1.677*k, 1.048*k, 0)
	g.ball("flame", v(-.094, .105, .17).Mul(k), 1.537*k, .923*k, 0)
	for i := range 3 {
		g.ball("pink", v(-.93+float64(i)*.306, .145, .372).Mul(k), .083*k, .407*k, 17)
	}
	g.ball("blue", v(-.521, -.216, .47).Mul(k), .616*k, .235*k, -16+29*sin(10*t))
	for _, s := range signs {
		g.ball("pink", v(1.588, -.105+s*(.121+.078*sin(13*t)), .191).Mul(k), .23*k, .134*k, 14*s)
	}
	eyeCenter := g.at(v(.703, .167, .433).Mul(k)).Lerp(Opos, snap)
	eyeSize := .547*k + .933*snap
	h := group{f, eyeCenter, I}
	blink := 1 - .972*key(t, 9.377, 0, 9.529, 1, 9.695, 0, 11.757, 0, 11.842, 1, 11.997, 0, 16.64, 0, 16.817, 1, 16.939, 0)
	h.eye(O, eyeSize, blink, .273*cos(5*t)*(1-ease(t, 16.9, 17.448)))
	if snap > .05 {
		for j := -2; j <= 2; j++ {
			b := tr(rz(float64(j)*23), Y)
			h.line("deep", b.Mul(eyeSize*.915), b.Mul(eyeSize*(1+.283*snap)), .044*snap)
		}
	}
	throne := g.at(v(.115, 1.061+crownHop*.746+.37*leap, .32).Mul(k))
	throne = throne.Lerp(v(-1.579, 1.086, .411), snap).Add(v(0, 2.5*sin(pi*snap), 0))
	group{f, throne, I}.crown(O, 1.059*birth, -9+6*sin(t*7)*(1-snap)+360*snap)
}
func (f *frame) rabbit(t float64) {
	f.section = "Hare"
	if t < 9.268 {
		return
	}
	appear := ease(t, 9.268, 9.729)
	exit := ease(t, 14.471, 15.646)
	x := -4.248
	h := group{f, v(x, -2.466, 0), rz(6 * sin(17*t) * (1 - ease(t, 9.83, 10.279)))}
	if appear > .004 && exit < .998 {
		z := appear * (1 - exit)
		h.part("cube", "ink", v(0, 0, 0), I, v(1.884, .873, .476).Mul(z))
		h.ball("ink", v(0, .419*z, .197), 1.316*z, .19*z, 0)
		h.part("cube", "pink", v(0, .102, .248), I, v(1.896, .228, .06).Mul(z))
		h.star("gold", v(0, .145, .361), 0, .203*z)
	}
	rise := ease(t, 9.708, 10.583)
	if rise < .005 || exit > .998 {
		return
	}
	k := (1 - exit) * min(1., rise*2.1)
	hop := sin(pi * ease(t, 13.453, 14.36))
	bounce := sin(t*8.452) * ease(t, 11.303, 11.866)
	center := v(x-.213*bounce, -2.247+2.331*rise+.266*sin(14*t)*sin(pi*rise)+.177*bounce+hop, -.373)
	center = center.Add(v(-3*exit, -4*exit, 0))
	q := rz(-6 + 11*sin(6*t) + 19*hop)
	g := group{f, center, q}
	if rise > .21 {
		f.bar("sleeve", "violet", center.Add(v(0, -.299, -.852)), v(x, -2.31, -1.071), .631*k, .649*k)
	}
	for _, s := range signs {
		base := v(.339*s, .529, -.143).Mul(k)
		end := v((.706+.28*sin(6*t))*s+.3*bounce, 2.496+.25*s*bounce, -.231).Mul(k)
		half := base.Lerp(end, .55)
		offset := v(-.287*s, .03, 0).Mul(k * sin(15*t))
		g.rod("eye", base, half, .217*k)
		g.rod("eye", half, end.Add(offset), .216*k)
		g.rod("pink", base.Add(Z.Mul(.169)), half.Add(Z.Mul(.174)), .091*k)
		g.rod("pink", half.Add(Z.Mul(.174)), end.Add(offset).Add(Z.Mul(.167)), .097*k)
	}
	g.frill(v(0, -.748, -.104).Mul(k), .974*k)
	g.ball("eye", O, 1.098*k, .914*k, 0)
	for _, s := range signs {
		g.ball("ink", v(s*.421, .065, .189).Mul(k), .543*k, .283*k, s*20)
		g.part("fold", "ink", v(s*.722, .241, .191).Mul(k), rz(135*s), v(.489, .313, .028).Mul(k))
		g.disc("gold", v(s*.431, .13, .291).Mul(k), .106*k, .143*k)
		g.ball("pink", v(s*.672, -.295, .275).Mul(k), .179*k, .075*k, 11*s)
		g.ball("white", v(s*.206, -.334, .261).Mul(k), .256*k, .213*k, 0)
		g.part("cube", "eye", v(s*.081, -.584, .227).Mul(k), I, v(.141, .23, .081).Mul(k))
		if rise > .59 {
			paw := v(x+s*.686, -1.936+.332*hop, .312)
			f.put("round", "eye", paw, I, v(.237, .182, .17).Mul(k))
		}
	}
	g.part("bill", "pink", v(0, -.23, .34).Mul(k), I, v(.19, .142, .107).Mul(k))
}
func (f *frame) tenor(t float64) {
	f.section = "Tenor"
	y := ease(t, 10.16, 10.919)
	leave := ease(t, 14.388, 15.321)
	if y <= .003 || leave >= .999 {
		return
	}
	wave := sin(7 * t)
	hop := sin(pi * ease(t, 13.473, 14.342))
	k := y * (1 - leave)
	center := v(3.859+.166*wave, -2.732+1.947*y+1.228*hop+.093*sin(11*t)+6*leave, -.123)
	g := group{f, center, rz(-5 * wave)}
	for _, s := range signs {
		foot := v(.458*s, -1.97+.482*max(0., s*wave)+.933*hop, -.187).Mul(k)
		knee := v(s*.43-.191, -1.061, -.188).Mul(k)
		g.rod("gold", O, knee, .077*k)
		g.rod("gold", knee, foot, .069*k)
		g.ball("flame", foot, .317*k, .103*k, 0)
	}
	for j := range 5 {
		a := float64(j)
		g.ball(colors[(j+1)%6], v(1.162+.125*a, .957-.284*a, -.33-a*.061).Mul(k), .351*k, .87*k, -31-18*a-13*wave)
	}
	g.ball("pink", O, 1.174*k, .804*k, 0)
	g.ball("flame", v(.233, .072, .188).Mul(k), .793*k, .42*k, 18+18*wave)
	for j := range 4 {
		g.ball("gold", v(.105*float64(j), .118-.096*float64(j), .316).Mul(k), .118*k, .053*k, -25)
	}
	stretch := ease(t, 10.904, 11.672)
	head := v(-.521-.283*cos(t*6), .728+stretch*(1.761+.298*wave), .059).Mul(k)
	g.arc("pink", v(-.647, .143, .011).Mul(k), v(-1.658, 1.713*stretch, .131).Mul(k), head, .238*k)
	h := g.sub(head, rz(14*wave))
	h.ball("pink", O, .653*k, .574*k, 0)
	h.part("bill", "gold", v(-.78, -.16, .073).Mul(k), rz(88), v(.162, .733, .19).Mul(k))
	h.part("bill", "flame", v(-.854, -.328, .069).Mul(k), rz(99+9*sin(17*t)), v(.083, .637, .109).Mul(k))
	h.eye(v(-.092, .108, .218).Mul(k), .259*k, 1, -.218)
	h.hat(v(.121, .466, .044).Mul(k), .641*k)
}
func (f *frame) troupe(t float64) {
	f.trap(t, -.686, 8.581)
	f.trap(t, -4.248, 9.387)
	f.trap(t, 3.859, 10.315)
	f.rabbit(t)
	f.tenor(t)
	f.fishKing(t)
	f.letters(t)
}
func (f *frame) letters(t float64) {
	t -= 9.407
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
		h := group{f, v([]float64{-5.393, -3.61, -1.579, .188, 1.718, 3.525, 5.624}[i], (1-ease(dt, 0, .417))*(-6.613)+.097*sin(dt*9)*math.Exp(-dt*1.581), .199), rz(18 * (1 - k))}
		for _, p := range strokes {
			a := h.at(v(p[0]*k, p[1]*k, 0))
			b := h.at(v(p[2]*k, p[3]*k, 0))
			f.bar("cube", "deep", a, b, .345*k, .318*k)
			f.put("cube", "deep", a, I, u(.343*k))
			f.put("cube", "deep", b, I, u(.343*k))
		}
	}
}
