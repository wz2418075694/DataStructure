package main

// 在头部添加
func insertToHead(head *ListNode, id int) *ListNode {

	//1.创建节点
	newNode := &ListNode{id: id}

	//2.插入头部
	newNode.next = head

	//3.返回新的头部
	return newNode
}

// 在尾部添加一个节点
func insertToTail(head *ListNode, id int) *ListNode {

	//1.创建一个节点
	newNode := &ListNode{id: id}
	p := head
	//判断是否是空链表
	if head == nil {
		return newNode
	}

	//2.找这个链表的最后一个节点
	for p.next != nil {
		//如果不是最后一个节点，就移动
		p = p.next

	}
	//p此时指向最后一个节点
	p.next = newNode
	//4.返回头部
	return head
}

// 有序链表插入(小>大)
func insertInSortedList(head *ListNode, id int) *ListNode {

	//创建节点
	newNode := &ListNode{id: id}

	//判断这个链表是否是空链表或者比头结点还小
	if head == nil || newNode.id < head.id {
		newNode.next = head
		return newNode
	}

	p := head
	//找这个节点的位置插入，小于某个节点的的前一个节点
	//下个节点中的数据域比我小，我就往后走
	for p.next != nil && p.next.id < newNode.id {
		p = p.next

	}
	//插入，代码顺序不能反
	//让这个新节点中的指针域放原来指向下一个节点的指针(p.next),然后让p指向的节点的指针域放指向新节点的指针
	newNode.next = p.next
	p.next = newNode

	//返回头结点
	return head

}
