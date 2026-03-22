package main

import (
	"errors"
	"fmt"
)

// 创建一个栈
type Stack []int

//方法:创建、入栈、出栈、长度

// 创建一个空栈
func newStack() *Stack {
	return &Stack{}
}

// 绑定入栈方法
func (s *Stack) push(val int) {
	//将元素放到栈尾
	*s = append(*s, val)
}

// 绑定出栈方法，返回栈顶元素和一个错误类型，无错误返回nil
func (s *Stack) pop() (int, error) {

	//判断栈是否是空的，空栈出栈就会painc
	if len(*s) == 0 {
		return 0, errors.New("空栈，不能出栈！")
	}
	//拿栈顶
	top := (*s)[len(*s)-1]
	//栈顶出栈,切片arr[0:2],0默认可以不写，表示从头取到索引为2,但是不包括2
	//将切片从头到倒数第二个元素赋值给它自己
	*s = (*s)[0 : len(*s)-1]
	//返回出栈元素
	return top, nil
}

// 绑定长度方法
func (s *Stack) size() int {
	return len(*s)

}

func main() {

	//创建空栈
	mystack := newStack()

	//进栈
	mystack.push(1)
	mystack.push(2)
	fmt.Println("进栈：1和2 栈长：", mystack.size())

	//出栈
	top, err := mystack.pop()
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("栈顶:%d,栈长:%d\n", top, mystack.size())

	top, err = mystack.pop()
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("栈顶:%d,栈长:%d\n", top, mystack.size())

	top, err = mystack.pop()
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("栈顶:%d,栈长:%d\n", top, mystack.size())
}
