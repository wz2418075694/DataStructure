package main

import "fmt"

// 遍历单链表
func printList(head *ListNode) {

	p := head
	for p != nil {
		fmt.Printf("%d->", p.id)
		p = p.next
	}
	fmt.Println("nil")
}
