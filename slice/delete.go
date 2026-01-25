package main

import "errors"

// 实现删除 切片特定下标元素的方法. index下标从0开始
func Deletes[Src any](src []Src, index int) ([]Src, error) {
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
