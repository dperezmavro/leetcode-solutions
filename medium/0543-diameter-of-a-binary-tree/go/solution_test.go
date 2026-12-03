package diameter_of_binary_tree

import (
	"fmt"
	"log"
	"testing"
)

func TestDiameterOfBinaryTree(t *testing.T) {
	tests := []struct {
		in   func() *TreeNode
		want int
	}{
		{
			in: func() *TreeNode {
				return &TreeNode{Val: 1}
			},
			want: 0,
		},
		{
			in: func() *TreeNode {
				root := &TreeNode{
					Val:  1,
					Left: &TreeNode{Val: 2},
				}
				return root
			},
			want: 1,
		},
		{
			in: func() *TreeNode {
				root := &TreeNode{
					Val: 1,
					Left: &TreeNode{
						Val:   2,
						Left:  &TreeNode{Val: 4},
						Right: &TreeNode{Val: 5},
					},
					Right: &TreeNode{
						Val: 3,
					},
				}

				return root
			},
			want: 3,
		},
		{
			in: func() *TreeNode {
				root := &TreeNode{
					Val: 1,
					Left: &TreeNode{
						Val:   2,
						Left:  &TreeNode{Val: 4},
						Right: &TreeNode{Val: 5},
					},
					Right: &TreeNode{
						Val:   3,
						Left:  &TreeNode{Val: 6},
						Right: &TreeNode{Val: 7},
					},
				}

				return root
			},

			want: 4,
		},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%+v", tt.in()), func(t *testing.T) {
			res := diameterOfBinaryTree(tt.in())
			log.Printf("--- %+v is %d\n", tt.in(), tt.want)

			if tt.want != res {
				t.Errorf("mismatch: %d - %d", tt.want, res)
			}
		})
	}
}
