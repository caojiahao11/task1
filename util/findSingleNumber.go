package util

// 找只出现一次的数字
func FindSingleNumber(nums []int) int {
	{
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

}
