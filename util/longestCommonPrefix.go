package util

func LongestCommonPrefix(strs []string) string {
	if len(strs) == 0 {
		return ""
	}

	prefix := strs[0]

	for i := 1; i < len(strs); i++ {
		// 不断缩短前缀直到匹配当前字符串
		for len(prefix) > 0 {
			// 检查当前字符串是否以 prefix 开头
			if len(strs[i]) < len(prefix) || strs[i][:len(prefix)] != prefix {
				prefix = prefix[:len(prefix)-1] // 缩短前缀
			} else {
				break
			}
		}

		// 如果前缀为空，提前返回
		if prefix == "" {
			return ""
		}
	}

	return prefix
}
