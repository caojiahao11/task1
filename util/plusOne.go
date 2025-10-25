package util

func PlusOne(digits []int) []int {
	carry := 1 // 初始进位为1（相当于加1）

	for i := len(digits) - 1; i >= 0 && carry > 0; i-- {
		sum := digits[i] + carry
		digits[i] = sum % 10 // 当前位结果
		carry = sum / 10     // 新的进位
	}

	if carry > 0 {
		return append([]int{1}, digits...)
	}

	return digits
}
