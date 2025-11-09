package student

type NodeL struct {
	Data interface{}
	Next *NodeL
}

type List struct {
	Head *NodeL
	Tail *NodeL
}

func ListPushBack(l *List, data interface{}) {
	if l == nil {
		return
	}

	newNode := &NodeL{Data: data, Next: nil}

	if l.Head == nil {
		l.Head = newNode
		l.Tail = newNode
		return
	}

	if l.Tail == nil {
		cur := l.Head
		for cur.Next != nil {
			cur = cur.Next
		}
		cur.Next = newNode
		l.Tail = newNode
		return
	}

	l.Tail.Next = newNode
	l.Tail = newNode
}
