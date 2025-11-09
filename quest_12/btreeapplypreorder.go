package student

func BTreeApplyPreorder(root *TreeNode, f func(...interface{}) (int, error)) {
	if root == nil {
		return
	}

	// 1️⃣ Применяем функцию к текущему узлу (Root)
	f(root.Data)

	// 2️⃣ Обходим левое поддерево
	BTreeApplyPreorder(root.Left, f)

	// 3️⃣ Обходим правое поддерево
	BTreeApplyPreorder(root.Right, f)
}
