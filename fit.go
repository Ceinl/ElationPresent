package main

func (f *frame) fit(index int) {
	f.mask(O, I)
	h := rim(1, false, false)
	if index == 2 {
		h = swivel(crest)
	}
	if index == 3 {
		h = rim(1, false, true)
		f.scene.Nodes = nil
		f.scene.Meshes = nil
		f.mask(O, ry(180))
	}
	f.forearm(1, h, 1)
	aim := v(1.22, 0, 0)
	if index == 2 {
		aim = v(.291, .959, .235)
	}
	lens := []Q{ry(24).Mul(rx(-21)), ry(136).Mul(rx(-8)), ry(-16).Mul(rx(17)), ry(149).Mul(rx(-9))}[index]
	f.camera(aim.Add(tr(lens, v(0, 0, 3.2))), lens, 29)
}
