package main

import "fmt"

func CopyExample() {
	fmt.Println("=== Go copy 函数详解 ===\n")

	// 1. 基本用法：copy(dst, src)
	// copy 函数将 src 切片中的元素复制到 dst 切片中
	// 返回值是实际复制的元素个数（取 len(dst) 和 len(src) 的较小值）

	fmt.Println("1. 基本用法：")
	src := []int{1, 2, 3, 4, 5}
	dst := make([]int, 3) // 长度为 3 的目标切片

	n := copy(dst, src)
	fmt.Printf("源切片: %v\n", src)
	fmt.Printf("目标切片: %v\n", dst)
	fmt.Printf("实际复制了 %d 个元素\n\n", n)

	// 2. 目标切片长度大于源切片
	fmt.Println("2. 目标切片长度大于源切片：")
	src2 := []int{10, 20}
	dst2 := make([]int, 5) // 长度为 5，但只复制 2 个元素

	n2 := copy(dst2, src2)
	fmt.Printf("源切片: %v\n", src2)
	fmt.Printf("目标切片: %v\n", dst2)
	fmt.Printf("实际复制了 %d 个元素\n\n", n2)

	// 3. 切片重叠的情况（重要！）
	fmt.Println("3. 切片重叠的情况（copy 可以安全处理）：")
	overlap := []int{1, 2, 3, 4, 5}
	fmt.Printf("原始切片: %v\n", overlap)
	// 将 overlap[1:] 复制到 overlap[0:]，相当于删除第一个元素
	copy(overlap, overlap[1:])
	fmt.Printf("复制后: %v\n", overlap)
	fmt.Printf("截断后: %v\n\n", overlap[:len(overlap)-1])

	// 4. 在删除元素中的应用
	fmt.Println("4. 在删除元素中的应用：")
	nums := []int{1, 2, 3, 4, 5}
	fmt.Printf("原始: %v\n", nums)

	// 删除索引 2 的元素（值为 3）
	// 将 nums[3:] 复制到 nums[2:]，覆盖掉要删除的元素
	copy(nums[2:], nums[3:])
	fmt.Printf("复制后: %v\n", nums)
	fmt.Printf("删除后: %v\n\n", nums[:len(nums)-1])

	// 5. 性能优势：copy 是内置函数，编译器会优化
	fmt.Println("5. copy vs 手动循环的性能对比：")

	// 使用 copy（推荐）
	largeSrc := make([]int, 1000)
	for i := range largeSrc {
		largeSrc[i] = i
	}
	largeDst1 := make([]int, 1000)
	copy(largeDst1, largeSrc)

	// 手动循环（不推荐，性能较差）
	largeDst2 := make([]int, 1000)
	for i := 0; i < len(largeSrc); i++ {
		largeDst2[i] = largeSrc[i]
	}

	fmt.Println("copy 和手动循环都完成了复制")
	fmt.Println("copy 函数会被编译器优化，性能更好\n")

	// 6. 注意事项：copy 不会扩展目标切片的容量
	fmt.Println("6. 注意事项：")
	shortDst := make([]int, 2)
	longSrc := []int{100, 200, 300, 400, 500}
	copied := copy(shortDst, longSrc)
	fmt.Printf("源切片: %v (长度 %d)\n", longSrc, len(longSrc))
	fmt.Printf("目标切片: %v (长度 %d)\n", shortDst, len(shortDst))
	fmt.Printf("只复制了 %d 个元素（受目标切片长度限制）\n", copied)
}
