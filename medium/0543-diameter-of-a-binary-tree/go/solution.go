package diameter_of_binary_tree

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func diameterOfBinaryTree(root *TreeNode) int {
	var global_max = 0
	var res = maxDepth(root, &global_max)
	global_max = max(global_max, res)

	return global_max
}

func maxDepth(n *TreeNode, global_max *int) int {

	if n == nil {
		return 0
	}

	var depthL = 0
	if n.Left != nil {
		depthL = 1 + maxDepth(n.Left, global_max)
	}

	var depthR = 0
	if n.Right != nil {
		depthR = 1 + maxDepth(n.Right, global_max)
	}

	*global_max = max(*global_max, depthL+depthR)

	return max(depthL, depthR)
}
