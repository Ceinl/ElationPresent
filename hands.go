package main

import (
	"fmt"

	bp "github.com/Ceinl/elation/assetblueprint"
	a "github.com/Ceinl/elation/assets/animation"
)

// A glove is six continuous sections. Controls run from the heel to the
// knuckles, and from each knuckle through its two bends to the terminal pad.
type palmPose [6][5]V

func (g palmPose) mix(h palmPose, t float64) palmPose {
	for i := range g {
		for j := range g[i] {
			g[i][j] = g[i][j].Lerp(h[i][j], t)
		}
	}
	return g
}

type grasp struct {
	w    V
	turn Q
	pose palmPose
}

func (g grasp) mix(b grasp, t float64) grasp {
	return grasp{g.w.Lerp(b.w, t), g.turn.Slerp(b.turn, t), g.pose.mix(b.pose, t)}
}
func (g grasp) move(p V) grasp       { g.w = g.w.Add(p); return g }
func (g grasp) world(p V, q Q) grasp { g.w = p.Add(tr(q, g.w)); g.turn = q.Mul(g.turn); return g }

// Local thumb side is -Y. Mirror the whole cross-section for the other glove.
func relaxed(red bool, openness, curve float64) palmPose {
	var g palmPose
	g[0] = [5]V{v(.158, 0, -.028), v(-.067, 0, 0), v(-.314, -.012, .024), v(-.508, 0, .036), v(-.661, .012, .021)}
	for i := range 4 {
		t := float64(i) - 1.5
		y := t * .153

		d := []float64{.57, .627, .566, .433}[i]
		root := v(-.546+.022*abs(t), y, .044-.011*t*t)
		g[i+1][0] = root
		for j, l := range []float64{.215, .535, .813, 1} {
			bend := (.73 + .109*float64(i)) * curve
			h := l * bend
			x := l * cos(h*.67) * d
			z := d * l * sin(h*.72)
			g[i+1][j+1] = root.Add(v(-x, y*l*openness, -z))
		}
	}
	g[5] = [5]V{v(-.142, -.152, -.015), v(-.295, -.248, -.05), v(-.409, -.346-.076*openness, -.124), v(-.572, -.39-.086*openness, -.201), v(-.703, -.37-.11*openness, -.255)}
	if red {
		for j := range g[5] {
			g[5][j].Y *= -1
		}
	}
	return g
}
func rim(side float64, red, reverse bool) grasp {
	pose := relaxed(red, 0, 0)
	w := v(2.031, -.149, .185)
	if reverse {
		w.Z = .514
	}
	pose[0][3].Y = .072
	pose[0][4].Y = .091
	for i := range 4 {
		y := (float64(i) - 1.5) * .153
		x := []float64{.98, .904, .991, 1.108}[i]
		z := []float64{-.069, .013, -.037, -.155}[i]
		if reverse {
			z = []float64{.332, .257, .307, .404}[i]
		}
		bend := .087 - .014*float64(i)
		a := pose[i+1][0].Add(v(.043, .065, bend-.075))
		pose[i+1][0] = a
		b := v(x, y*1.099+.036, z).Sub(w)
		pose[i+1][1] = a.Lerp(b, .262).Add(v(-.033, .033, .063))
		pose[i+1][2] = a.Lerp(b, .58).Add(v(-.041, .038, .093))
		pose[i+1][3] = a.Lerp(b, .84).Add(v(-.032, .008, .051))
		pose[i+1][4] = b
	}
	thumb := [5]V{v(1.862, -.245, .099), v(1.661, -.242, -.054), v(1.456, -.225, -.259), v(1.299, -.154, -.393), v(1.045, -.067, -.367)}
	if reverse {
		thumb = [5]V{v(1.833, -.245, .389), v(1.629, -.251, .219), v(1.451, -.211, .052), v(1.274, -.128, .021), v(1.045, -.062, .096)}
	}
	for j, q := range thumb {
		if red {
			q.Y = -q.Y - .13
		}
		pose[5][j] = q.Sub(w)
	}
	return grasp{mirX(w, side), I, pose}
}

var crest = v(0, 1.151, .226)

