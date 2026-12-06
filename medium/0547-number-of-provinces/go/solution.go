package number_of_provinces

import (
	"container/list"
)

type City struct {
	ID         int
	Neighbours []*City
}

func findCircleNum(isConnected [][]int) int {

	// build the graph
	cities_map := make(map[int]*City, len(isConnected))
	cities_list := list.New()

	for i := range len(isConnected) {
		c := &City{
			ID: i,
		}
		cities_map[i] = c
		cities_list.PushBack(c)
	}

	for i, connections := range isConnected {
		for j, conn := range connections {
			if conn == 1 {
				cities_map[i].Neighbours = append(cities_map[i].Neighbours, cities_map[j])
			}
		}
	}

	// traverse
	provinceCount := 0

	for cities_list.Len() > 0 {
		provinceCount += 1
		el := cities_list.Front()
		curr_city := el.Value.(*City)

		province := crawl_province(curr_city)
		for ee := cities_list.Front(); ee != nil; {
			next := ee.Next()
			neighbour := ee.Value.(*City)
			if _, ok := province[neighbour.ID]; ok {
				delete(cities_map, neighbour.ID)
				cities_list.Remove(ee)
			}
			ee = next
		}
	}

	return provinceCount
}

func crawl_province(c *City) map[int]*City {
	visited_neighbours := map[int]*City{
		c.ID: c,
	}
	to_visit := list.New()
	to_visit.PushBack(c)

	for to_visit.Len() > 0 {
		el := to_visit.Front()
		cc := el.Value.(*City)
		to_visit.Remove(el)

		visited_neighbours[cc.ID] = cc
		for _, n := range cc.Neighbours {
			if _, ok := visited_neighbours[n.ID]; !ok {
				to_visit.PushBack(n)
			}
		}
	}

	return visited_neighbours
}
