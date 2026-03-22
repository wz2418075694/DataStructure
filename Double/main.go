package main

import "fmt"

// 定义一个节点
type Node struct {
	id    int
	next  *Node
	prior *Node
}

// 定义一个链表,头是空的
type DoubleList struct {
	head *Node
}

// 创建一个一个链表
func NweList() *DoubleList {

	return &DoubleList{}
}

// 绑定遍历方法
func (list *DoubleList) print() {

	p := list.head
	for p != nil {

		fmt.Printf("%d->", p.id)
		//移动哨兵
		p = p.next
	}
	fmt.Println("nil")
}

// 绑定增加节点方法
func (list *DoubleList) insertToTail(val int) {

	//创建这个节点
	nweNode := &Node{id: val}
	//判断链表的头是否是空的,如果是空，将这个值复制给头
	if list.head == nil {
		list.head = nweNode
		return
	}
	//不是空，找到这个元素的最后一个节点
	p := list.head //设置哨兵
	for p.next != nil {
		//移动哨兵
		p = p.next
	}
	//找到最后一个节点，加到尾部,双向拉手
	p.next = nweNode
	nweNode.prior = p
}

// 绑定删除节点方法，删除链表中第一个等于X的值
func (list *DoubleList) delete(val int) {

	//判断链表是否是空
	if list.head == nil {
		return
	}
	//创建标兵
	p := list.head
	//找匹配的元素
	for p != nil && p.id != val {
		//没有找到，哨兵移动
		p = p.next
	}
	//p=nil(没有找到),或者找到找到这个值
	if p == nil {
		return
	}
	//我前面的人拉我后面的人
	if p.prior == nil { //删除的是第一个结点，将头结点改成后面的节点,p指向头结点
		list.head = p.next
	} else {
		//删除的不是第一个节点
		p.prior.next = p.next
	}
	//我后面的人拉我前面的人
	if p.next != nil { //防止是最后一个元素
		p.next.prior = p.prior
	}

}

func main() {
	//创建链表一个空链表
	list := NweList()
	list.insertToTail(10)
	list.insertToTail(20)
	list.insertToTail(30)
	//遍历
	list.print()
}
