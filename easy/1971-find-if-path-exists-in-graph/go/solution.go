package find_if_path_exists_in_graph

import "container/list"

type Node struct {
	visited    bool
	Value      int
	Neighbours []int
}

func validPath(n int, edges [][]int, source int, destination int) bool {

	if n == 1 {
		return true
	}

	graph := make(map[int]*Node)

	// make the graph
	for _, e := range edges {
		n1 := e[0]
		n2 := e[1]

		node_1 := graph[n1]
		if node_1 == nil {
			node_1 = &Node{
				Value: n1,
			}
			graph[n1] = node_1
		}

		graph[n1].Neighbours = append(graph[n1].Neighbours, n2)

		node_2 := graph[n2]
		if node_2 == nil {
			node_2 = &Node{
				Value: n2,
			}
			graph[n2] = node_2
		}

		graph[n2].Neighbours = append(graph[n2].Neighbours, n1)
	}

	// search the graph
	node_1 := graph[source]
	// node_2 := graph[destination]

	queue := list.New()

	queue.PushFront(node_1)
	for queue.Len() > 0 {
		el := queue.Front()
		n := el.Value.(*Node)
		if n.Value == destination {
			return true
		}

		// mark node as visited
		n.visited = true
		for _, n_id := range n.Neighbours {
			if !graph[n_id].visited {
				queue.PushBack(graph[n_id])
			}
		}
		queue.Remove(el)
	}

	return false
}
