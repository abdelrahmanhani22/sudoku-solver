package main

import (
	"fmt"
	"os"
)

const size = 9

func main() {
	board, ok := parseInput(os.Args[1:])
	if !ok || !solveSudoku(&board) {
		fmt.Println("Error")
		return
	}
	printBoard(board)
}

func printBoard(board [9][9]int) {
	for i := 0; i < size; i++ {
		for j := 0; j < size; j++ {
			fmt.Print(board[i][j])
			if j != size-1 {
				fmt.Print(" ")
			}
		}
		fmt.Print("\n")
	}
}

func isValid(board [9][9]int, row, col, val int) bool {
	for i := 0; i < size; i++ {
		if board[row][i] == val || board[i][col] == val {
			return false
		}
	}
	startRow := (row / 3) * 3
	startCol := (col / 3) * 3
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if board[startRow+i][startCol+j] == val {
				return false
			}
		}
	}
	return true
}

func solveSudoku(board *[9][9]int) bool {
	for row := 0; row < size; row++ {
		for col := 0; col < size; col++ {
			if board[row][col] == 0 {
				for val := 1; val <= 9; val++ {
					if isValid(*board, row, col, val) {
						board[row][col] = val
						if solveSudoku(board) {
							return true
						}
						board[row][col] = 0
					}
				}
				return false
			}
		}
	}
	return true
}

func parseInput(args []string) ([9][9]int, bool) {
	var board [9][9]int
	if len(args) != 9 {
		return board, false
	}
	for i := 0; i < 9; i++ {
		if len(args[i]) != 9 {
			return board, false
		}
		for j := 0; j < 9; j++ {
			char := args[i][j]
			if char == '.' {
				board[i][j] = 0
			} else if char >= '1' && char <= '9' {
				num := int(char - '0')
				if !isValid(board, i, j, num) {
					return board, false
				}
				board[i][j] = num
			} else {
				return board, false
			}
		}
	}
	return board, true
}
