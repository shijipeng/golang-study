// 例 4：array / slice / map，顺带 for、range、if
//
// 运行（在 golang-study 目录下）：
//
//	go run ./examples/e03_slice_map
package main

import "fmt"

func main() {
	demoArray()
	demoSlice()
	demoSliceShare()
	demoAppendCap()
	demoMap()
	demoIfShort()
}

// ---- 数组：定长，类型带长度 [n]T，是值类型 ----
func demoArray() {
	fmt.Println("=== array [3]int ===")
	var a [3]int // 零值：[0 0 0]
	a[0] = 10
	b := a // 整段拷贝：改 b 不影响 a
	b[0] = 99
	fmt.Println("a:", a, "b:", b)
}

// ---- 切片：长度可变，底层是数组的一段「视图」[]T ----
func demoSlice() {
	fmt.Println("\n=== slice 基础 ===")
	s := []int{1, 2, 3, 4, 5}
	fmt.Println("len cap:", len(s), cap(s))

	// range：下标 + 值（不需要下标时用 _）
	for i, v := range s {
		if i == 0 {
			fmt.Print("range: ")
		}
		fmt.Printf("%d:%d ", i, v)
	}
	fmt.Println()

	// 经典 for（类似 JS 的 for (let i=0; ...)）
	sum := 0
	for i := 0; i < len(s); i++ {
		sum += s[i]
	}
	fmt.Println("sum:", sum)
}

// ---- 子切片共享底层数组（Day1 必做实验）----
func demoSliceShare() {
	fmt.Println("\n=== 子切片与共享底层 ===")
	base := []int{10, 20, 30, 40}
	sub := base[1:3] // 索引 1、2 → [20 30]，与 base 共享底层
	fmt.Println("改前 base:", base, "sub:", sub)

	sub[0] = 999 // 改的是共享底层里的「同一块」
	fmt.Println("改 sub[0] 后 base:", base, "sub:", sub)
}

// ---- append 与 cap（观察扩容）----
func demoAppendCap() {
	fmt.Println("\n=== append 与 cap ===")
	s := make([]int, 0, 2) // len=0 cap=2
	fmt.Println("初始 len cap:", len(s), cap(s))

	s = append(s, 1)
	s = append(s, 2)
	fmt.Println("append 两个后:", s, "len cap:", len(s), cap(s))

	oldPtr := fmt.Sprintf("%p", s)
	s = append(s, 3) // 可能触发扩容：cap 不够时换一块更大的数组
	fmt.Println("再 append 3:", s, "len cap:", len(s), cap(s))
	fmt.Println("底层是否可能换了一块：留意 cap 变大后，与扩容前不是同一块内存（用指针仅作直观提示）", oldPtr != fmt.Sprintf("%p", s))
}

// ---- map：无序，用 key 找 value；并发读写要加锁（此处单线程）----
func demoMap() {
	fmt.Println("\n=== map ===")
	m := make(map[string]int)
	m["apple"] = 3
	m["banana"] = 5

	// 读取 + 判断 key 是否存在（必会用到）
	if n, ok := m["apple"]; ok {
		fmt.Println("apple 存在, 值:", n)
	}
	if _, ok := m["none"]; !ok {
		fmt.Println("none 不存在")
	}

	delete(m, "apple")
	fmt.Println("delete 后:", m)

	// 遍历 map：顺序不保证（不要依赖打印顺序）
	m["x"] = 1
	m["y"] = 2
	fmt.Print("遍历: ")
	for k, v := range m {
		fmt.Printf("%s=%d ", k, v)
	}
	fmt.Println()
}

// ---- if 简短语句（常见惯用法）----
func demoIfShort() {
	fmt.Println("\n=== if 简短语句 ===")
	x := 7
	// 先执行 n := x * 2，再判断条件；n 的作用域只在 if/else 块内
	if n := x * 2; n > 10 {
		fmt.Println("n > 10, n =", n)
	} else {
		fmt.Println("n <= 10, n =", n)
	}
	// fmt.Println(n) // 编译错误：n 已出作用域
}
