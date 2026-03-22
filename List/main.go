package main

// 定义节点
type ListNode struct {
	id   int
	next *ListNode
}

func main() {
	//1.手动直接创建一个
	head := newList()
	printList(head) // 1->2->3->4->nil

	//2.给你一个数组，按这个数组创建单链表
	arr := []int{1, 2, 3, 4, 5, 6}
	head2 := creatList(arr)
	printList(head2) //1->2->3->4->5->6->nil

	//在头部添加一个
	head2 = insertToHead(head2, 0)
	printList(head2) //0->1->2->3->4->5->6->nil
	head2 = insertToHead(head2, -1)
	printList(head2) //-1->0->1->2->3->4->5->6->nil

	//在尾部添加一个

	head2 = insertToTail(head2, 7)
	printList(head2) //-1->0->1->2->3->4->5->6->7->nil

	//有序链表插入
	arr2 := []int{1, 2, 4, 5, 6, 7} //缺3
	head3 := creatList(arr2)
	printList(head3) //1->2->4->5->6->7->nil
	head3 = insertInSortedList(head3, 3)
	printList(head3) //1->2->3->4->5->6->7->nil

	//删除链表中的指定的第一个元素
	head3 = deleteNode(head3, 6)
	printList(head3) //1->2->3->4->5->7->nil

	deleteNodeFromEnd(head3, 2)
	printList(head3)

	//删除重复元素
	arr3 := []int{1, 1, 2, 3, 3, 4, 4, 5, 6, 7, 7}
	head4 := creatList(arr3)
	printList(head4)
	head4 = deleteDuplicates(head4)
	printList(head4)

}
