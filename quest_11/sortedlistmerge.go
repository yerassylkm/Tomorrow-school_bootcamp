package student

func SortedListMerge(n1 *NodeI, n2 *NodeI) *NodeI {
	dummy := &NodeI{}
	mergedTail := dummy

	for n1 != nil && n2 != nil {
		if n1.Data < n2.Data {
			mergedTail.Next = n1
			n1 = n1.Next
		} else {
			mergedTail.Next = n2
			n2 = n2.Next
		}
		mergedTail = mergedTail.Next
	}

	if n1 != nil {
		mergedTail.Next = n1
	}

	if n2 != nil {
		mergedTail.Next = n2
	}

	return dummy.Next
}
