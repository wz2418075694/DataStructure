package main

import "fmt"

// 传入一个数组，根据数组创建单链表,返回头结点
func creatList(arr []int) *ListNode {

	//1.判断数组是否为空
	if len(arr) <= 0 {
		fmt.Println("这个数组是空")
		return nil
	}

	//2.创建头结点
	head := &ListNode{id: arr[0]}

	//3.辅助指针，帮我串结点
	p := head
	//4.从第二个节点开始，循环创建
	for i := 1; i < len(arr); i++ {
		//创建节点,接在后面
		p.next = &ListNode{id: arr[i]}
		//移动p
		p = p.next
	}
	//5.返回头
	return head

}

// 手动直接创建一个链表
func newList() *ListNode {
	//1.直接创建一个链表
	node1 := &ListNode{id: 1}
	node2 := &ListNode{id: 2}
	node3 := &ListNode{id: 3}
	node4 := &ListNode{id: 4}
	node1.next = node2
	node2.next = node3
	node3.next = node4
	return node1

}
