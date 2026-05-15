package main

// sumThree 定义在另一个文件里，但仍是 package main，所以 main.go 可直接调用。
// 规则：同一目录下所有 .go 文件的 package 名必须相同（都是 main）。

func sumThree(a, b, c int) int {
	return a + b + c
}
