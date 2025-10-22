package main

import (
	"fmt"
	"github.com/caojiahao11/task1/util"
	_ "github.com/caojiahao11/task1/util"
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

}
