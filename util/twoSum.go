package util

func TwoSum(nums []int, target int) []int {
	// 创建哈希表存储数字到索引的映射
	numMap := make(map[int]int)

	for i, num := range nums {
		// 计算需要的补数
		complement := target - num

		// 检查补数是否在哈希表中
		if index, exists := numMap[complement]; exists {
			return []int{index, i}
		}

		// 将当前数字和索引存入哈希表
		numMap[num] = i
	}

	return nil // 题目保证有解，这里不会执行
}
