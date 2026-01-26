package main

import "errors"

// 实现删除 切片特定下标元素的方法. index下标从0开始
func Delete[Src any](src []Src, index int) ([]Src, error) {
	if index < 0 || index >= len(src) {
		return nil, errors.New("index out of range")
	}

	// 创建一个新切片
	newSrc := make([]Src, 0, len(src)-1)
	for i := 0; i < len(src); i++ {
		if index != i {
			newSrc = append(newSrc, src[i])
		}
	}
	return newSrc, nil
}

// 考虑到性能问题，所有操作都会在原切片上进行
func HighPerformanceDelete[Src any](src []Src, index int) ([]Src, error) {
	if index < 0 || index >= len(src) {
		return nil, errors.New("index out of range")
	}
	emptyPos := 0
	for i := 0; i < len(src); i++ {
		if index == i {
			continue
		}
		src[emptyPos] = src[i]
		emptyPos++
	}
	return src[:emptyPos], nil
}

// 考虑到性能问题，所有操作都会在原切片上进行
// 优化：根据删除位置选择最优策略, 使用 copy函数
func HighPerformanceDelete2[Src any](src []Src, index int) ([]Src, error) {
	if index < 0 || index >= len(src) {
		return nil, errors.New("index out of range")
	}

	// 删除最后一个元素：直接截断，O(1)
	if index == len(src)-1 {
		return src[:len(src)-1], nil
	}

	// 删除第一个元素：使用 copy 移动，比循环更高效
	if index == 0 {
		copy(src, src[1:])
		return src[:len(src)-1], nil
	}

	// 删除中间元素：使用 copy 分两次移动，比循环更高效
	// 将 index+1 到末尾的元素向前移动一位
	copy(src[index:], src[index+1:])
	return src[:len(src)-1], nil
}

// 缩容配置常量
const (
	// ShrinkThreshold 缩容阈值：当 len < cap * ShrinkThreshold 时触发缩容
	ShrinkThreshold = 0.5
	// ShrinkFactor 缩容因子：缩容后的容量 = len * ShrinkFactor
	ShrinkFactor = 1.5
	// MinCapacity 最小容量：避免小切片频繁缩容
	MinCapacity = 4
)

// DeleteWithShrink 删除切片特定下标元素，支持自动缩容
// 缩容策略：
// 1. 当 len < cap * 0.5 时触发缩容
// 2. 缩容到 len * 1.5（保留增长空间）
// 3. 最小容量为 4，避免小切片频繁缩容
func DeleteWithShrink[Src any](src []Src, index int) ([]Src, error) {
	if index < 0 || index >= len(src) {
		return nil, errors.New("index out of range")
	}

	// 先执行删除操作
	var result []Src
	if index == len(src)-1 {
		// 删除最后一个元素：直接截断
		result = src[:len(src)-1]
	} else if index == 0 {
		// 删除第一个元素：使用 copy 移动
		copy(src, src[1:])
		result = src[:len(src)-1]
	} else {
		// 删除中间元素：使用 copy 移动
		copy(src[index:], src[index+1:])
		result = src[:len(src)-1]
	}

	// 检查是否需要缩容
	oldLen := len(result)
	oldCap := cap(result)

	// 缩容条件：len < cap * ShrinkThreshold 且 cap > MinCapacity
	if oldLen < int(float64(oldCap)*ShrinkThreshold) && oldCap > MinCapacity {
		// 计算新容量：len * ShrinkFactor，但不小于 MinCapacity
		newCap := int(float64(oldLen) * ShrinkFactor)
		if newCap < MinCapacity {
			newCap = MinCapacity
		}

		// 创建新切片并复制数据
		newSrc := make([]Src, oldLen, newCap)
		copy(newSrc, result)
		return newSrc, nil
	}

	// 不需要缩容，直接返回
	return result, nil
}
