package main

import (
	"math"

	a "github.com/Ceinl/elation/assets/animation"
	r "github.com/Ceinl/elation/assets/animation/render"
)

func detailAt(n int) int {
	if n >= 193 && n < 276 {
		return 1
	}
	return 0
}

func exposure(n int) int {
	switch {
	case n >= 145 && n < 164:
		return 145
	case n >= 164 && n < 193:
		return 164
	case n >= 193 && n < 224:
		return 193
	case n >= 224 && n < 257:
		return 224
	case n >= 376:
		return 376
	}
	return n
}
func (f *frame) after(n int) {
	if n >= 257 {
		f.shadow(float64(n-257) / 30)
		return
	}
	f.camera(eye, rx(-24.3), 43)
	f.opts.Exposure = .000001 + .76*ease(float64(n), 131, 145)
	if n == 224 {
		f.opts.Style = r.StyleWireframe
		f.neutral(0)
	} else {
		f.room()
		f.table()
	}
	if n == 164 {
		grid := stage(f.library, f.lod)
		grid.chair()
		for _, span := range [][2]int{{0, 2}, {2, 6}} {
			q := grid.scene
			q.Nodes = q.Nodes[span[0]:span[1]]
			f.grid(&q, 28)
		}
	} else {
		f.chair()
	}
}

// The wire renderer draws every triangle. Put the distant diagonals outside
// the lens without changing the three planes that bound this set.
func (f *frame) neutral(fade float64) {
	f.section = "Set"
	f.put("cube", "paper", v(0, 36-4, -11.398), I, v(130, 74, .01))
	f.put("cube", "paper", v(0, floorY-.006, -32), I, v(180, .01, 106))
	f.put("cube", "paper", v(0, -.14-6*fade, 11.73), I, v(140, .28, 24))
}

type stroke struct {
	a, b  V
	outer bool
}

func (f *frame) edges() []stroke {
	pose, e := f.scene.Sample(-1, 0, false)
	ok(e)
	pieces, e := f.scene.DeformAll(pose)
	ok(e)
	type edge struct{ p, q V }
	var out []stroke
	for _, piece := range pieces {
		idx := f.scene.Meshes[f.scene.Nodes[piece.Node].Mesh].Indices
		points := piece.Positions
		counts := map[edge]int{}
		normals := map[edge]V{}
		for i := 0; i < len(idx); i += 3 {
			p := points[idx[i]]
			q := points[idx[i+1]]
			r := points[idx[i+2]]
			n := q.Sub(p).Cross(r.Sub(p)).Unit()
			for k := 0; k < 3; k++ {
				a := points[idx[i+k]]
				b := points[idx[i+(k+1)%3]]
				if a.X > b.X || a.X == b.X && (a.Y > b.Y || a.Y == b.Y && a.Z > b.Z) {
					a, b = b, a
				}
				key := edge{a, b}
				if j, found := counts[key]; found {
					if normals[key].Dot(n) < .822 {
						out[j].outer = true
					}
					continue
				}
				counts[key] = len(out)
				normals[key] = n
				out = append(out, stroke{a, b, false})
			}
		}
	}
	return out
}
func planePoint(p V) V {
	h := max(0., p.Y-floorY)
	return v(p.X-h*2.102, floorY+.028, p.Z-.061*h+1.698*(p.X-chairOrigin.X)*ease(h, 0, 1.591))
}

