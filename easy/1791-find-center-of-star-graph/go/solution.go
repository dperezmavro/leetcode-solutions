package find_center_of_star_graph

func findCenter(edges [][]int) int {
	centerID := 0
	edge_counts := make(map[int]int, len(edges))

	for _, e := range edges {
		edge_counts[e[0]] += 1
		edge_counts[e[1]] += 1

		if edge_counts[e[0]] == len(edges) {
			centerID = e[0]
			break
		}

		if edge_counts[e[1]] == len(edges) {
			centerID = e[1]
			break
		}
	}

	return centerID
}