// The crown knob is a swivel. The palm stays outside the path of the wings.
func swivel(p V) grasp {
	g := relaxed(false, .56, 1.39)
	g[0] = [5]V{v(.142, .04, 0), v(-.126, .018, .041), v(-.371, .055, .056), v(-.517, .045, .041), v(-.651, .047, .032)}
	g[1] = [5]V{v(-.518, -.127, .08), v(-.678, -.148, .055), v(-.848, -.2, .027), v(-1.017, -.243, -.018), v(-1.101, -.26, -.079)}
	g[5] = [5]V{v(-.172, -.124, -.032), v(-.374, -.212, -.158), v(-.581, -.269, -.298), v(-.784, -.278, -.352), v(-1.04, -.26, -.426)}
	for i := 2; i <= 4; i++ {
		for j := range 5 {
			g[i][j].Y += .061
			g[i][j].Z += .032
			flex := float64(j) / 4
			g[i][j].X += .27 * flex * flex
			g[i][j].Y -= .098 * flex * flex
			g[i][j].Z += .173 * sin(pi*flex)
		}
	}
	return grasp{p.Add(v(1.065, .255, .245)), I, g}
}

// Loft through each control in a parallel transported tangent frame. The
// six solids overlap inside the glove. There are no separate floating tips.
func handShape(p palmPose, side float64, lod int) S {
	var g G
	for k, points := range p {
		radii := [5]P{{.094, .081}, {.089, .082}, {.081, .076}, {.072, .067}, {.06, .05}}
		if k == 4 {
			for i := range radii {
				radii[i][0] *= .89
				radii[i][1] *= .87
			}
		}
		if k == 0 {
			radii = [5]P{{.198, .146}, {.222, .163}, {.313, .173}, {.341, .148}, {.306, .093}}
		}
		if k == 5 {
			radii = [5]P{{.131, .114}, {.142, .117}, {.111, .099}, {.092, .082}, {.078, .071}}
		}
		count := 8
		if k == 0 {
			count = 10
		}
		if lod == 1 {
			count = 6
		}
		if lod == 2 {
			count = 4
		}
		start := len(g.Vertices)
		rows := 0
		up := Y
		for i, c := range points {
			if lod == 2 && (i == 1 || i == 3) {
				continue
			}
			tangent := points[min(4, i+1)].Sub(points[max(0, i-1)]).Unit()
			up = up.Sub(tangent.Mul(up.Dot(tangent))).Unit()
			cross := tangent.Cross(up)
			insert := func(center V, rad P) {
				for j := range count {
					a := float64(j) * 2 * pi / float64(count) * side
					q := center.Add(up.Mul(cos(a) * rad[0])).Add(cross.Mul(sin(a) * rad[1]))
					g.Vertices = append(g.Vertices, mirX(q, side))
					if rows > 0 {
						a := start + (rows-1)*count + j
						b := start + (rows-1)*count + (j+1)%count
						quad(&g, a, b, b+count, a+count)
					}
				}
				rows++
			}
			insert(c, radii[i])
			if k > 0 && i == 4 && lod == 0 {
				insert(c.Add(tangent.Mul(.033)), P{.037, .031})
			}
		}
		end := start + (rows-1)*count
		for i := 1; i < count-1; i++ {
			g.Faces = append(g.Faces, F{start, start + i + 1, start + i}, F{end, end + i, end + i + 1})
		}
	}
	return shape(g, 78)
}
func (f *frame) wearGlove(hand grasp, side float64, red bool) {
	mat := "white"
	if red {
		mat = "scarlet"
	}
	shape := handShape(hand.pose, side, f.lod)
	// Compile the posed control net through the same Direct Blueprint build.
	glove := bp.New("Kid glove", 700, bp.Material{Name: "thread", Color: "#ffffff"})
	glove.Add("hand", shape, "thread", O)
	res, err := glove.Build(bp.Options{})
	ok(err)
	m := res.Scene.Meshes[0]
	m.Material = f.sw[mat]
	m.Name = fmt.Sprintf("Glove-%s-%g", mat, side)
	f.scene.Meshes = append(f.scene.Meshes, m)
	f.scene.Nodes = append(f.scene.Nodes, gloveNode(m.Name, len(f.scene.Meshes)-1, hand))
}
func gloveNode(name string, id int, h grasp) a.Node {
	return a.Node{Name: name, Mesh: id, Parent: -1, Skin: -1, Local: a.Transform{Translation: h.w, Rotation: h.turn, Scale: u(1)}}
}

func tableau() palmPose {
	p := relaxed(true, 1.13, .453)
	p[5] = [5]V{v(-.12, .138, -.09), v(-.185, .285, -.122), v(-.26, .417, -.188), v(-.369, .563, -.226), v(-.494, .653, -.214)}
	for i := 1; i <= 4; i++ {
		for j := 1; j <= 4; j++ {
			h := float64(j) / 4
			p[i][j].Z -= .097 * h * sin(float64(i)*1.39)
			if i == 1 {
				p[i][j].X += .229 * h * h
				p[i][j].Z -= .279 * h * h
			}
		}
	}
	return p
}
