package student

func BTreeApplyByLevel(root *TreeNode, f func(...interface{}) (int, error)) {
	if root == nil {
		return
	}

	// Создаём очередь (FIFO) для обхода по уровням
	queue := []*TreeNode{root}

	for len(queue) > 0 {
		// Берём первый элемент из очереди
		current := queue[0]
		queue = queue[1:] // удаляем первый элемент

		// Применяем функцию f к данным узла
		f(current.Data)

		// Добавляем левого потомка, если есть
		if current.Left != nil {
			queue = append(queue, current.Left)
		}

		// Добавляем правого потомка, если есть
		if current.Right != nil {
			queue = append(queue, current.Right)
		}
	}
}
