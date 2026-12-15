package main

import (
	"fmt"
	bp "github.com/Ceinl/elation/assetblueprint"
	"math"
)

// Folded stock bounded by two profiles. All parts have a back and a rim.
func sweep(n int, at func(t float64) [4]V) S {
	var g G
	for j := 0; j <= n; j++ {
		row := at(float64(j) / float64(n))
		g.Vertices = append(g.Vertices, row[:]...)
		if j > 0 {
			for k := range 4 {
				a := (j - 1) * 4
				next := (k + 1) % 4
				quad(&g, a+k, a+k+4, a+next+4, a+next)
			}
		}
	}
	quad(&g, 0, 1, 2, 3)
	b := n * 4
	quad(&g, b, b+3, b+2, b+1)
	return shape(g, 20)
}
func band(lo, hi float64, n int, low, high func(x float64) float64) S {
	return sweep(n, func(t float64) [4]V {
		x := lo + (hi-lo)*t
		a, b := low(x), high(x)
		return [4]V{v(x, a, 0), v(x, b, 0), v(x, b, -.055), v(x, a, -.055)}
	})
}
func upper(x float64) float64 { return .664 + .477*x*x }
func lower(x float64) float64 { return -1.392 + 2.468*x*x }
func vermilion(x float64) float64 {
	return upper(x) + .508*(1-.192*cos(9*x)*math.Exp(-7*x*x))*math.Sqrt(max(0., 1-x*x)) + .061
}
func lowerLip(x float64) float64 { return lower(x) - .507*(1-x*x) - .058 }
func addSmile(add func(string, S, string)) {
	add("rim", band(-1, 1, 56, lowerLip, vermilion), "lacquer")
	add("laugh", band(-1, 1, 56, lower, upper), "charcoal")
	add("gleam", band(-.649, -.231, 15, func(x float64) float64 { return vermilion(x) - .15 - .054*sin((x+.649)*7.49) }, func(x float64) float64 { return vermilion(x) - .142 + .038*sin((x+.649)*7.49) }), "milkglass")
	add("heel", band(-.561, .473, 24, func(x float64) float64 { return lowerLip(x) + .124 }, func(x float64) float64 { return lowerLip(x) + .143 + .114*sin((x+.561)*3.03) }), "salmon")
	for i := range 10 {
		l := float64(i)/5 - 1 + .004
		r := l + .192
		add(fmt.Sprintf("ivory%d", i), band(l, r, 10, func(x float64) float64 {
			return upper(x) - (.635-.53*x*x)*(1-.71*math.Pow(x, 8)) + .044*math.Pow((x-l-.096)/.096, 8)
		}, func(x float64) float64 { return upper(x) + .007 }), "cream")
	}
	add("mouthfloor", band(-.594, .594, 32, func(x float64) float64 { return lower(x) + .008 }, func(x float64) float64 { return -.521 - .558*x*x - .081*cos(5*x) }), "rouge")
}

// The floor runner is the tip of the tongue. A fold travels out from
// between the lips, then passes the camera along the checkerboard.
func (f *frame) runner(n float64) {
	unfold := ease(n, 88, 109)
	if unfold < .002 {
		return
	}
	f.section = "Runner"
	bpRun := bp.New("Runner", 6400, bp.Material{Name: "felt", Color: "#FFFFFF"})
	add := func(name string, left, right float64, bias float64) {
		bpRun.Add(name, sweep(56, func(t float64) [4]V {
			d := t * unfold
			progress := ease(d, 0, .352)
			roll := ease(t, .73, 1) * (1 - ease(unfold, .84, 1))
			y := .073 + 1.951*(1-progress) + .418*sin(pi*progress) + roll*(.766+.335*unfold)*ease(unfold, .075, .523) + bias + .054*sin(13*d+.4*n)*sin(pi*unfold)
			z := -3.857 + 9.876*d
			w := (1.107 + .087*sin(pi*progress) - .457*math.Pow(t, 9)*(1-ease(unfold, .82, 1))) * (.424 + .576*ease(unfold, 0, .207))
			return [4]V{v(w*left, y, z), v(w*right, y, z), v(w*right, y-.027, z), v(w*left, y-.027, z)}
		}), "felt", O)
	}
	add("Ribbon", -1, 1, 0)
	add("RibbonL", -.926, -.867, .008)
	add("RibbonR", .867, .926, .008)
	add("Seam", -.019, .019, .007)
	result, e := bpRun.Build(bp.Options{})
	ok(e)
	run := stage(result.Scene, 0)
	for i, name := range []string{"Ribbon", "RibbonL", "RibbonR", "Seam"} {
		m := run.library.Meshes[run.catalog[name]]
		m.Material = f.sw[[]string{"rouge", "amber", "amber", "garnet"}[i]]
		f.addStrip(name, m)
	}
}

