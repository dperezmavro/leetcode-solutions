package find_if_path_exists_in_graph

import (
	"container/list"
	"context"
	"sync"
)

type Node struct {
	visited    bool
	Value      int
	Neighbours []int
}

// bi-focal thread-safe version
func validPath(n int, edges [][]int, source int, destination int) bool {

	// some base cases
	if n == 1 {
		return true
	}

	if source == destination {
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
	node_1_found := false
	node_1_writer_id := 1

	node_2 := graph[destination]
	node_2_found := false
	node_2_writer_id := 2

	// this is for the case where there
	// are no edges to these nodes
	if node_1 == nil || node_2 == nil {
		return false
	}

	wg := sync.WaitGroup{}
	mu := sync.Mutex{}
	ctx, cancel := context.WithCancel(context.TODO())
	wg.Add(2)

	nodes_on_path := sync.Map{}

	go func() {
		queue := list.New()
		defer wg.Done()
		defer cancel()

		queue.PushFront(node_1)
		for queue.Len() > 0 {
			select {
			case <-ctx.Done():
				return
			default:

				el := queue.Front()
				if el == nil {
					return
				}
				n := el.Value.(*Node)
				if n.Value == destination {
					node_1_found = true
					return
				}

				if writer_id, loaded := nodes_on_path.LoadOrStore(n.Value, node_1_writer_id); loaded && writer_id == node_2_writer_id {
					node_1_found = true
					return
				}

				// mark node as visited
				mu.Lock()
				n.visited = true
				for _, n_id := range n.Neighbours {
					if !graph[n_id].visited {
						queue.PushBack(graph[n_id])
					}
				}
				mu.Unlock()
				queue.Remove(el)
			}
		}
	}()

	go func() {
		queue := list.New()
		defer wg.Done()
		defer cancel()

		queue.PushFront(node_2)
		for queue.Len() > 0 {
			select {
			case <-ctx.Done():
				return
			default:

				el := queue.Front()
				if el == nil {
					return
				}
				n := el.Value.(*Node)
				if n.Value == source {
					node_2_found = true
					return
				}

				if writer_id, loaded := nodes_on_path.LoadOrStore(n.Value, node_2_writer_id); loaded && writer_id == node_1_writer_id {
					node_2_found = true
					return
				}

				// mark node as visited
				mu.Lock()
				n.visited = true
				for _, n_id := range n.Neighbours {
					if !graph[n_id].visited {
						queue.PushBack(graph[n_id])
					}
				}
				mu.Unlock()
				queue.Remove(el)
			}
		}
	}()

	wg.Wait()

	return node_1_found || node_2_found
}
