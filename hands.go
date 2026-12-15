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
func (f *frame) wearGlove(hand grasp, side float64) {
	mat := "white"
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
