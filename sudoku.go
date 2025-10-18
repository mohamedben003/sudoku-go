package main

import (
	"fmt"
	"os"
)

func isValid(board [][]byte, row, col int, ch byte) bool {
	for i := 0; i < 9; i++ {
		if board[row][i] == ch || board[i][col] == ch {
			return false
		}
	}

	startRow, startCol := (row/3)*3, (col/3)*3
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if board[startRow+i][startCol+j] == ch {
				return false
			}
		}
	}
	return true
}

func backtrack(board [][]byte) bool {
	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			if board[i][j] == '.' {
				for ch := byte('1'); ch <= '9'; ch++ {
					if isValid(board, i, j, ch) {
						board[i][j] = ch
						if backtrack(board) {
							return true
						}
						board[i][j] = '.'
					}
				}
				return false
			}
		}
	}
	return true
}

// Convert []string -> [][]byte for easier mutation
func convertToBoard(arg []string) [][]byte {
	board := make([][]byte, 9)
	for i := range arg {
		board[i] = []byte(arg[i])
	}
	return board
}

func printBoard(board [][]byte) {
	for i := 0; i < 9; i++ {
		for _, char := range board[i] {
			fmt.Print(string(char) + " ")
		}
		fmt.Println()
	}
}

func check_validation(arg []string) bool {
	for _, str := range arg {
		for _, digit := range str {
			if !(digit >= '0' && digit <= '9' || digit == '.') {
				return false
			}
		}
	}

	return true
}

func check_row_col(arg []string) bool {
	for _, str := range arg {
		for i := 0; i < len(str)-1; i++ {
			for j := i + 1; j < len(str); j++ {
				if str[i] == str[j] && str[i] != '.' {
					return false
				}
			}
		}
	}
	for col := 0; col < 9; col++ {
		for i := 0; i < 8; i++ {
			for j := i + 1; j < 9; j++ {
				val1 := arg[i][col]
				val2 := arg[j][col]
				if val1 != '.' && val1 == val2 {
					return false
				}
			}
		}
	}
	return true
}

func check3x3(arg []string) bool {
	for boxRow := 0; boxRow < 9; boxRow += 3 {
		for boxCol := 0; boxCol < 9; boxCol += 3 {
			// Compare all pairs in the current 3x3 box
			for i := 0; i < 9; i++ {
				for j := i + 1; j < 9; j++ {
					// Convert i and j into row and col inside the box
					row1 := boxRow + i/3
					col1 := boxCol + i%3
					row2 := boxRow + j/3
					col2 := boxCol + j%3

					val1 := arg[row1][col1]
					val2 := arg[row2][col2]

					if val1 != '.' && val1 == val2 {
						return false
					}
				}
			}
		}
	}
	return true
}

func main() {
	arg := os.Args[1:]
	if len(arg) != 9 {
		fmt.Println("Error")
		return
	}
	if !(check_row_col(arg) && check_validation(arg) && check3x3(arg)) {
		fmt.Println("false")
	}

	board := convertToBoard(arg)
	if backtrack(board) {
		printBoard(board)
	} else {
		fmt.Println("No solution")
	}
}
