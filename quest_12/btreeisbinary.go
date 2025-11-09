package student

func BTreeIsBinary(root *TreeNode) bool {
	return isBST(root, "", "")
}

// Вспомогательная рекурсивная функция
// min и max — это границы допустимых значений для текущего узла
func isBST(node *TreeNode, min string, max string) bool {
	if node == nil {
		return true
	}

	// Проверяем, что значение узла в пределах допустимых границ
	if (min != "" && node.Data <= min) || (max != "" && node.Data >= max) {
		return false
	}

	// Проверяем левое и правое поддерево
	return isBST(node.Left, min, node.Data) && isBST(node.Right, node.Data, max)
}
