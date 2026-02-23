package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"time"
)

const ROWS = 25
const COLS = 25
const DEAD = '.'
const ALIVE = '▣'

/* The representation of a World */
type World struct {
	grid [][]rune
}

/* Helper function to get the real coordinates (non negative and wrapped) on the grid */
func getRealCoordinates(x,y int) (dx, dy int) {
	if x > COLS {
		x = x % COLS
	}
	if y > ROWS {
		y = y % ROWS
	}
	
	if x < 1 {
		x = COLS + x
	}
	if y < 1 {
		y = ROWS + y
	}
	dx, dy = x, y
	return
}

/* Set the state of the cell at x, y coordinates */
func setCellState(world *World, x,y int, state rune) {
	x, y = getRealCoordinates(x, y)
	world.grid[y-1][x-1] = state
}

/* Get the state of the cell at x, y coordinates */
func getCellState(world *World, x, y int) (state rune) {
	x, y = getRealCoordinates(x, y)
	state = world.grid[y-1][x-1]
	return
}

/* This function returns the number of alive neighbors of a cell at x, y coordinates */
func getNeighborsAlive(world *World, x, y int) (count int) {
	// Top
	for j := x-1; j <= x+1; j++ {
		state := getCellState(world, j, y-1)
		if state == ALIVE {
			count++
		}
	}
	// Bottom
	for j := x-1; j <= x+1; j++ {
		state := getCellState(world, j, y+1)
		if state == ALIVE {
			count++
		}
	}
	// Left
	if getCellState(world, x-1, y) == ALIVE {
		count++
	}
	// Right
	if getCellState(world, x+1, y) == ALIVE {
		count++
	}
	return
}

/* Initialize the World */
func initWorld(world *World) {
	world.grid = make([][]rune, ROWS)
	for y := 0; y < ROWS; y++ {
		world.grid[y] = make([]rune, COLS)
		for x := 0; x < COLS; x++ {
			world.grid[y][x] = DEAD
		} 
	}
}

/* The main logic for world updates */
func updateWorld(old_world *World, new_world *World) {
	for y := 1; y <= ROWS; y++ {
		for x := 1; x <= COLS; x++ {
			n := getNeighborsAlive(old_world, x, y)
			if getCellState(old_world, x, y) == ALIVE {
				if n < 2 {
					setCellState(new_world, x, y, DEAD)
				} else if n > 3 {
					setCellState(new_world, x, y, DEAD)
				}
			} else {
				if n == 3 {
					setCellState(new_world, x, y, ALIVE)
				}
			}
		} 
	}
}

/* Print the World */
func printWorld(world *World) {
	fmt.Print("\033[H\033[2J"); // Try to clear the terminal screen
	if runtime.GOOS == "windows" {
		cmd := exec.Command("cmd", "/c", "cls") //Windows example, its tested 
        cmd.Stdout = os.Stdout
        cmd.Run()
	}
	for y := 0; y < ROWS; y++ {
		for x := 0; x < COLS; x++ {
			fmt.Printf("%s  ", string(world.grid[y][x]))
		}
		fmt.Println()
	}
}

/* This function copies all the cells of the old world in the new one */
func copyWorld(old, new *World) {
	for y := 0; y < ROWS; y++ {
		for x := 0; x < COLS; x++ {
			new.grid[y][x] = old.grid[y][x]
		}
	}
}

func main() {
	var old_world, new_world World

	initWorld(&old_world)
	initWorld(&new_world)

	// Glider
	setCellState(&old_world, 3, 2, ALIVE)
	setCellState(&old_world, 3, 3, ALIVE)
	setCellState(&old_world, 3, 4, ALIVE)
	setCellState(&old_world, 2, 4, ALIVE)
	setCellState(&old_world, 1, 3, ALIVE)

	copyWorld(&old_world, &new_world)
	
	for {
		updateWorld(&old_world, &new_world)
		printWorld(&new_world)
		copyWorld(&new_world, &old_world)
		time.Sleep(100 * time.Millisecond)
	}
}