func (f *frame) joke(n float64) {
	f.section = "Punchline"
	pop := ease(n, 48, 59)
	surge := ease(n, 68, 85)
	back := ease(n, 74, 90)
	p := v(0, .031, 0).Lerp(v(0, 1.666, 1.561), pop).Lerp(v(0, 3.011, -4.146), surge)
	p = p.Add(v(.181*sin(pi*surge), .477*sin(surge*pi), .47*sin(pi*surge)))
	q := look.Mul(rz(key(n, 47, 0, 54, -9, 62, 14, 70, -12))).Slerp(I, surge)
	size := key(n, 47, .01, 54, .532, 61, 1.008, 67, .872, 76, 1.157, 85, 1.028, 90, 1.087)
	wide := size * (1 - .062*sin(pi*surge))
	open := key(n, 47, .6, 55, .663, 60, .852, 67, .654, 77, .846, 83, .68, 89, 1.205, 95, 1, 105, 1.014, 113, 1)
	height := size * open
	g := group{f, p, q}
	if n >= 68 {
		f.marquee(n, back)
	}
	emphasis := ease(n, 53, 59) * (1 - ease(n, 66, 76))
	if emphasis > .001 {
		g.part("spike", "charcoal", v(0, -.083, -.259), rz(5), v(3.311, 2.339, .07).Mul(size*emphasis))
		g.part("spike", "lemon", v(0, .051, -.191), rz(5), v(3.182, 2.243, .07).Mul(size*emphasis))
	}
	for _, r := range []struct {
		name, color string
		w, h, z, y  float64
	}{
		{"rim", "charcoal", 2.816, 1.13, -.103, -.058},
		{"rim", "garnet", 2.715, 1.045, -.032, -.068},
		{"rim", "lacquer", 2.687, 1, .036, .0},
		{"laugh", "charcoal", 2.526, .954, .096, .0},
		{"gleam", "milkglass", 2.669, 1, .107, 0},
		{"heel", "salmon", 2.649, 1, .109, 0},
		{"mouthfloor", "rouge", 2.488, .943, .164, .015},
	} {
		g.part(r.name, r.color, v(0, r.y*height, r.z*size), I, v(wide*r.w, height*r.h, size))
	}
	for j := range 10 {
		c := "cream"
		if j == 7 {
			c = "amber"
		}
		g.part(fmt.Sprintf("ivory%d", j), c, v(0, 0, .146*size), I, v(2.511*wide, .94*height, size))
	}
	star := key(n, 48, .02, 63, .55, 70, .01, 80, .022, 90, 1, 97, .144, 104, .62, 110, .12, 119, .092) * size
	g.flash("milkglass", v(1.313*wide, .57*height, .204*size), .279*star, .431*star, 9*n)
	f.runner(n)
	for _, s := range signs {
		for i := range 5 {
			d := float64(i)
			rise := ease(n, 96+d*1.39, 100+d*1.39)
			if rise < .003 {
				continue
			}
			pos := v(s*1.367, .16*rise, -.86+d*.628)
			f.put("bulb", "garnet", pos, I, v(.105, .153, .105).Mul(rise))
			f.put("bulb", "amber", pos.Add(v(0, .151*rise, 0)), I, u(.081*rise))
		}
	}
}

func (f *frame) marquee(n, back float64) {
	f.section = "Footlights"
	k := ease(n, 68, 84)
	if k < .004 {
		return
	}
	g := group{f, v(0, 2.935, -4.815), I}
	for j := range 42 {
		a := float64(j)*360/42 + 14*ease(n, 68, 114)
		h := g.sub(O, rz(a))
		h.part("leaf", []string{"iris", "violet", "rain", "violet", "iris", "violet"}[j%6], v(0, 2.61*k, .032), I, v(.411*k, 2.61*k, .039))
	}
	for _, s := range signs {
		for j := range 6 {
			t := float64(j)
			g.part("bulb", []string{"garnet", "lacquer", "berry", "garnet", "rouge", "garnet"}[j], v(s*(5.648-.321*t+.55*back), .586, .121+t*.058), rz(-s*(3+t)), v(.49*k, 5.167, .218))
		}
		g.flat("goldleaf", v(s*4.259, .351, .841), .39*k, 6.613, .163)
		g.flat("amber", v(s*4.259, .351, .88), .219*k, 6.613, .176)
		g.flat("garnet", v(s*4.259, -2.686, .973), .677*k, .433, .65)
		g.flat("amber", v(s*4.259, -2.471, .973), .756*k, .135, .676)
		g.flat("garnet", v(s*4.259, 2.791, .973), .677*k, .521, .65)
		g.flat("amber", v(s*4.259, 2.535, .973), .756*k, .135, .676)
		for j := range 14 {
			g.lozenge("cream", v(s*4.257, -2.56+float64(j)*.444, .982), .078*k, .083*k, 0)
		}
	}
	for j := -4; j <= 4; j++ {
		t := float64(j)
		g.part("bulb", "amber", v(1.062*t, 3.579-.024*t*t, .69), I, v(.878*k, .771, .108))
		g.part("bulb", "garnet", v(1.062*t, 3.618-.024*t*t, .754), I, v(.871*k, .748, .118))
		g.lozenge("amber", v(1.062*t, 2.91-.024*t*t, .861), .078, .092, 0)
	}
}
