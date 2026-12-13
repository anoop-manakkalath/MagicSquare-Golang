// magic
package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	minOrder = 3
	maxOrder = 101
)

func license() string {
	return `MagicSquare v1.0.0 (20261212)
MagicSquare Copyright(C) 2014 - 2026 Anoop Manakkalath
<anoop.manakkalath@gmail.com>

This program is free software: you can redistribute it and/or modify it
under the terms of the GNU Lesser General Public License version 3 as
published by the Free Software Foundation.
This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.
See the GNU Lesser General Public License for more details.
You should have received a copy of the GNU Lesser General Public License
along with this program. If not, see <http://www.gnu.org/licenses/>.`
}

func initializeMagicSquare(order int) [][]int {
	grid := make([][]int, order)
	for i := range grid {
		grid[i] = make([]int, order)
	}
	return grid
}

func getErrMessage() string {
	return fmt.Sprintf("Please give an order which is a number between %d and %d.", minOrder, maxOrder)
}

func getMagicSum(order int) int {
	return order * (order*order + 1) / 2
}

func createOddMagicSquare(order int) [][]int {
	grid := initializeMagicSquare(order)
	total := order * order
	row, col := 0, order/2
	grid[row][col] = 1

	for num := 2; num <= total; num++ {
		nextRow, nextCol := row-1, col+1
		if nextRow < 0 {
			nextRow = order - 1
		}
		if nextCol >= order {
			nextCol = 0
		}
		if grid[nextRow][nextCol] != 0 {
			row = (row + 1) % order
		} else {
			row, col = nextRow, nextCol
		}
		grid[row][col] = num
	}
	return grid
}

func createDoublyEvenMagicSquare(order int) [][]int {
	grid := initializeMagicSquare(order)
	for i := range order {
		for j := range order {
			invert := ((i%4 == 0 || i%4 == 3) && (j%4 == 1 || j%4 == 2)) ||
				((i%4 == 1 || i%4 == 2) && (j%4 == 0 || j%4 == 3))
			if invert {
				grid[i][j] = (order-i)*order - j
			} else {
				grid[i][j] = i*order + j + 1
			}
		}
	}
	return grid
}

func createSinglyEvenMagicSquare(order int) [][]int {
	grid := initializeMagicSquare(order)
	half := order / 2
	quarter := half / 2
	quarterSquare := half * half
	k := (order - 2) / 4

	fillQuadrant := func(startRow, startCol, startNum int) {
		r, c := 0, half/2
		grid[startRow+r][startCol+c] = startNum
		for n := 1; n < quarterSquare; n++ {
			nr, nc := r-1, c+1
			if nr < 0 {
				nr = half - 1
			}
			if nc >= half {
				nc = 0
			}
			if grid[startRow+nr][startCol+nc] != 0 {
				r = (r + 1) % half
			} else {
				r, c = nr, nc
			}
			grid[startRow+r][startCol+c] = startNum + n
		}
	}

	fillQuadrant(0, 0, 1)
	fillQuadrant(half, half, quarterSquare+1)
	fillQuadrant(0, half, quarterSquare*2+1)
	fillQuadrant(half, 0, quarterSquare*3+1)

	for col := range k {
		for row := range half {
			if col == 0 && row == quarter {
				continue
			}
			grid[row][col], grid[row+half][col] = grid[row+half][col], grid[row][col]
		}
	}

	grid[quarter][quarter], grid[quarter+half][quarter] = grid[quarter+half][quarter], grid[quarter][quarter]

	for col := order - (k - 1); col < order; col++ {
		for row := range half {
			grid[row][col], grid[row+half][col] = grid[row+half][col], grid[row][col]
		}
	}

	return grid
}

func generateMagicSquare(order int) [][]int {
	switch {
	case order%2 == 1:
		return createOddMagicSquare(order)
	case order%4 == 0:
		return createDoublyEvenMagicSquare(order)
	default:
		return createSinglyEvenMagicSquare(order)
	}
}

func formatMagicSquare(grid [][]int) string {
	order := len(grid)
	if order == 0 {
		return ""
	}
	cellWidth := len(strconv.Itoa(order * order))

	var out strings.Builder
	out.Grow(order * order * (cellWidth + 3))

	var numBuf [20]byte
	for _, row := range grid {
		for colIdx, val := range row {
			digits := strconv.AppendInt(numBuf[:0], int64(val), 10)
			if pad := cellWidth - len(digits); pad > 0 {
				for range pad {
					out.WriteByte(' ')
				}
			}
			out.Write(digits)
			if colIdx < len(row)-1 {
				out.WriteString("  ")
			}
		}
		out.WriteByte('\n')
	}
	return out.String()
}

func printMagicSquare(grid [][]int) {
	fmt.Println()
	fmt.Print(formatMagicSquare(grid))
}

func writeMagicSquare(grid [][]int) error {
	order := len(grid)
	pwd, err := os.Getwd()
	if err != nil {
		return err
	}
	filePath := filepath.Join(pwd, strconv.Itoa(order)+".txt")
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	w := bufio.NewWriter(file)
	if _, err := fmt.Fprintf(w, "The %d*%d magic square is:\n\n", order, order); err != nil {
		return err
	}
	if _, err := w.WriteString(formatMagicSquare(grid)); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "\nThe magic sum is: %d\n", getMagicSum(order)); err != nil {
		return err
	}
	return w.Flush()
}

func promptOrder(reader *bufio.Reader) (int, bool) {
	for {
		fmt.Printf("\nEnter order (%d-%d): ", minOrder, maxOrder)
		line, err := reader.ReadString('\n')
		if err != nil {
			return 0, false
		}
		order, err := strconv.Atoi(strings.TrimSpace(line))
		if err != nil || order < minOrder || order > maxOrder {
			fmt.Println(getErrMessage())
			continue
		}
		return order, true
	}
}

func promptYesNo(reader *bufio.Reader, question string) bool {
	for {
		fmt.Print(question)
		line, err := reader.ReadString('\n')
		if err != nil {
			return false
		}
		switch strings.ToLower(strings.TrimSpace(line)) {
		case "y", "yes":
			return true
		case "n", "no", "":
			return false
		default:
			fmt.Println("Please enter 'y' or 'n'.")
		}
	}
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println(license())
	fmt.Println()

	if order, ok := promptOrder(reader); ok {
		grid := generateMagicSquare(order)
		printMagicSquare(grid)
		fmt.Println("\nThe magic sum is:", getMagicSum(order))

		if promptYesNo(reader, "Save magic square to disk? (y/n): ") {
			if err := writeMagicSquare(grid); err != nil {
				fmt.Println("Error saving file:", err)
			} else {
				fmt.Println("The magicsquare has been written to disk")
			}
		}
	}

	fmt.Print("\nHit 'Enter' to continue...")
	_, _ = reader.ReadString('\n')
}
