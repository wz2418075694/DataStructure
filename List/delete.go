package main

/*
考点1.删除链表中第一个等于X的节点
考点2.删除倒数第N个节点
考点3.删除重复节点
*/

// 要删除一个元素，先要找到他的前一个元素，
//万能删除口诀:p.next = p.next.next

// 1.删除链表中第一个等于X的节点
// 要点:1.会不会用虚拟头 2.会不会找前一个节点 3.会不会写删除那一行
func deleteNode(head *ListNode, id int) *ListNode {

	//设置一个假人，让他放在头节点的前面，防止要删掉的是头结点
	dummy := &ListNode{next: head}
	p := dummy
	//找匹配的值
	for p.next != nil {
		if p.next.id == id {
			//找到，删除
			p.next = p.next.next
			break
		}
		//哨兵前进
		p = p.next
	}
	//返回头节点，此时的头节点是，假人的下一个
	return dummy.next
}

/*2.删除倒数第N个节点，
原理：链表不能往回走，所以他没有办法知道自己现在是倒数第几个，用快慢指针，快指针先走N+1步
然后两个同时走，快指针走到头，慢指针指向的正好是要删除元素的前一个*/

func deleteNodeFromEnd(head *ListNode, n int) *ListNode {

	//创建假人,让假人放在头的前面
	dummy := &ListNode{next: head}
	//设置快慢指针
	fast, slow := dummy, dummy
	//让快指针先走N+1步
	for i := 1; i <= n+1; i++ {
		fast = fast.next
	}
	//两个一起走,直到fast指向nil
	for fast != nil {
		fast = fast.next
		slow = slow.next
	}
	//此时slow指向要删除节点的前一个节点
	slow.next = slow.next.next //删除

	return dummy.next
}

/*考点3.删除重复节点
思路：既然是重复的节点，那么它和它的下一个元素肯定相同，输出后面的，
就让他从头到尾的走一遍，判断这个节点是否和它下一个节点相同，
*/

func deleteDuplicates(head *ListNode) *ListNode {

	//头结点永远不会删除，所以不用虚拟头
	p := head
	//循环条件是这个节点和下一节点都不是空
	for p != nil && p.next != nil {
		if p.id == p.next.id {
			//删除后面的
			p.next = p.next.next
		} else {
			//不重复
			//移动
			p = p.next
		}
	}
	return head
}
