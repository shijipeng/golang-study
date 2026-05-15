// 例 1：包声明、import、基本类型（对照你两天计划「包与类型」）
//
// 运行（在 golang-study 目录下）：
//
//	go run ./examples/e01_pkg_types
package main  // 包声明

import (
	"fmt"  // 导入标准库 fmt，类似 JS 的 import { ... } from 'fmt'（但 Go 没有花括号解构）
	"math"
)

func main() {
	// ---- 包 ----
	// 本文件第一行 package main：表示这是「可执行程序」的包。
	// func main()：程序入口，类似 JS 里执行入口文件。
	// import：使用标准库 fmt，类似 JS 的 import { ... } from 'fmt'（但 Go 没有花括号解构）。

	fmt.Println("=== 基本类型与字面量 ===")

	// 布尔
	var ok bool = true
	fmt.Println("bool:", ok)

	// 整数（常用 int；还有 int8/16/32/64、uint 等）
	var count int = 42 
	n := 100 // 短声明 :=，类型由右边推断，类似 const x = 100 但 n 可变
	n++

	fmt.Println("int:", count, n)

	// 浮点
	var pi float64 = 3.14 
	fmt.Println("float64:", pi)

	// 字符串（UTF-8 字节序列；一个 string 值不可变）
	s := "你好 Go"
	s += "!"
	fmt.Println("string:", s, "len(bytes)=", len(s))

	// 字节与字符码点（先建立名字印象即可）
	var b byte = 'A' // byte 即 uint8 这是不是取的ASCII值？ 是的，byte 是 uint8 的别名，表示 ASCII 码点
	var r rune = '你' // rune 即 int32，表示 Unicode 码点,这是不是取的Unicode值？ 是的，rune 是 int32 的别名，表示 Unicode 码点
	var c = string(b) + string(1) // 这个注释的意思是：将 b 和 1 转换为字符串，然后拼接起来 string(1) 这之后的值是什么？ 是 "A1"
	var d = string(65) // 这个注释的意思是：将 65 转换为字符串，然后拼接起来 string(65) 这之后的值是什么？ 是 "A"
	var e = string(20320) 
	fmt.Println("byte rune:", b, r, c,d,e)

	// ---- 零值（未显式初始化时的默认值；没有「undefined」）----
	var zb bool
	var zi int
	var zf float64
	var zs string
	fmt.Println("零值:", zb, zi, zf, zs+"!")

	// ---- 显式类型转换（Go 不会隐式把 int 转成 float64）----
	a := 10
	x := float64(a) * pi // 不同类型不能计算，需要显式转换
	fmt.Println("显式转换:", x)

	// ---- 常量（编译期确定；可用于枚举场景）----
	const max = 100
	fmt.Println("const:", max, math.Pi)
}


// 回想： 1. 各种类型： int float string bool byte tune   各种类型的零值    值与值之间的运算需要显示类型转换  := 
//  string(65) 将unicode 码对应的东西值转为字符串     单双引号的区别 单引号是字符，双引号是字符串
// fmt.Println   fmt.Sprintf("%s (年级 %d)", s.Name, s.grade)

// 2. 包  同文件夹报名必须相同  同文件夹可以有多个go文件 但只能有一个func main() 
//   导入包  import "fmt"   import "math"   import "example.com/learn/examples/e01_pkg_types/school"  文件名就类似一个对象名
//   不能跨包访问小写字段