package main

func ProcessRow(y int, read, write *Grid) {
	w, h := read.W, read.H

	yUp := y - 1
	if yUp < 0 {
		yUp = h - 1
	}
	yDown := y + 1
	if yDown >= h {
		yDown = 0
	}

	rowUp := yUp * w
	rowMid := y * w
	rowDown := yDown * w

	for x := 0; x < w; x++ {
		xLeft := x - 1
		if xLeft < 0 {
			xLeft = w - 1
		}
		xRight := x + 1
		if xRight >= w {
			xRight = 0
		}

		n := int(read.Cells[rowUp+xLeft]) +
			int(read.Cells[rowUp+x]) +
			int(read.Cells[rowUp+xRight]) +
			int(read.Cells[rowMid+xLeft]) +
			int(read.Cells[rowMid+xRight]) +
			int(read.Cells[rowDown+xLeft]) +
			int(read.Cells[rowDown+x]) +
			int(read.Cells[rowDown+xRight])

		alive := read.Cells[rowMid+x] == 1
		var next uint8
		if alive && (n == 2 || n == 3) {
			next = 1
		} else if !alive && n == 3 {
			next = 1
		}
		write.Cells[rowMid+x] = next
	}
}
