package main

func (f *frame) fit(n int) {
	f.mask(O, I)
	f.gloved(1, grip(1))
	lens := []Q{ry(8), ry(161), ry(-82).Mul(rx(-21)), rx(-70)}[n]
	f.camera(v(1.534, .079, 0).Add(tr(lens, v(0, 0, 3.24))), lens, 26)
}
