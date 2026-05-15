// 例 2：同一目录、同一 package —— 多个 .go 文件拼成一个包
//
// 运行：
//
//	go run ./examples/e01_same_package
package main

import "fmt"

func main() {
	fmt.Println(sumThree(1, 2, 3))   // 同包之内不需要引入其他包，直接调用
}
