package student

type NodeL struct {
	Data interface{}
	Next *NodeL
}

type List struct {
	Head *NodeL
	Tail *NodeL
}

func ListReverse(l *List) {
	if l.Head == nil || l.Head.Next == nil {
		return
	}

	var prev *NodeL = nil
	current := l.Head
	l.Tail = l.Head // старая голова станет хвостом

	for current != nil {
		next := current.Next // сохраняем ссылку на следующий элемент
		current.Next = prev  // переворачиваем направление связи
		prev = current       // двигаем prev на текущий элемент
		current = next       // двигаемся дальше по списку
	}

	l.Head = prev // последним prev станет новая голова
}
