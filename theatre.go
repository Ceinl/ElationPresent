package main

// The pilot light leaves a marquee behind. The floor, wings, lights and
// proscenium open in the order that the comet passes them.
func (f *frame) marquee(t float64) {
	if t < 5.55 {
		return
	}
	f.section = "Marquee"
	curtain := ease(t, 14.46, 15.981)
	center := group{f, O, rz(-5 * sin(curtain*pi))}
	wash := ease(t, 5.64, 8.744)
	if wash > .001 && curtain < 1 {
		y := -8.423 + 8.423*wash - 12*curtain
		center.part("cube", "deep", v(0, y-8.29+7.9*wash, -8), I, v(30, 17, .082))
	}
	line := ease(t, 7.077, 8.05) * (1 - ease(t, 14.55, 15.636))
	if line > .003 {
		for i := -10; i < 10; i++ {
			for j := 0; j < 6; j++ {
				p := v(float64(i)*1.316+.658, -3.063, -7.803+float64(j)*2.392)
				k := ease(t, 7.02+float64(10-i)*.029+.053*float64(j), 7.482+float64(10-i)*.029+.053*float64(j)) * (1 - ease(t, 14.509+.104*float64(j), 15.201+.104*float64(j)))
				if k > .005 {
					center.part("cube", []string{"slate", "blue"}[(i+j+10)%2], p, rx(-81*(1-k)), v(1.318, .052, 2.42*k))
				}
			}
		}
	}
	// Satin folds stay beyond the moving figure and overlap the edge of the ring.
	for _, s := range signs {
		begin := 6.363
		if s < 0 {
			begin = 8.156
		}
		for i := range 6 {
			p := float64(i)
			extend := ease(t, begin+.068*p, begin+.747+.068*p) * (1 - ease(t, 14.42+.059*p, 15.376+.059*p))
			if extend < .004 {
				continue
			}
			center.part("round", []string{"pink", "rouge", "flame", "scarlet", "pink", "rouge"}[i], v(s*(8.284+.506*p+3.188*(1-extend)), .814, -2.157-.12*p), rz(s*(4.5+.651*p)), v(.693, 8.653, .566))
		}
	}
	if t < 5.692 {
		return
	}
	for j := range 88 {
		start := 5.692 + 3.596*float64(j)/88
		if t <= start {
			break
		}
		s := ease(t, start, start+.165) * (1 - ease(t, 14.423+.82*float64(j)/88, 15.147+.82*float64(j)/88))
		if s < .003 {
			continue
		}
		a := flight(start)
		b := flight(min(9.2879, start+3.596/88))
		z := -2.638
		place := func(p V) V { return v(p.X*1.247, p.Y*1.247, z).Add(v(0, 8.5*curtain*curtain, 0)) }
		a = place(a)
		b = place(b)
		center.rod("gold", a, b, .167*s)
		center.pearl("eye", a.Add(v(0, 0, .166)), s*(.074+.019*sin(t*7-float64(j)*.42)))
		if j%4 == 0 {
			center.star([]string{"acid", "jade", "pink"}[(j/4)%3], a.Mul(1.178), 87*t, .243*s)
		}
	}
	for i := range 19 {
		k := float64(i)
		x := random(i+70)*13.3 - 6.65
		y := random(i+10)*2.981 + .41
		s := ease(t, 8+.042*k, 8.63+.042*k) * (1 - ease(t, 14.262, 15.096))
		if s > .005 {
			center.star(colors[i%6], v(x*1.282, y*1.293, -4.069), 47*t+k*31, (.122+.052*cos(t*5+k))*s)
		}
	}
}

// A small stage for each pair of feet. Two shafts turn flat into trapdoors.
func (f *frame) trap(t, x, start float64) {
	g := group{f, v(x, -2.915, 0), I}
	k := ease(t, start-.335, start+.126) * (1 - ease(t, 14.298, 14.98))
	if k < .001 {
		return
	}
	g.ball("deep", O, 1.581*k, .194, 0)
	for _, s := range signs {
		g.rod("jade", v(s*1.51*k, 0, .131), v(s*1.824*k, .104, .131), .035)
		g.star("gold", v(s*1.85*k, .128, .137), t*90, .135)
	}
}
func (f *frame) theatre(t float64) {
	f.marquee(t)
	if t < 8.306 {
		return
	}
	f.troupe(t)
}
