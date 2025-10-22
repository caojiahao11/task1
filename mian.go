package main

import (
	"fmt"
	"github.com/caojiahao11/task1/util"
)

func main() {
	testCases := [][]int{
		{2, 2, 1},
		{4, 1, 2, 1, 2},
		{1},
		{7, 3, 5, 3, 7},
	}
	for i, nums := range testCases {
		result := util.FindSingleNumber(nums)
		fmt.Printf("测试用例 %d: %v -> 只出现一次的元素是: %d\n", i+1, nums, result)
	}

	testCases1 := []int{121, -121, 10, -101, 0, 12321, 1234321}
	for _, value := range testCases1 {
		result := util.IsPalindrome(value)
		fmt.Printf("%d 是回文数吗? %t\n", value, result)
	}
}
