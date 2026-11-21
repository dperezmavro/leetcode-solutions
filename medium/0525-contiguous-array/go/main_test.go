package contiguous_array

import (
	"fmt"
	"reflect"
	"testing"
)

func TestFindAnagrams(t *testing.T) {
	tests := []struct {
		in   []int
		want int
	}{
		{
			in:   []int{0, 1},
			want: 2,
		},
		{
			in:   []int{0, 1, 0},
			want: 2,
		},
		{
			in:   []int{0, 1, 1, 1, 1, 1, 0, 0, 0},
			want: 6,
		},
		{
			in:   []int{0, 1, 0, 1, 0, 1},
			want: 6,
		},
		{
			in:   []int{1},
			want: 0,
		},

		{
			in:   []int{0, 0, 1, 0, 0},
			want: 2,
		},

		{
			in:   []int{0, 0, 1, 0, 1},
			want: 4,
		},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("%+v", tt.in), func(t *testing.T) {
			out := findMaxLength(tt.in)
			if !reflect.DeepEqual(out, tt.want) {
				t.Errorf("failed for %+v: wanted %d, got %d", tt.in, tt.want, out)
			}
		})
	}
}
