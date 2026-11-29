package main

import (
	"math/rand"
	"unicode"
)

type PresetConfig struct {
	W, H     int
	CellSize int
	Setup    func(g *Grid)
}

// LifeWiki
const (
	gosperGunRLE = "24bo$22bobo$12b2o6b2o12b2o$11bo3bo4b2o12b2o$2o8bo5bo3b2o$2o8bo3bob2o4bobo$10bo5bo7bo$11bo3bo$12b2o!"
	eater1RLE    = "2o$obo$2bo$2b2o!"

	spaceRakeRLE = "11b2o5b4o$9b2ob2o3bo3bo$9b4o8bo$10b2o5bo2bo2$8bo$7b2o8b2o$6bo9bo2bo$7b5o4bo2bo$8b4o3b2ob2o$11bo4b2o4$18b4o$o2bo13bo3bo$4bo16bo$o3bo12bo2bo$b4o!"

	pufferRLE = "18bo$b3o8bo5bo$o3bo6bo7bo$b2o9b4o2b2o$3b2ob2o9b3o$5b2o11bobo$19bo7b2o$19bo7b2o11$7b2o$7b2o7$15b2o$15b2o!"

	beehiveRLE = "b2o$o2bo$b2o!"
	pondRLE    = "b2o$o2bo$o2bo$b2o!"
	loafRLE    = "b2o$o2bo$bobo$2bo!"
)

func placeRLE(g *Grid, rle string, offsetX, offsetY int, mirrorX, mirrorY bool) {

	type point struct{ x, y int }
	var pts []point
	x, y, count, maxX, maxY := 0, 0, 0, 0, 0

	for _, ch := range rle {
		if unicode.IsDigit(ch) {
			count = count*10 + int(ch-'0')
			continue
		}
		if count == 0 {
			count = 1
		}
		switch ch {
		case 'b':
			x += count
		case 'o':
			for i := 0; i < count; i++ {
				pts = append(pts, point{x, y})
				if x > maxX {
					maxX = x
				}
				if y > maxY {
					maxY = y
				}
				x++
			}
		case '$':
			y += count
			x = 0
		case '!':
			goto done
		}
		count = 0
	}
done:
	for _, p := range pts {
		px, py := p.x, p.y
		if mirrorX {
			px = maxX - px
		}
		if mirrorY {
			py = maxY - py
		}
		gx, gy := offsetX+px, offsetY+py
		if gx >= 0 && gx < g.W && gy >= 0 && gy < g.H {
			g.Set(gx, gy, 1)
		}
	}
}

var presets = map[string]PresetConfig{
	"gosper_gun_eater": {
		W:        60,
		H:        45,
		CellSize: 10,
		Setup: func(g *Grid) {
			placeRLE(g, gosperGunRLE, 4, 4, false, false)
			placeRLE(g, eater1RLE, 42, 28, false, false)
		},
	},
	"space_rake": {
		W:        170,
		H:        75,
		CellSize: 6,
		Setup: func(g *Grid) {
			placeRLE(g, spaceRakeRLE, 4, 48, false, false)

			for x := 35; x < 155; x += 18 {
				placeRLE(g, beehiveRLE, x, 8, false, false)
				placeRLE(g, pondRLE, x+7, 15, false, false)
				placeRLE(g, loafRLE, x+2, 23, false, false)
			}
		},
	},
	"puffer": { // ???????
		W:        160,
		H:        130,
		CellSize: 5,
		Setup: func(g *Grid) {
			placeRLE(g, pufferRLE, 120, 95, false, false)
		},
	},
	"chaos_crossfire": {
		W:        120,
		H:        100,
		CellSize: 7,
		Setup: func(g *Grid) {
			// randomized crossfire
			placeRLE(g, gosperGunRLE, 3+rand.Intn(4), 3+rand.Intn(4), false, false)
			placeRLE(g, gosperGunRLE, 78+rand.Intn(4), 3+rand.Intn(4), true, false)
			placeRLE(g, gosperGunRLE, 3+rand.Intn(4), 85+rand.Intn(4), false, true)
			placeRLE(g, gosperGunRLE, 78+rand.Intn(4), 85+rand.Intn(4), true, true)

			// garbage in the center
			targets := []string{beehiveRLE, pondRLE, loafRLE}
			for i := 0; i < 4; i++ {
				t := targets[rand.Intn(len(targets))]
				placeRLE(g, t, 45+rand.Intn(30), 38+rand.Intn(24), false, false)
			}
		},
	},
}
