package main

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Game struct {
	TB       *TripleBuffer
	W, H     int
	CellSize int
	PixelBuf []byte
	CellImg  *ebiten.Image
	Front    *Grid
}

func NewGame(tb *TripleBuffer, w, h, cellSize int) *Game {
	return &Game{
		TB:       tb,
		W:        w,
		H:        h,
		CellSize: cellSize,
		PixelBuf: make([]byte, w*h*4),
		CellImg:  ebiten.NewImage(w, h),
	}
}

func (g *Game) Update() error { return nil }

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return g.W * g.CellSize, g.H * g.CellSize
}

func (g *Game) Draw(screen *ebiten.Image) {
	g.Front = g.TB.Acquire()

	for i, c := range g.Front.Cells {
		base := i * 4
		if c == 1 {
			g.PixelBuf[base] = 255
			g.PixelBuf[base+1] = 255
			g.PixelBuf[base+2] = 255
		} else {
			g.PixelBuf[base] = 0
			g.PixelBuf[base+1] = 0
			g.PixelBuf[base+2] = 0
		}
		g.PixelBuf[base+3] = 255
	}
	g.CellImg.WritePixels(g.PixelBuf)

	screen.Fill(color.Black)

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(float64(g.CellSize), float64(g.CellSize))
	screen.DrawImage(g.CellImg, op)

	gridColor := color.RGBA{50, 50, 50, 255}
	w := float32(g.W * g.CellSize)
	h := float32(g.H * g.CellSize)
	for x := 0; x <= g.W; x++ {
		px := float32(x * g.CellSize)
		vector.FillRect(screen, px, 0, 1, h, gridColor, false)
	}
	for y := 0; y <= g.H; y++ {
		py := float32(y * g.CellSize)
		vector.FillRect(screen, 0, py, w, 1, gridColor, false)
	}
}
