package main

import (
	bp "github.com/Ceinl/elation/assetblueprint"
	"math"
)

// A bent porcelain terminal in a swallowtail jacket.
func addCodex(s *bp.Source) {
	g := ring(32, row{-.49, .86, .84, 0, 0}, row{-.381, .98, .976, 0, 0}, row{-.171, 1, 1, 0, 0}, row{.231, .982, .986, 0, 0}, row{.425, .914, .91, 0, 0}, row{.5, .824, .824, 0, 0})
	for i, p := range g.Vertices {
		p.X = math.Copysign(math.Pow(abs(p.X), .471), p.X)
		p.Z = math.Copysign(math.Pow(abs(p.Z), .471), p.Z)
		g.Vertices[i] = p
	}
	s.Add("shell", shape(g, 34), "milk", O)
	s.Add("smoking", shape(ring(12, row{-.409, .323, .206, 0, 0}, row{-.247, .275, .254, 0, 0}, row{.196, .437, .251, 0, 0}, row{.314, .418, .238, 0, 0}, row{.374, .282, .166, 0, 0}), 22), "night", O)
	s.Add("badge", rosette(5, .457), "lemon", O)
}

func (g group) ball(m string, p V, x, y, z float64) { g.part("bulb", m, p, I, v(x, y, z)) }
func (g group) bone(m string, a, b V, r float64) {
	g.line(m, a, b, r)
	g.pearl(m, a, r)
	g.pearl(m, b, r)
}
func (g group) terminal(n float64) {
	g.part("shell", "milk", O, rx(90), v(.802, .81, .622))
	g.part("shell", "charcoal", v(0, .003, .275), rx(90), v(.713, .339, .506))
	for _, s := range signs {
		g.ball("garnet", v(.769*s, 0, .001), .138, .274, .227)
		g.ball("amber", v(.861*s, .021, .048), .084, .168, .143)
	}
	g.bone("rain", v(-.384, .194, .472), v(-.141, 0, .472), .064)
	g.bone("rain", v(-.141, 0, .472), v(-.384, -.194, .472), .064)
	blink := .167 * (1 - cos(pi*n/12))
	g.bone("rain", v(.056, -.161, .472), v(.401, -.161+blink*.49, .472), .062)
	g.lozenge("iris", v(.477, .224, .452), .054, .029, 24)
	g.lozenge("iris", v(.389, .245, .452), .019, .016, 0)
	wire := v(.301+.182*sin(n*pi/12), .867+.046*sin(n*pi/6), .042)
	g.bone("charcoal", v(.083, .443, 0), v(.003, .763, 0), .044)
	g.bone("charcoal", v(.003, .763, 0), wire, .042)
	g.part("badge", "amber", wire, rz(15+25*sin(n*pi/12)), v(.195, .195, .092))
	g.part("badge", "lemon", wire.Add(Z.Mul(.062)), rz(15+25*sin(n*pi/12)), v(.142, .142, .06))
}

func (g group) mitten(side float64, point float64) {
	g.ball("milk", O, .164, .174, .174)
	for i := range 3 {
		t := float64(i)
		a := v((.106-.107*t)*side, .073-.021*t, .053)
		tip := a.Add(v((1-t)*.024*side, .106-.016*t, .019))
		if i == 0 {
			tip = tip.Add(v(0, .205*point, .006))
		}
		g.bone("milk", a, tip, .063)
	}
	g.bone("milk", v(-.122*side, -.031, .045), v(-.183*side, .074, .107), .073)
}
func (g group) boot(s float64) {
	g.ball("charcoal", v(.096*s, .054, .061), .295, .078, .271)
	g.ball("night", v(.076*s, .118, .069), .294, .148, .254)
	g.ball("cream", v(.003, .178, 0), .154, .133, .182)
	g.lozenge("iris", v(s*.209, .178, .283), .061, .016, -23*s)
}

