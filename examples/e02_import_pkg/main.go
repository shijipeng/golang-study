// 例 3：自定义包 + import 模块路径
//
// 运行：
//
//	go run ./examples/e02_import_pkg
package main

import (
	"fmt"

	"example.com/learn/examples/e02_import_pkg/school"
)

func main() {
	st := school.NewStudent("小林")
	fmt.Println(st.Label())

	// 下面这行若取消注释会编译失败：grade 未导出，且不能跨包访问小写字段  这个注释的意思是：grade 未导出，且不能跨包访问小写字段
	// _ = st.grade
}


