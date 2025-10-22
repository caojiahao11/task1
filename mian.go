package main

import "fmt"

//task1
//给定一个非空整数数组，
//除了某个元素只出现一次以外，
//其余每个元素均出现两次。找出那个只出现了一次的元素。
//可以使用 for 循环遍历数组，
//结合 if 条件判断和 map 数据结构来解决，
//例如通过 map 记录每个元素出现的次数，然后再遍历 map 找到出现次数为1的元素。

func findSingleNumber(nums []int) int {
	// 创建一个 map 来记录每个数字出现的次数
	numCount := make(map[int]int)

	// 第一次遍历：统计每个数字出现的次数
	for _, num := range nums {
		numCount[num]++ // 如果 num 不存在，会自动初始化为0然后+1
	}

	// 第二次遍历：找出出现次数为1的数字
	for num, count := range numCount {
		if count == 1 {
			return num
		}
	}

	// 如果没有找到
	return -1
}

func main() {
	testCases := [][]int{
		{2, 2, 1},
		{4, 1, 2, 1, 2},
		{1},
		{7, 3, 5, 3, 7},
	}
	for i, nums := range testCases {
		result := findSingleNumber(nums)
		fmt.Printf("测试用例 %d: %v -> 只出现一次的元素是: %d\n", i+1, nums, result)
	}

}
