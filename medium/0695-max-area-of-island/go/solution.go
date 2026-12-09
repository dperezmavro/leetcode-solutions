package max_area_of_island

import (
	"container/list"
)

type Point struct {
	x, y int
}

func maxAreaOfIsland(grid [][]int) int {
	ones := map[Point]bool{}

	for y, row := range grid {
		for x, num := range row {
			if num == 1 {
				ones[Point{
					x: x, y: y,
				}] = false
			}
		}
	}

	maxSize := 0

	for p, hasBeenVisited := range ones {
		if !hasBeenVisited {
			areaSize := exploreArea(p, ones, grid)
			maxSize = max(maxSize, areaSize)
		}
	}

	return maxSize
}

func exploreArea(startingPoint Point, visited map[Point]bool, grid [][]int) int {
	count := 1
	remaining := list.New()
	remaining.PushFront(startingPoint)
	for remaining.Len() > 0 {
		el := remaining.Front()
		pp := el.Value.(Point)
		visited[pp] = true
		remaining.Remove(el)
		neighbours := getNeighourCandidates(pp, grid)
		for _, n := range neighbours {
			if hasBeenVisited := visited[n]; !hasBeenVisited {
				count++
				visited[n] = true
				remaining.PushBack(n)
			}
		}
	}

	return count
}

func getNeighourCandidates(p Point, grid [][]int) []Point {
	neighours := []Point{}

	hasTop := p.y > 0
	hasBottom := p.y < len(grid)-1
	hasLeft := p.x > 0
	hasRight := p.x < len(grid[0])-1

	if hasTop && grid[p.y-1][p.x] == 1 {
		neighours = append(neighours, Point{p.x, p.y - 1})
	}

	if hasBottom && grid[p.y+1][p.x] == 1 {
		neighours = append(neighours, Point{p.x, p.y + 1})
	}

	if hasLeft && grid[p.y][p.x-1] == 1 {
		neighours = append(neighours, Point{p.x - 1, p.y})
	}

	if hasRight && grid[p.y][p.x+1] == 1 {
		neighours = append(neighours, Point{p.x + 1, p.y})
	}

	return neighours
}
