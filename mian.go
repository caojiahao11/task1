package main

import (
	"fmt"
	"github.com/caojiahao11/task1/util"
)

func main() {
	//1 只出现一次的数字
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
	//2 回文数字

	testCases1 := []int{121, -121, 10, -101, 0, 12321, 1234321}
	for _, value := range testCases1 {
		result := util.IsPalindrome(value)
		fmt.Printf("%d 是回文数吗? %t\n", value, result)
	}
	//3 扣号是否有效

	testCases2 := []string{
		"()",
		"()[]{}",
		"(]",
		"([)]",
		"{[]}",
		"",
		"((()))",
		"([{}])",
	}

	for _, test := range testCases2 {
		result := util.IsValid(test)
		fmt.Printf("输入: %-10s 是否有效: %t\n", test, result)
	}

	//4 最长公共前缀
	testCases3 := [][]string{
		{"flower", "flow", "flight"},
		{"dog", "racecar", "car"},
		{"interspecies", "interstellar", "interstate"},
		{"", "abc", "def"},
		{"abc"},
		{},
		{"same", "same", "same"},
	}

	for i, strs := range testCases3 {
		result := util.LongestCommonPrefix(strs)
		fmt.Printf("测试用例 %d: %v -> 最长公共前缀: \"%s\"\n", i+1, strs, result)
	}

	//5	加1
	testCases4 := [][]int{
		{1, 2, 3},    // 正常情况
		{4, 3, 2, 1}, // 正常情况
		{9},          // 进位情况
		{9, 9},       // 多进位情况
		{1, 9, 9},    // 中间进位
		{0},          // 单个0
	}

	for i, digits := range testCases4 {
		result := util.PlusOne(digits)
		fmt.Printf("测试用例 %d: %v -> %v\n", i+1, digits, result)
	}

	//6 重复数字删除
	testCases5 := [][]int{
		{1, 1, 2},
		{0, 0, 1, 1, 1, 2, 2, 3, 3, 4},
		{1, 2, 3},
		{1, 1, 1, 1},
		{},
		{1},
	}

	for i, nums := range testCases5 {
		// 复制数组，避免修改原测试数据
		testNums := make([]int, len(nums))
		copy(testNums, nums)

		k := util.RemoveDuplicates(testNums)

		fmt.Printf("测试用例 %d:\n", i+1)
		fmt.Printf("  输入: %v\n", nums)
		fmt.Printf("  输出: 长度=%d, 前%d个元素: %v\n", k, k, testNums[:k])
	}

	//7 重复区间

	testCases6 := [][][]int{
		{{1, 3}, {2, 6}, {8, 10}, {15, 18}},
		{{1, 4}, {4, 5}},
		{{1, 4}, {0, 4}},
		{{1, 4}, {2, 3}},
		{{1, 4}, {0, 2}, {3, 5}},
		{},
		{{1, 4}},
	}

	for i, intervals := range testCases6 {
		result := util.Merge(intervals)
		fmt.Printf("测试用例 %d:\n", i+1)
		fmt.Printf("  输入: %v\n", intervals)
		fmt.Printf("  输出: %v\n", result)
		fmt.Println()
	}

	fmt.Printf("8")
	//8 给定一个整数数组 nums 和一个目标值 target，请你在该数组中找出和为目标值的那两个整数
	testCases7 := []struct {
		nums   []int
		target int
	}{
		{[]int{2, 7, 11, 15}, 9},
		{[]int{3, 2, 4}, 6},
		{[]int{3, 3}, 6},
		{[]int{0, 4, 3, 0}, 0},
		{[]int{-1, -2, -3, -4, -5}, -8},
	}

	for i, test := range testCases7 {
		result := util.TwoSum(test.nums, test.target)
		fmt.Printf("测试用例 %d: nums=%v, target=%d -> %v\n",
			i+1, test.nums, test.target, result)
	}

}
