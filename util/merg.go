package util

import "sort"

func Merge(intervals [][]int) [][]int {
	if len(intervals) == 0 {
		return [][]int{}
	}

	// 1. 按照区间起始位置排序
	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i][0] < intervals[j][0]
	})

	// 2. 初始化结果数组
	result := [][]int{}
	current := intervals[0] // 当前合并区间

	// 3. 遍历所有区间
	for i := 1; i < len(intervals); i++ {
		// 如果当前区间与下一个区间重叠
		if current[1] >= intervals[i][0] {
			// 合并区间：取结束位置的较大值
			if intervals[i][1] > current[1] {
				current[1] = intervals[i][1]
			}
		} else {
			// 不重叠，将当前合并区间加入结果
			result = append(result, current)
			// 更新当前区间为下一个区间
			current = intervals[i]
		}
	}

	// 4. 加入最后一个合并区间
	result = append(result, current)

	return result
}
