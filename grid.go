package main

import "math/rand"

type Grid struct {
	W, H  int
	Cells []uint8
}

func NewGrid(w, h int) *Grid {
	return &Grid{
		W:     w,
		H:     h,
		Cells: make([]uint8, w*h),
	}
}

func (g *Grid) At(x, y int) uint8 {
	return g.Cells[y*g.W+x]
}

func (g *Grid) Set(x, y int, v uint8) {
	g.Cells[y*g.W+x] = v
}

func InitRandom(g *Grid, density float64) {
	for i := range g.Cells {
		if rand.Float64() < density {
			g.Cells[i] = 1
		} else {
			g.Cells[i] = 0
		}
	}
}

// func InitPreset(g *Grid, preset string, density float64) {
// 	switch preset {
// 	case "gosper_gun_eater":
// 		SpawnGosperGunEater(g)
// 	case "random":
// 		InitRandom(g, density)
// 	default:
// 		InitRandom(g, density)
// 	}
// }
