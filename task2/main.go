package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

func NewRoom(rows, cols int) [][]bool {
	room := make([][]bool, rows)
	for r := 0; r < rows; r++ {
		room[r] = make([]bool, cols)
	}
	return room
}

func parseSeat(seat string, rows, cols int) (int, int, error) {
	seat = strings.TrimSpace(strings.ToUpper(seat))
	if len(seat) < 2 {
		return 0, 0, fmt.Errorf("invalid seat %q", seat)
	}

	rowChar := seat[0]
	if rowChar < 'A' || rowChar > 'Z' {
		return 0, 0, fmt.Errorf("invalid seat %q", seat)
	}

	col, err := strconv.Atoi(seat[1:])
	if err != nil || col < 1 {
		return 0, 0, fmt.Errorf("invalid seat %q", seat)
	}

	row := int(rowChar - 'A')
	colIdx := col - 1

	if row >= rows || colIdx >= cols {
		return 0, 0, fmt.Errorf("seat %s does not exist", seat)
	}

	return row, colIdx, nil
}

func Reserve(room [][]bool, seat string) error {
	if len(room) == 0 || len(room[0]) == 0 {
		return errors.New("room is empty")
	}

	r, c, err := parseSeat(seat, len(room), len(room[0]))
	if err != nil {
		return err
	}

	if room[r][c] {
		return fmt.Errorf("seat %s is already taken", strings.ToUpper(seat))
	}

	room[r][c] = true
	return nil
}

func FindBlock(room [][]bool, k int) (string, bool) {
	if k <= 0 {
		return "", false
	}

	for r, row := range room {
		run := 0
		for c, taken := range row {
			if !taken {
				run++
				if run == k {
					startCol := c - k + 1
					return fmt.Sprintf("%c%d", 'A'+r, startCol+1), true
				}
			} else {
				run = 0
			}
		}
	}
	return "", false
}

func ReserveBlock(room [][]bool, k int) ([]string, error) {
	start, ok := FindBlock(room, k)
	if !ok {
		return nil, fmt.Errorf("no block of %d free seats", k)
	}

	r, startCol, err := parseSeat(start, len(room), len(room[0]))
	if err != nil {
		return nil, err
	}

	reserved := make([]string, 0, k)
	for i := 0; i < k; i++ {
		c := startCol + i
		room[r][c] = true
		reserved = append(reserved, fmt.Sprintf("%c%d", 'A'+r, c+1))
	}
	return reserved, nil
}

func Render(room [][]bool) string {
	if len(room) == 0 {
		return ""
	}
	cols := len(room[0])

	var sb strings.Builder
	sb.WriteString("  ")
	for c := 1; c <= cols; c++ {
		sb.WriteString(fmt.Sprintf("%2d", c))
	}
	sb.WriteByte('\n')

	for r, row := range room {
		sb.WriteByte(byte('A' + r))
		for _, taken := range row {
			if taken {
				sb.WriteString(" X")
			} else {
				sb.WriteString(" .")
			}
		}
		sb.WriteByte('\n')
	}

	return strings.TrimRight(sb.String(), "\n")
}

func Occupancy(room [][]bool) float64 {
	var total, taken int
	for _, row := range room {
		for _, seat := range row {
			total++
			if seat {
				taken++
			}
		}
	}
	if total == 0 {
		return 0
	}
	return float64(taken) * 100.0 / float64(total)
}

func main() {
	room := NewRoom(4, 8)

	initial := []string{"A3", "A4", "B1", "B2", "B3", "B7", "C5", "D2"}
	for _, s := range initial {
		if err := Reserve(room, s); err != nil {
			fmt.Println("error:", err)
		}
	}

	invalid := []string{"Z1", "A9", "A3", "B"}
	for _, s := range invalid {
		if err := Reserve(room, s); err != nil {
			fmt.Println("error:", err)
		}
	}

	for _, k := range []int{3, 6, 7} {
		block, err := ReserveBlock(room, k)
		if err != nil {
			fmt.Printf("block error: %v\n", err)
		} else {
			fmt.Printf("block of %d: %v\n", k, block)
		}
	}

	fmt.Println(Render(room))
	fmt.Printf("occupancy: %.1f%%\n", Occupancy(room))
}
