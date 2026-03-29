package main

import "fmt"

//判断链表是否有环使用快慢指针法，慢的走一步，快的走两步，
//如果相遇了就证明有环，走到相遇点后，让慢的返到头，快的留在原地，
//然后两个同时一步一步走，当再次相遇的时候就是入口节点

type Node struct {
	Id   int
	Next *Node
}

// detect:检测 Cycle:循环
func detectCycle(head *Node) *Node {

	//创建快慢指针
	fast, slow := head, head
	//循环终止条件，要么
	for fast != nil && fast.Next != nil {
		//慢的走一步，快的走两步
		slow = slow.Next
		fast = fast.Next.Next
		//if 两个指针相等，走到相遇节点，证明有环
		if fast == slow {
			//将慢的放到头，从新走
			slow = head
			for fast != slow {
				slow = slow.Next
				fast = fast.Next
			}
			//返回入环节点
			return fast
		}
	}
	//链表走完了,到末尾，证明无环
	return nil
}

func main() {
	//创建一个有环节点
	node1 := &Node{Id: 1}
	node2 := &Node{Id: 2}
	node3 := &Node{Id: 3}
	node4 := &Node{Id: 4}
	//链接
	node1.Next = node2
	node2.Next = node3
	node3.Next = node4
	node4.Next = node2
	//调用函数测试一下
	nodeTest := detectCycle(node1)
	if nodeTest != nil {
		fmt.Println("链表1有环，入环节点是：", *nodeTest)
	} else {
		fmt.Println("链表1无环")
	}

	//创建一个无环的测试一下
	node5 := &Node{Id: 1}
	node6 := &Node{Id: 2}
	node7 := &Node{Id: 3}
	node8 := &Node{Id: 4}
	//链接
	node5.Next = node6
	node6.Next = node7
	node7.Next = node8
	node8.Next = nil
	nodeTest2 := detectCycle(node5)
	if nodeTest2 != nil {
		fmt.Println("链表2有环，入环节点是：", *nodeTest2)
	} else {
		fmt.Println("链表2无环")
	}

}
