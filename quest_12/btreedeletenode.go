package student

func BTreeDeleteNode(root, node *TreeNode) *TreeNode {
	if node == nil {
		return root
	}

	// 1️⃣ Если у узла нет левого поддерева
	if node.Left == nil {
		root = BTreeTransplant(root, node, node.Right)

		// 2️⃣ Если у узла нет правого поддерева
	} else if node.Right == nil {
		root = BTreeTransplant(root, node, node.Left)

		// 3️⃣ Если есть оба поддерева
	} else {
		// Находим минимум в правом поддереве (следующий по порядку)
		min := BTreeMin(node.Right)

		// Если этот минимум не является прямым потомком node
		if min.Parent != node {
			// Заменяем минимум его правым поддеревом
			root = BTreeTransplant(root, min, min.Right)
			// Перемещаем правое поддерево node под минимум
			min.Right = node.Right
			min.Right.Parent = min
		}

		// Заменяем node найденным минимумом
		root = BTreeTransplant(root, node, min)
		min.Left = node.Left
		min.Left.Parent = min
	}

	return root
}
