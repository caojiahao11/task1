package util

import "strconv"

func IsPalindrome(x int) bool {
	if x < 0 {
		return false // 负数不可能是回文数
	}
	str := strconv.Itoa(x)
	// 使用双指针判断是否回文
	left, right := 0, len(str)-1
	for left < right {
		if str[left] != str[right] {
			return false
		}
		left++
		right--
	}
	return true
}
