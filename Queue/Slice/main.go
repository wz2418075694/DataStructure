package main

import (
	"errors"
	"fmt"
)

//用切片实现队列

type Queue []int

// 返回一个空队
func newQueue() *Queue {

	return &Queue{}
}

// 绑定入队方法
func (q *Queue) enQueue(val int) {

	//使用append()将元素加到末尾
	*q = append(*q, val)
}

// 绑定出队方法,返回出队的元素，如果有错误返回错误，无错误返回nil
func (q *Queue) deQueue() (int, error) {

	//判断队列是否是空，空对列出队会painc
	if len(*q) == 0 {
		return 0, errors.New("队列是空的，不能出队！")
	}
	//取队头(切片的第一个元素)
	val := (*q)[0]
	//向前移动一位
	*q = (*q)[1:] //将第二位元素后面的全部赋给切片
	return val, nil
}

// 绑定队长方法
func (q *Queue) size() int {

	return len(*q)
}

func main() {
	//创建空队
	queue := newQueue()
	//入队
	queue.enQueue(10)
	fmt.Println("入队元素是:10")
	fmt.Println("队长是:", queue.size())
	queue.enQueue(50)
	fmt.Println("入队元素是:50")
	fmt.Println("队长是:", queue.size())
	queue.enQueue(100)
	fmt.Println("入队元素是:100")
	fmt.Println("队长是:", queue.size())

	//出队
	val, err := queue.deQueue()
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("出队元素是:", val)
	fmt.Println("队长是:", queue.size())

	val, err = queue.deQueue()
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("出队元素是:", val)
	fmt.Println("队长是:", queue.size())

	val, err = queue.deQueue()
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("出队元素是:", val)
	fmt.Println("队长是:", queue.size())

	val, err = queue.deQueue()
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("出队元素是:", val)
	fmt.Println("队长是:", queue.size())

}
