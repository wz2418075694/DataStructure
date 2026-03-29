package main

import "fmt"

func radixSort(arr []int) {

	//计算切片长度
	n := len(arr)
	//长度<=1,不用排序
	if n <= 1 {
		return
	}
	//找到切片的最大值，目的是看它有多少位，有几位排几轮
	max := arr[0]
	for _, val := range arr {
		if max < val {
			max = val
		}
	}
	//只要max/offset>0说明还有更高位要排
	for offset := 1; max/offset > 0; offset *= 10 {
		//创建2个赋值切片
		count := make([]int, 10)
		help := make([]int, n)

		//统计当前位数的数字出现的次数
		for i := 0; i < n; i++ {
			//取当前位
			digit := (arr[i] / offset) % 10
			//假如digit=2,那么将count[2]这个桶的大小+1
			count[digit]++
		}

		//前缀和，位置,将桶里面存 connt[2]<=的数量，方便知道这个数的最后一个的位置
		for i := 1; i < 10; i++ {
			count[i] = count[i] + count[i-1]
		}

		//开始给arr[]排序,从尾部开始，往前排
		for i := n - 1; i >= 0; i-- {
			//拿到这趟位的数，
			digit := (arr[i] / offset) % 10
			help[count[digit]-1] = arr[i]
			count[digit]--
		}

		//将hele复制到arr切片中
		for i, val := range help {
			arr[i] = val
		}
	}

}

func main() {
	myslice := []int{2, 3, 543, 5, 6, 754, 22, 11, 33, 44}
	//测试下
	radixSort(myslice)
	fmt.Println(myslice)
}

//处理负数的思路:分区，正的和负数分别排，负数排好了倒叙回去，然后合并就好了
//法2：把所有的数变成正数，排完后，在减回去
