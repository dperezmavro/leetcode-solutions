package find_center_of_star_graph

import (
	"fmt"
	"testing"
)

func TestSolution(t *testing.T) {
	tests := []struct {
		input [][]int
		want  int
	}{
		{
			input: [][]int{
				{1, 2},
				{2, 3},
				{4, 2},
			},
			want: 2,
		},

		{
			input: [][]int{
				{1, 2},
				{5, 1},
				{1, 3},
				{1, 4},
			},
			want: 1,
		},

		{
			input: [][]int{
				{1, 3},
				{2, 3},
			},
			want: 3,
		},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("%d", tt.input), func(t *testing.T) {
			res := findCenter(tt.input)
			if res != tt.want {
				t.Errorf(
					"failed test for input %+v: wanted %d, got %d",
					tt.input,
					tt.want,
					res,
				)
			}
		})
	}
}
