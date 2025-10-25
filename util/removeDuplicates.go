package util

func RemoveDuplicates(nums []int) int {
	if len(nums) == 0 {
		return 0
	}

	// 慢指针，指向当前唯一元素应该放置的位置
	slow := 0

	// 快指针，遍历整个数组
	for fast := 1; fast < len(nums); fast++ {
		// 如果找到不同的元素
		if nums[fast] != nums[slow] {
			// 慢指针前进
			slow++
			// 将不同的元素复制到慢指针位置
			nums[slow] = nums[fast]
		}
		// 如果相同，快指针继续前进，慢指针不动
	}

	// 返回唯一元素的个数（慢指针索引 + 1）
	return slow + 1
}