// Four beats to each side. The planted shoe is fixed in stage coordinates.
// Compression starts on the preceding eighth note. Both legs compress
// again on the landing, before the second phrase answers the first.
func codex(g group, n float64) {
	phase := math.Mod(n, 48)
	side := 1.
	if n >= 48 {
		side = -1
	}
	weight := side * key(phase, 0, 0, 4, -.174, 10, .267, 18, .251, 24, .168, 33, -.186, 42, -.168, 48, 0)
	kick := key(phase, 0, 0, 4, 0, 9, .916, 12, 1, 15, 1, 23, 0)
	cross := key(phase, 0, 0, 25, 0, 31, 1, 34, 1, 39, 0)
	prep := key(phase, 0, 0, 4, 1, 10, 0, 18, 0, 23, 1, 29, 0, 38, 1, 42, 0, 46, .771, 48, 0)
	hop := sin(pi * ease(phase, 38, 46))
	bob := 1.346 - .176*prep + .079*kick + .312*hop
	chest := v(weight, bob, 0)
	roll := side*(13*kick-16*cross+4*hop) - 14*weight
	twist := side * (26*kick - 36*cross + 11*hop)
	g.part("iris", "violet", v(.631*weight, .012, 0), rx(-90), v(.914-.221*hop, .338, .011))
	body := g.sub(chest, rz(roll).Mul(ry(twist)))
	for _, s := range signs {
		lift := 0.
		fold := 0.
		if s != side {
			lift = kick
		} else {
			fold = cross
		}
		hip := body.at(v(s*.173, -.326, 0))
		foot := v(s*(.329+.841*lift-1.171*fold+.266*hop), .741*lift+.477*fold+.313*hop, .42*lift+.552*fold)
		ankle := foot.Add(v(0, .165, 0))
		k := 1 - .65*ease(foot.Y, 0, .718)
		g.part("iris", "violet", v(foot.X+s*.11, .012, foot.Z), rx(-90), v(.366*k, .256*k, .006))
		knee := hip.Lerp(ankle, .503).Add(v(s*(.112+.084*prep-.187*lift+.236*fold), .201*lift+.165*fold, .196+.091*prep+.153*fold))
		g.bone("charcoal", hip, knee, .126)
		g.bone("charcoal", knee, ankle, .096)
		g.line("amber", knee.Lerp(ankle, .434), knee.Lerp(ankle, .552), .109)
		g.sub(foot, rz(s*(18*lift-22*fold+8*hop))).boot(s)
		body.part("leaf", "charcoal", v(s*.237, -.439, -.209), rz(s*(17+21*cross)), v(.342, .661, .091))
	}
	body.part("smoking", "charcoal", O, I, u(1))
	body.part("leaf", "cream", v(0, .111, .25), I, v(.442, .502, .048))
	for _, s := range signs {
		body.part("leaf", "jade", v(s*.172, .089, .27), rz(-22*s), v(.16, .508, .06))
		body.part("bill", "rouge", v(s*.153, .201, .39), rz(90), v(.131, .169, .1))
	}
	body.pearl("amber", v(0, .197, .427), .081)
	body.pearl("amber", v(0, -.186, .272), .037)
	head := chest.Add(v(-.148*side*kick+.13*side*cross, .967-.054*prep, .039))
	g.sub(head, rz(-16*side*kick+15*side*cross+8*sin(n*pi/12)).Mul(ry(.61*twist))).terminal(n)
	for _, s := range signs {
		up := 0.
		low := 0.
		if s == side {
			up = kick
			low = cross
		} else {
			up = cross
			low = kick
		}
		shoulder := body.at(v(.398*s, .146, 0))
		hand := chest.Add(v(s*(.756+.58*up+.466*low+.38*hop), -.161+1.19*up+.311*low+.747*hop-.135*prep, .27+.294*low))
		elbow := shoulder.Lerp(hand, .5).Add(v(s*(.238-.198*up), -.214+.19*up, -.103))
		g.bone("charcoal", shoulder, elbow, .104)
		g.bone("night", elbow, hand, .091)
		g.line("amber", elbow.Lerp(hand, .526), elbow.Lerp(hand, .719), .125)
		g.line("milk", elbow.Lerp(hand, .716), hand, .139)
		g.sub(hand, rz(-s*(127-88*up+-43*low-75*hop))).mitten(s, ease(up, .21, .913))
	}
}
