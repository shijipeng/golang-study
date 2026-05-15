// package school：目录名 school，包名通常与目录一致（习惯，非强制，但不一致易混淆）。
package school

import "fmt"

// 小写开头：包外不可见（类似「模块未 export」的私有成员，但 Go 是编译期强制）
const defaultGrade = 7

// Student 大写开头：可被其他包使用（「导出」）
type Student struct {
	Name string
	grade int // 小写：外部包不能直接读写 grade
}

// NewStudent 构造函数风格：返回 *Student 很常见
func NewStudent(name string) *Student { // 为什么前面有个*？因为返回的是一个指针，而不是一个值
	return &Student{Name: name, grade: defaultGrade}
}

// Label 导出方法
func (s *Student) Label() string {
	return fmt.Sprintf("%s (年级 %d)", s.Name, s.grade) // 这个注释的意思是：返回一个字符串，格式为："%s (年级 %d)"，其中 %s 是学生姓名，%d 是年级
	// s% 和 d% 是占位符，%s 表示字符串，%d 表示整数
}
