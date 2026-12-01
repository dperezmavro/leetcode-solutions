package solution

import (
	"fmt"
	"testing"
)

func TestGroupAnagrams(t *testing.T) {
	tests := []struct {
		in   []string
		want [][]string
	}{
		{
			in: []string{
				"eat", "tea", "tan", "ate", "nat", "bat",
			},
			want: [][]string{
				{"bat"},
				{"nat", "tan"},
				{"ate", "eat", "tea"},
			},
		},

		{
			in: []string{
				"",
			},
			want: [][]string{
				{""},
			},
		},

		{
			in: []string{
				"a",
			},
			want: [][]string{
				{"a"},
			},
		},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%+v", tt.in), func(t *testing.T) {
			res := groupAnagrams(tt.in)

			if len(res) != len(tt.want) {
				t.Errorf("mismatch: %d - %d", len(tt.want), len(res))
			}
		})
	}
}
