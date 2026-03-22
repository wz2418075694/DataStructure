package main

import (
	"container/list"
	"errors"
	"fmt"
)

/*
用链表实现链队：
	链表实现队列 入队、出队都是 O(1)
	不用像切片那样拷贝数据，效率更高
	用 Go 标准库 container/list，稳定可靠
	先判断队列是否为空，避免 panic
*/

//定义一个链队

type Queue struct {
	list *list.List //go中的官方链表类型
}

// 创建一个链队
func newQueue() *Queue {

	return &Queue{list: list.New()}
	//创建一个空链表,list.New()
}

// 绑定入队方法
func (q *Queue) enQueue(val interface{}) {

	//将数据插入尾部，使用方法:链表.PushBack()
	q.list.PushBack(val)
}

// 绑定出队方法,返回出队元素和错误类型，无错误返回nil
func (q *Queue) deQueue() (interface{}, error) {

	//判断是否为空队
	if q.list.Len() == 0 {
		// ❌️ return 0, errors.New("队列是空，不能出队！")
		//万用类型interface{}，不能返回0，要返回nil
		return nil, errors.New("队列是空，不能出队！")

	}
	//取队头节点 链表方法:Front(),
	val := q.list.Front()
	//删队头节点 链表方法：Remove(要删除的节点)
	q.list.Remove(val)
	// ❌️ return val, nil，不能这样写，val是节点
	return val.Value, nil

}

// 绑定长度方法
func (q *Queue) size() int {

	return q.list.Len()
}

func main() {
	//创建链队
	queue := newQueue()
	//入队
	name := "王召"
	queue.enQueue(name)
	fmt.Println("入队元素是：", name)
	fmt.Println("队长是：", queue.size())

	id := 1234
	queue.enQueue(id)
	fmt.Println("入队元素是：", id)
	fmt.Println("队长是：", queue.size())

	//出队
	val, err := queue.deQueue()
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("出队元素是：", val)
	fmt.Println("队长是：", queue.size())

	val, err = queue.deQueue()
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("出队元素是：", val)
	fmt.Println("队长是：", queue.size())

	val, err = queue.deQueue()
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("出队元素是：", val)
	fmt.Println("队长是：", queue.size())

}
