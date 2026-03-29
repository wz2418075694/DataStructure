package main

//双指针法
//原理：让两个指针分别指向两个链表的头部，当其中一个指针走到尾部的时候，将另外一个链表的头赋值给它，
//直到两个指针相遇，此时返回的节点要么是相遇节点，要么是nil
//最多走m+n次,所以时间复杂度是O(m+n)

type Node struct {
	Id   int
	Next *Node
}

func getIntersectionNode(headA, headB *Node) *Node {

	//先判断两个链表是否是空，一个有空都不能相交
	if headA == nil || headB == nil {
		return nil
	}

	//设置哨兵
	pA := headA
	pB := headB

	//循环终止条件，两个指针相遇
	for pA != pB {
		//如果走到尾部,就让从另外一条链表的头继续走,否则让哨兵往后走
		if pA == nil {
			pA = headB
		} else {
			pA = pA.Next
		}

		if pB == nil {
			pB = headA
		} else {
			pB = pB.Next
		}
	}
	//返回的要么是空，要么是第一个交点
	return pA
}
