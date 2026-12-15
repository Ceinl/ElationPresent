package main

import (
	"math"

	a "github.com/Ceinl/elation/assets/animation"
	r "github.com/Ceinl/elation/assets/animation/render"
)

// Use separate voxel grids for the figure and the table. Otherwise the
// sampling volume would spend most of its cells on empty air above the stage.
func (f *frame) blocks() {
	original := f.scene
	left := original
	left.Nodes = nil
	actor := original
	actor.Nodes = nil
	table := original
	table.Nodes = nil
	// Leave a small margin at white for voxel atlas interpolation.
	for i := range actor.Materials {
		actor.Materials[i].BaseColor = actor.Materials[i].BaseColor.Mul(.9999)
	}
	for _, n := range original.Nodes {
		if n.Mesh >= 0 && n.Name[:5] == "Table" {
			table.Nodes = append(table.Nodes, n)
		} else if n.Mesh >= 0 && n.Name[:7] != "Chamber" {
			actor.Nodes = append(actor.Nodes, n)
		} else {
			left.Nodes = append(left.Nodes, n)
		}
	}
	for _, s := range []*a.Scene{&actor, &table} {
		model, err := r.StyledModel(s, r.Options{Style: r.StyleVoxel, VoxelResolution: 41})
		ok(err)
		for _, n := range model.Nodes {
			m := model.Meshes[n.Mesh]
			mat := model.Materials[m.Material]
			m.Material = len(left.Materials)
			left.Materials = append(left.Materials, mat)
			n.Mesh = len(left.Meshes)
			left.Meshes = append(left.Meshes, m)
			left.Nodes = append(left.Nodes, n)
		}
	}
	for i, n := range left.Nodes {
		if n.Camera != nil {
			f.cam = i
		}
	}
	f.scene = left
}
func random(index int) float64 {
	x := math.Sin(float64(index)*832.313+73.1) * 47493.334
	return x - math.Floor(x)
}

// Split the *drawn* model into its original triangular panels, transport the
// corners in world space and let the wireframe renderer find their moving edges.
func (f *frame) scatter(elapsed float64) {
	pose, e := f.scene.Sample(-1, 0, false)
	ok(e)
	draws, e := f.scene.DeformAll(pose)
	ok(e)
	cam := f.scene.Nodes[f.cam]
	m := a.Mesh{Name: "Unstitched", Material: 0}
	for _, draw := range draws {
		node := f.scene.Nodes[draw.Node]
		mesh := f.scene.Meshes[node.Mesh]
		for i := 0; i < len(mesh.Indices); i += 3 {
			id := draw.Node*2089 + i
			p, q, r := draw.Positions[mesh.Indices[i]], draw.Positions[mesh.Indices[i+1]], draw.Positions[mesh.Indices[i+2]]
			center := p.Add(q).Add(r).Mul(1. / 3.)
			drift := center.Sub(v(0, 4.1, -3.7))
			delay := .22*random(id) + .038*min(4., length(drift))
			if node.Name[:7] == "Chamber" {
				delay = 0
			}
			t := max(0., elapsed-delay)
			expand := t * t * (1 + random(id+2)*1.3)
			bias := v(random(id+3)-.5, random(id+4)-.5, random(id+5)-.68)
			axis := v(random(id+7)-.5, random(id+8)-.5, random(id+9)-.5).Unit()
			spin := rot(axis, (random(id+30)-.5)*655*t)
			velocity := drift.Unit().Add(bias.Mul(1.94)).Add(v(0, .12, 0))
			next := center.Add(velocity.Mul(8.7 * expand)).Add(v(0, -1.33*t*t, 0))
			fade := 1 - ease(t, .28, .73+.26*random(id+11))
			if node.Name[:7] == "Chamber" {
				fade = 1 - ease(t, 0, .455)
				next = center.Add(drift.Mul(t * 3))
				spin = I
			}
			if fade < .005 {
				continue
			}
			normal := tr(spin, q.Sub(p).Cross(r.Sub(p)).Unit())
			for _, pt := range []V{p, q, r} {
				m.Indices = append(m.Indices, uint32(len(m.Positions)))
				m.Positions = append(m.Positions, next.Add(tr(spin, pt.Sub(center)).Mul(fade)))
				m.Normals = append(m.Normals, normal)
			}
		}
	}
	f.scene.Nodes = []a.Node{cam}
	f.scene.Meshes = nil
	f.cam = 0
	if len(m.Indices) > 0 {
		f.scene.Meshes = []a.Mesh{m}
		f.scene.Nodes = append(f.scene.Nodes, a.Node{Name: "Flight", Mesh: 0, Parent: -1, Skin: -1, Local: a.IdentityTransform()})
	}
}
func detailAt(n int) int {
	switch n {
	case 336, 388:
		return 2
	case 378, 398, 446:
		return 1
	}
	if n >= 466 && n < 507 {
		return 1
	}
	return 0
}

// Holds are sampled once. No screen-space or interpolation effects are used.
func exposure(n int) int {

	if n >= 324 && n < 507 {
		for _, k := range []int{466, 446, 432, 420, 408, 398, 388, 378, 368, 352, 336, 324} {
			if n >= k {
				if k == 466 {
					return n
				}
				return k
			}
		}
	}
	if n >= 507 && n < 518 {
		return 507
	}
	return n
}
func (f *frame) after(n int) {
	if n >= 507 {
		f.finale(float64(n-518) / 30)
		return
	}
	f.play(11)
	switch n {
	case 336:
		f.blocks()
	case 352:
		f.opts.Style = r.StyleLowPoly
	case 408:
		f.opts.Style = r.StyleInk
	case 420:
		f.opts.Style = r.StylePixelArt
	case 432:
		f.opts.Style = r.StylePapercraft
	case 446:
		f.opts.Style = r.StyleWireframe
	default:
		if n >= 466 {
			f.opts.Style = r.StyleWireframe
			f.scatter(float64(n-465) / 30)
		}
	}
}
