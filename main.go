package main

import (
	"log"
	"os"
	"runtime"
	"strconv"
	"sync"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/joho/godotenv"
)

func envInt(key string, def int) int {
	s := os.Getenv(key)
	if s == "" {
		return def
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return v
}

func envFloat(key string, def float64) float64 {
	s := os.Getenv(key)
	if s == "" {
		return def
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return def
	}
	return v
}

func main() {
	_ = godotenv.Load()

	presetName := os.Getenv("PRESET")
	if presetName == "" {
		presetName = "random"
	}

	w := envInt("GRID_WIDTH", 100)
	h := envInt("GRID_HEIGHT", 80)
	cellSize := envInt("CELL_SIZE", 8)
	density := envFloat("RANDOM_DENSITY", 0.35)
	simTPS := envInt("SIM_TPS", 30)

	var front *Grid

	if cfg, ok := presets[presetName]; ok {
		w, h, cellSize = cfg.W, cfg.H, cfg.CellSize
		front = NewGrid(w, h)
		cfg.Setup(front)
	} else {
		front = NewGrid(w, h)
		InitRandom(front, density)
	}

	back := NewGrid(w, h)
	spare := NewGrid(w, h)

	tb := NewTripleBuffer(front, back, spare)

	go simulate(tb, simTPS)

	game := NewGame(tb, w, h, cellSize)

	ebiten.SetWindowTitle("quarter-life")
	ebiten.SetWindowSize(w*cellSize, h*cellSize)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeDisabled)

	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}

func simulate(tb *TripleBuffer, tps int) {
	nWorkers := runtime.NumCPU()
	tickDur := time.Second / time.Duration(tps)

	for {
		start := time.Now()

		read := tb.ReadSource()
		write := tb.Back()

		// Делим строки на полосы — по одной на воркер.
		rowsPerWorker := (read.H + nWorkers - 1) / nWorkers
		var wg sync.WaitGroup
		for i := 0; i < nWorkers; i++ {
			startRow := i * rowsPerWorker
			endRow := startRow + rowsPerWorker
			if endRow > read.H {
				endRow = read.H
			}
			if startRow >= read.H {
				break
			}
			wg.Add(1)
			go func(s, e int) {
				defer wg.Done()
				for y := s; y < e; y++ {
					ProcessRow(y, read, write)
				}
			}(startRow, endRow)
		}
		wg.Wait()

		tb.Publish()

		if elapsed := time.Since(start); elapsed < tickDur {
			time.Sleep(tickDur - elapsed)
		}
	}
}
