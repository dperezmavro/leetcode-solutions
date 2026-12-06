package find_if_path_exists_in_graph

import (
	"container/list"
	"context"
	"sync"
)

type Node struct {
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

	node_2 := graph[destination]
	node_2_found := false

	// this is for the case where there
	// are no edges to these nodes
	if node_1 == nil || node_2 == nil {
		return false
	}

	wg := sync.WaitGroup{}
	ctx, cancel := context.WithCancel(context.TODO())
	wg.Add(2)

	nodes_on_path := sync.Map{}

	// start search from centre 1
	go searchStartingFrom(
		ctx,
		node_1,
		node_2.Value,
		&wg,
		cancel,
		&nodes_on_path,
		graph,
		&node_1_found,
	)

	// start search from centre 2
	go searchStartingFrom(
		ctx,
		node_2,
		node_1.Value,
		&wg,
		cancel,
		&nodes_on_path,
		graph,
		&node_2_found,
	)

	wg.Wait()

	return node_1_found || node_2_found
}

func searchStartingFrom(
	ctx context.Context,
	self *Node,
	destination_id int,
	wg *sync.WaitGroup,
	cancel context.CancelFunc,
	nodes_on_path *sync.Map,
	graph map[int]*Node,
	result *bool,
) {
	queue := list.New()
	visited := make(map[int]bool)
	defer wg.Done()
	defer cancel()

	queue.PushFront(self)
	visited[self.Value] = true

	for queue.Len() > 0 {
		select {
		case <-ctx.Done():
			*result = false
			return
		default:

			el := queue.Front()
			queue.Remove(el)
			n := el.Value.(*Node)
			if n.Value == destination_id {
				*result = true
				return
			}

			if writer_id, loaded := nodes_on_path.LoadOrStore(n.Value, self.Value); loaded && writer_id == destination_id {
				*result = true
				return
			}

			// mark node as visited
			for _, nID := range n.Neighbours {
				if !visited[nID] {
					queue.PushBack(graph[nID])
				}
			}
			queue.Remove(el)
		}
	}

	*result = false
}
