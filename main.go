package main

import (
	"fmt"
	"image/png"
	"os"
	"strconv"
	"sync"
	"time"

	bp "github.com/Ceinl/elation/assetblueprint"
	a "github.com/Ceinl/elation/assets/animation"
	r "github.com/Ceinl/elation/assets/animation/render"
)

// Intermezzo. Compile the kit, reload native GLBs and sample at 24 fps.
const duration = 576

func main() {
	if len(os.Args) < 4 {
		panic("usage: intermezzo OUTPUT WIDTH all | FRAME ...")
	}
	out := os.Args[1]
	ok(os.MkdirAll(out, 0755))
	width, err := strconv.Atoi(os.Args[2])
	ok(err)
	var detail []*a.Scene
	for level = 0; level <= 2; level++ {
		source := kit()
		result, err := source.Build(bp.Options{})
		ok(err)
		detail = append(detail, result.Scene)
		name := fmt.Sprintf("%s/kit-%d", out, level)
		if _, err := os.Stat(name + ".glb"); os.IsNotExist(err) {
			ok(result.WriteGLB(name + ".glb"))
			ok(source.WriteDir(name))
		}
	}
	var work []int
	if os.Args[3] == "all" {
		for n := 0; n < duration; n++ {
			work = append(work, n)
		}
	} else {
		for _, str := range os.Args[3:] {
			n, err := strconv.Atoi(str)
			ok(err)
			work = append(work, n)
		}
	}
	start := time.Now()
	holds := map[int][]int{}
	var order []int
	for _, n := range work {
		if n < 0 || n >= duration {
			panic("frame out of range")
		}
		k := exposure(n)
		if _, found := holds[k]; !found {
			order = append(order, k)
		}
		holds[k] = append(holds[k], n)
	}
	queue := make(chan int)
	var wg sync.WaitGroup
	for worker := 0; worker < 4; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for n := range queue {
				lod := detailAt(n)
				f := stage(detail[lod], lod)
				if n < 211 {
					f.play(max(0., float64(n-12)/24))
				} else {
					f.after(n)
				}
				f.opts.Width = width
				f.opts.Height = width * 9 / 16
				f.opts.Samples = 1
				if width >= 1280 {
					f.opts.Samples = 2
				}
				pose, e := f.scene.Sample(-1, 0, false)
				ok(e)
				im, e := r.Render(&f.scene, pose, f.cam, f.opts)
				ok(e)
				dest, e := os.Create(fmt.Sprintf("%s/%04d.png", out, holds[n][0]))
				ok(e)
				enc := png.Encoder{CompressionLevel: png.BestSpeed}
				ok(enc.Encode(dest, im))
				ok(dest.Close())
				if len(holds[n]) > 1 {
					data, e := os.ReadFile(dest.Name())
					ok(e)
					for _, j := range holds[n][1:] {
						ok(os.WriteFile(fmt.Sprintf("%s/%04d.png", out, j), data, 0644))
					}
				}
				cost := 0
				for _, nd := range f.scene.Nodes {
					if nd.Mesh >= 0 {
						cost += len(f.scene.Meshes[nd.Mesh].Indices) / 3
					}
				}
				fmt.Println(n, cost, f.opts.Style, time.Since(start).Round(time.Millisecond))
			}
		}()
	}
	for _, n := range order {
		queue <- n
	}
	close(queue)
	wg.Wait()
}
