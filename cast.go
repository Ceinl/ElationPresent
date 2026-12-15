package main

import (
	bp "github.com/Ceinl/elation/assetblueprint"
	a "github.com/Ceinl/elation/assets/animation"
	"math"
)

// Each actor draws in its own coordinates, with both soles on local Y=0.
// Time is a fractional frame in [0,96). Supply a draw function to enable
// the second mark without changing the camera, transition or render driver.
type actor struct {
	name               string
	position           V
	yaw, scale, offset float64
	draw               func(group, float64)
}

var lead = actor{"Codex", v(0, .081, -1.99), 0, 1, 0, codex}
var guest = actor{"Guest", v(1.658, .081, -1.99), -7, .936, 0, nil}

func addCompany(s *bp.Source) {
	addCodex(s)
	// Add the guest's own Blueprint parts and materials here.
}
func (f *frame) spawn(who actor, n float64) {
	if who.draw == nil {
		return
	}
	f.section = who.name
	parent := len(f.scene.Nodes)
	f.scene.Nodes = append(f.scene.Nodes, a.Node{Name: who.name, Mesh: -1, Parent: -1, Skin: -1, Local: a.Transform{Translation: who.position, Rotation: ry(who.yaw), Scale: u(who.scale)}})
	who.draw(group{f, O, I}, math.Mod(n+who.offset+96, 96))
	for j := parent + 1; j < len(f.scene.Nodes); j++ {
		if f.scene.Nodes[j].Parent < 0 {
			f.scene.Nodes[j].Parent = parent
		}
	}
}
func (f *frame) dance(n float64) {
	f.camera(v(0, 2.277, 4.123), rx(-2.66), 45.9)
	f.opts.Exposure = 1.46
	f.opts.Bloom = -1
	f.opts.DisableShadows = true
	for i := range 48 {
		f.panel(i, 119)
	}
	f.section = "Encore"
	f.marquee(119, 1)
	g := group{f, v(0, 1.782, -4.249), I}
	g.lozenge("jade", O, 3.56, 3.46, 0)
	g.lozenge("stage", v(0, 0, .043), 3.469, 3.388, 0)
	g.lozenge("violet", v(0, 0, .052), 3.374, 3.298, 0)
	g.lozenge("jade", v(0, 0, .061), 3.079, 3.017, 0)
	for _, s := range signs {
		for j := range 6 {
			t := float64(j)
			k := .137 + .074*cos(n*pi/12+t*1.784)
			g.flash("milkglass", v(s*(2.485+.266*cos(t*3)), 1.991-t*.593, .122), k*.61, k, 9)
		}
	}
	podium := group{f, v(0, .067, -1.99), I}
	podium.part("iris", "garnet", O, rx(-90), v(3.609, 1.65, .025))
	podium.part("iris", "amber", v(0, .003, 0), rx(-90), v(3.531, 1.565, .02))
	podium.part("iris", "iris", v(0, .009, 0), rx(-90), v(3.451, 1.492, .012))
	solo := lead
	if guest.draw != nil {
		solo.position.X = -1.658
		solo.scale = .936
		solo.yaw = 7
	}
	f.spawn(solo, n)
	f.spawn(guest, n)
	if guest.draw == nil {
		g.sign()
	}
}

// The name is built from modular strokes on the back wall.
func (g group) sign() {
	h := g.sub(v(0, 2.765, .582), I)
	h.flat("amber", O, 3.782, .884, .12)
	h.flat("charcoal", v(0, 0, .063), 3.709, .789, .07)
	lines := [][][4]float64{
		{{.17, .245, -.17, .245}, {-.17, .245, -.17, -.245}, {-.17, -.245, .17, -.245}},
		{{-.17, .245, .17, .245}, {-.17, .245, -.17, -.245}, {-.17, -.245, .17, -.245}, {.17, -.245, .17, .245}},
		{{-.17, .245, -.17, -.245}, {-.17, -.245, .043, -.245}, {.043, -.245, .175, -.121}, {.175, -.121, .175, .121}, {.175, .121, .043, .245}, {.043, .245, -.17, .245}},
		{{.17, .245, -.17, .245}, {-.17, .245, -.17, -.245}, {-.17, -.245, .17, -.245}, {-.17, 0, .084, 0}},
		{{-.191, .245, .191, -.245}, {-.191, -.245, .191, .245}},
	}
	for i, letter := range lines {
		for _, l := range letter {
			x := .578 * (float64(i) - 2)
			a := v(x+l[0], l[1], .116)
			b := v(x+l[2], l[3], .116)
			h.line("cream", a, b, .047)
			h.pearl("cream", a, .047)
			h.pearl("cream", b, .047)
		}
	}
	for _, s := range signs {
		h.flash("lemon", v(s*1.636, 0, .124), .091, .193, 0)
	}
}
