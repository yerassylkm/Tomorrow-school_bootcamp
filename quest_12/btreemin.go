package student

func BTreeMin(root *TreeNode) *TreeNode {
	if root == nil {
		return nil
	}

	// В бинарном дереве поиска минимальный элемент — самый левый узел
	current := root
	for current.Left != nil {
		current = current.Left
	}
	return current
}
