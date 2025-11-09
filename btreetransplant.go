package student

func BTreeTransplant(root, node, rplc *TreeNode) *TreeNode {
	if node == nil {
		return root
	}

	// Если node — это корень, просто заменяем корень
	if node.Parent == nil {
		root = rplc
	} else if node == node.Parent.Left {
		// Если node — левый ребёнок
		node.Parent.Left = rplc
	} else {
		// Если node — правый ребёнок
		node.Parent.Right = rplc
	}

	// Если rplc не nil, обновляем ссылку на родителя
	if rplc != nil {
		rplc.Parent = node.Parent
	}

	return root
}
