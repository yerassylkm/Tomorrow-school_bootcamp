package student

func BTreeMax(root *TreeNode) *TreeNode {
	if root == nil {
		return nil
	}

	// В бинарном дереве поиска максимальный элемент — самый правый узел
	current := root
	for current.Right != nil {
		current = current.Right
	}
	return current
}
