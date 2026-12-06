package number_of_provinces

import (
	"fmt"
	"testing"
)

func TestFindCircleNum(t *testing.T) {
	tests := []struct {
		input [][]int
		want  int
	}{
		// {
		// 	input: [][]int{
		// 		{1, 1, 0},
		// 		{1, 1, 0},
		// 		{0, 0, 1},
		// 	},
		// 	want: 2,
		// },

		{
			input: [][]int{
				{1, 0, 0, 1},
				{0, 1, 1, 0},
				{0, 1, 1, 1},
				{1, 0, 1, 1},
			},
			want: 1,
		},

		// {
		// 	input: [][]int{
		// 		{1, 0, 0},
		// 		{0, 1, 0},
		// 		{0, 0, 1},
		// 	},
		// 	want: 3,
		// },
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%+v", tt.input), func(t *testing.T) {
			res := findCircleNum(tt.input)
			if tt.want != res {
				t.Errorf("wanted %d, got %d\n", tt.want, res)
			}
		})
	}
}

func TestFindNeighbours(t *testing.T) {

	c0 := &City{
		ID: 0,
	}

	c1 := &City{
		ID: 1,
	}

	c2 := &City{
		ID: 2,
	}

	c0.Neighbours = []*City{c1}
	c1.Neighbours = []*City{c0}

	want := map[int]*City{
		0: c0,
		1: c1,
	}

	cities := map[int]*City{
		0: c0,
		1: c1,
		2: c2,
	}

	res := crawl_province(cities[0])
	if len(want) != len(res) {
		t.Errorf("wrong number of results: %+v %+v", want, res)
	}

	for id, c := range want {
		cc, ok := res[id]
		if !ok {
			t.Errorf("city %d: %+v not found in res", id, c)
		}

		if c != cc {
			t.Errorf("cities are different %+v %+v", c, cc)
		}
	}
}
