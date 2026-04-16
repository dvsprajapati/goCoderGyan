package main

import (
	"fmt"
)

// Given an m x n 2D binary grid grid which represents a map of '1's (land) and '0's (water), return the number of islands.
// An island is surrounded by water and is formed by connecting adjacent lands horizontally or vertically. You may assume all four edges of the grid are all surrounded by water.

// 	Input: grid = [
//             ["1","1","1","1","0"],  
//             ["1","1","0","1","0"],
//             ["1","1","0","0","0"],
//             ["0","0","0","0","0"]
//     ]
// Output: 1

// Input: grid = [
//   ["1","1","0","0","0"],  
//   ["1","1","0","0","0"],
//   ["0","0","1","0","0"],
//   ["0","0","0","1","1"]
// ]
// Output: 3


package main

import "fmt"

func numIslands(grid [][]byte) int {
    if len(grid) == 0 || len(grid[0]) == 0 {
        return 0
    }
    
    rows, cols := len(grid), len(grid[0])
    count := 0
    
    // Iterate through each cell in the grid
    for i := 0; i < rows; i++ {
        for j := 0; j < cols; j++ {
            // If we find a '1', we've found a new island
            if grid[i][j] == '1' {
                count++
                // DFS to mark all connected land as visited
                dfs(grid, i, j, rows, cols)
            }
        }
    }
    
    return count
}

func dfs(grid [][]byte, i, j, rows, cols int) {
    // Check boundaries and if current cell is water or already visited
    if i < 0 || i >= rows || j < 0 || j >= cols || grid[i][j] == '0' {
        return
    }
    
    // Mark current cell as visited by setting it to '0'
    grid[i][j] = '0'
    
    // Explore all 4 adjacent directions
    dfs(grid, i+1, j, rows, cols) // down
    dfs(grid, i-1, j, rows, cols) // up
    dfs(grid, i, j+1, rows, cols) // right
    dfs(grid, i, j-1, rows, cols) // left
}

func main() {
    // Test case 1
    grid1 := [][]byte{
        {'1', '1', '1', '1', '0'},
        {'1', '1', '0', '1', '0'},
        {'1', '1', '0', '0', '0'},
        {'0', '0', '0', '0', '0'},
    }
    fmt.Printf("Number of islands in grid1: %d\n", numIslands(grid1)) // Output: 1
    
    // Test case 2
    grid2 := [][]byte{
        {'1', '1', '0', '0', '0'},
        {'1', '1', '0', '0', '0'},
        {'0', '0', '1', '0', '0'},
        {'0', '0', '0', '1', '1'},
    }
    fmt.Printf("Number of islands in grid2: %d\n", numIslands(grid2)) // Output: 3
}