package main

import "math"

// A single folded ribbon. Its two feet meet the underside of the seat.
func backrest() S {
	var g G
	n := 24
	if level > 0 {
		n = 8
	}
	m := 4
	if level == 0 {
		m = 8
	}
	for i := 0; i <= n; i++ {
		a := pi * (float64(i)/float64(n) - .5)
		x, y := sin(a), cos(a)
		foot := .17
		if i == 0 || i == n {
			foot = -.087
		}
		frame := []V{v((1.32+.663*y)*x, foot+3.691*math.Pow(y, .68), -.618-.923*y), v((.956+.262*y)*x, foot+2.05*math.Pow(y, .61), -.618-.810*y)}
		a0, a1 := frame[0], frame[1]
		if m == 4 {
			g.Vertices = append(g.Vertices, a0, a0.Add(Z.Mul(.273)), a1.Add(Z.Mul(.273)), a1)
		} else {
			g.Vertices = append(g.Vertices, a0.Lerp(a1, .05), a0.Add(Z.Mul(.05)), a0.Add(Z.Mul(.185)), a0.Lerp(a1, .115).Add(Z.Mul(.287)), a1.Lerp(a0, .117).Add(Z.Mul(.297)), a1.Add(Z.Mul(.178)), a1.Add(Z.Mul(.048)), a1.Lerp(a0, .052))
		}
		if i > 0 {
			for j := range m {
				k := (i - 1) * m
				l := (j + 1) % m
				quad(&g, k+j, k+l, k+l+m, k+j+m)
			}
		}
	}
	b := n * m
	for i := 1; i < m-1; i++ {
		g.Faces = append(g.Faces, F{0, i + 1, i}, F{b, b + i, b + i + 1})
	}
	return shape(g, 14)
}
func cushion() S {
	rows := []row{{-.259, 1.298, 1.279, .013, 0}, {-.201, 1.413, 1.335, .023, 0}, {-.078, 1.418, 1.344, .023, 0}, {0, 1.321, 1.287, .026, 0}}
	g := ring(24, rows...)
	for i, p := range g.Vertices {
		p.X = math.Copysign(math.Pow(abs(p.X/1.422), .61)*1.422, p.X)
		p.Z = math.Copysign(math.Pow(abs(p.Z/1.366), .61)*1.366, p.Z)
		g.Vertices[i] = p
	}
	return shape(g, 20)
}
func leg() S {
	n := 8
	if level > 0 {
		n = 4
	}
	return shape(ring(n, row{-.5, .094, .094, 0, 0}, row{.5, .158, .161, 0, 0}), 13)
}

const floorY = -3.52

var chairOrigin = v(3.032, -.027, -5.369)

func (f *frame) chair() {
	f.section = "Chair"
	g := group{f, chairOrigin, ry(-19)}
	g.part("arch", "scarlet", O, I, v(1, 1, 1.17))
	g.part("pad", "seat", O, I, u(1))
	for _, s := range signs {
		for _, d := range signs {
			a := v(s*1.278, floorY-chairOrigin.Y, d*1.337)
			b := v(s*.967, -.172, d*.917)
			g.part("leg", "carmine", a.Lerp(b, .5), align(b.Sub(a)), v(1, length(b.Sub(a)), 1))
		}
	}
}

func (f *frame) room() {
	f.section = "Room"
	f.put("curtain", "wall", v(0, 1.22, -11.4), I, v(44, 23, 1))
	f.put("cube", "plaster", v(0, floorY-.084, -3), I, v(44, .163, 28))
}
func (f *frame) table() {
	f.section = "Table"
	f.put("top", "wood", v(0, -.041, 1.927), rx(-90), v(16, 4.396, 8.2))
	f.put("cube", "night", v(0, -.181, 1.927), I, v(15.976, .23, 4.36))
}
