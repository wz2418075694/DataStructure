package main

import "fmt"

//定义一个节点类型

type MyNode struct {
	id   int
	name string
	next *MyNode
}

// 这个函数用于在链表的末尾追加节点
func AddMyNode(head *MyNode, newNode *MyNode) {
	//先找到这个链表的末尾
	//创建辅助节点
	p := head
	for {
		if p.next == nil {
			//将这个节点接到链表的末尾
			p.next = newNode
			break
		}
		//p移动
		p = p.next
	}
}

// 这个函数用于遍历链表
func ListMyNode(head *MyNode) {

	//直接跳过空的头指针,让这个指针直接指向第一个元素
	p := head.next
	if p == nil {
		fmt.Println("这个链表是空的")
		return
	}
	for {

		fmt.Printf("[%d,%s]->", p.id, p.name)
		//判断是否是尾部
		if p.next == nil {
			break
		}
		//移动p指针
		p = p.next
	}
	//fmt.Println("\n遍历结束")
	fmt.Println()

}

// 将指定id的名字进行修改
func UpdateNode(head *MyNode, i int, newname string) {

	//1.创建辅助指针
	p := head.next
	//2.遍历找匹配的id
	for p != nil {
		if p.id == i {
			//找到
			p.name = newname
			fmt.Println("修改成功")
			return
		}
		//移动指针
		p = p.next
	}
	fmt.Println("没有找到！")

}

func main() {
	//创建一个头结点
	head := &MyNode{}
	//创建一个节点
	node1 := &MyNode{
		id:   1,
		name: "王召",
		next: nil,
	}
	node2 := &MyNode{
		id:   2,
		name: "张三",
		next: nil,
	}
	node3 := &MyNode{
		id:   3,
		name: "李四",
		next: nil,
	}
	//在链表末尾增加节点
	AddMyNode(head, node1)
	AddMyNode(head, node2)
	AddMyNode(head, node3)
	//遍历节点
	ListMyNode(head)

	//修改指定id的值
	UpdateNode(head, 2, "陕西")
	ListMyNode(head)
	UpdateNode(head, 4, "陕西")
	ListMyNode(head)
}