// The ink leaves the surface in waves, then writes one foreshortened
// anamorphic drawing on the floor. The feet remain registration marks.
func (f *frame) shadow(t float64) {
	pan := ease(t, .007, 3.818)
	bleach := ease(t, 0, 1.262)
	returnRed := ease(t, .094, 1.305)
	f.camera(eye.Lerp(v(3.951, 9.791, 7.66), pan), ry(21.12*pan).Mul(rx(-24.3-13.874*pan)), 43-2*pan)
	f.opts.DisableShadows = t > 1.129
	f.opts.Exposure = .76 + 1.89*bleach
	f.neutral(ease(t, 0, 1.526))
	f.scene.Materials[f.sw["paper"]].BaseColor = v(.52, .50, .48).Lerp(v(.96, .97, .986), bleach)
	f.light("trace", v(.008, .012, .018))
	for _, name := range []string{"seat", "scarlet", "carmine"} {
		m := &f.scene.Materials[f.sw[name]]
		m.BaseColor = v(.52, .50, .48).Lerp(m.BaseColor.Mul(.315), returnRed)
	}
	f.chair()
	shell := stage(coarse, 1)
	shell.chair()
	if t > 2.78 {
		f.wash(shell, ease(t, 2.78, 3.788))
	}

	for i, line := range shell.edges() {
		p, q := line.a, line.b
		mid := p.Lerp(q, .5)
		h := (mid.Y - floorY) / 7.42
		phase := float64(i) * 2.39996
		delay := .72*(1-h) + .149*sin(phase) + .154
		lift := ease(t, delay, delay+1.142)
		land := ease(t, delay+.866, delay+1.795+1.13*h)
		move := ease(t, delay, delay+1.795+1.13*h)
		arch := math.Sin(pi * move)
		target := planePoint(p).Lerp(planePoint(q), .5)
		position := mid.Lerp(target, move)
		position = position.Add(v(-1.498*sin(h*pi)+.439*cos(phase), 1.338+.363*cos(phase), .48*sin(phase)).Mul(arch))
		axis := q.Sub(p).Lerp(planePoint(q).Sub(planePoint(p)), move)
		axis = tr(rz(arch*(71+42*sin(phase))).Mul(ry(43*arch)), axis)
		width := .023 + .011*(lift-land)
		if line.outer {
			width += .026 * land
		} else {
			width *= 1 - ease(t, delay+1.371, delay+2.35)
		}
		if width < .002 {
			continue
		}
		d := axis.Mul(.5 * (1 - .712*(lift-land)))
		f.bar("cube", "trace", position.Sub(d), position.Add(d), width, width)
	}
}
func (f *frame) grid(model *a.Scene, count int) {
	for i := range model.Materials {
		model.Materials[i].BaseColor = model.Materials[i].BaseColor.Mul(.999)
	}
	mesh, err := r.StyledModel(model, r.Options{Style: r.StyleVoxel, VoxelResolution: count})
	ok(err)
	for _, n := range mesh.Nodes {
		m := mesh.Meshes[n.Mesh]
		mat := mesh.Materials[m.Material]
		m.Material = len(f.scene.Materials)
		f.scene.Materials = append(f.scene.Materials, mat)
		n.Mesh = len(f.scene.Meshes)
		f.scene.Meshes = append(f.scene.Meshes, m)
		f.scene.Nodes = append(f.scene.Nodes, n)
	}
}

// A single wash of ink inside the transferred outlines. Project the same
// panels as the strokes and keep the opening in the back clear.
func (f *frame) wash(shell *frame, ink float64) {
	pose, err := shell.scene.Sample(-1, 0, false)
	ok(err)
	draws, err := shell.scene.DeformAll(pose)
	ok(err)
	mat := a.Material{Name: "Graphite", Unlit: true, DoubleSided: true, BaseColor: v(.959, .974, 1).Lerp(v(.084, .097, .138), ink), Roughness: 1}
	id := len(f.scene.Materials)
	f.scene.Materials = append(f.scene.Materials, mat)
	m := a.Mesh{Name: "Pool", Material: id}
	for _, piece := range draws {
		idx := shell.scene.Meshes[shell.scene.Nodes[piece.Node].Mesh].Indices
		for _, k := range idx {
			p := planePoint(piece.Positions[k])
			p.Y = floorY + .003
			m.Indices = append(m.Indices, uint32(len(m.Positions)))
			m.Positions = append(m.Positions, p)
			m.Normals = append(m.Normals, Y)
		}
	}
	f.scene.Nodes = append(f.scene.Nodes, a.Node{Name: "Pool", Parent: -1, Skin: -1, Mesh: len(f.scene.Meshes), Local: a.IdentityTransform()})
	f.scene.Meshes = append(f.scene.Meshes, m)
}
