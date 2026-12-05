package find_if_path_exists_in_graph

import (
	"fmt"
	"testing"
)

func TestSolution(t *testing.T) {
	type Test struct {
		n           int
		edges       [][]int
		source      int
		destination int
	}
	tests := []struct {
		input Test
		want  bool
	}{
		{
			input: Test{
				n: 3,
				edges: [][]int{
					{0, 1},
					{1, 2},
					{2, 0},
				},
				source:      0,
				destination: 2,
			},
			want: true,
		},
		{
			input: Test{
				n: 6,
				edges: [][]int{
					{0, 1},
					{0, 2},
					{3, 5},
					{5, 4},
					{4, 3},
				},
				source:      0,
				destination: 5,
			},
			want: false,
		},
		{
			input: Test{
				n:           1,
				edges:       [][]int{},
				source:      0,
				destination: 0,
			},
			want: true,
		},
		// {
		// 	input: Test{
		// 		n:           20_000,
		// 		edges:       [][]int{},
		// 		source:      0,
		// 		destination: 19_999,
		// 	},
		// 	want: true,
		// },
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("%+v", tt.input), func(t *testing.T) {
			res := validPath(tt.input.n, tt.input.edges, tt.input.source, tt.input.destination)
			if res != tt.want {
				t.Errorf(
					"failed test for input %+v: wanted %t, got %t",
					tt.input,
					tt.want,
					res,
				)
			}
		})
	}
}
