/**
指针表示某个值在内存中的地址。
通过这个地址，可以读写地址中的真是数据。
例如：在函数中修改外部变量的本体；避免拷贝大对象。
*/

/**
类型定义:
*type 表示保存type类型的指针。
*/

/**
运算符：
取地址运算符 &。取一个变量的地址。
解引用运算符 *。访问和修改指针指向的值。
*/

package main

import (
	"fmt"
	"reflect"
)

func main() {
	i := 10

	fmt.Println("---1--------------")
	var intPtr *int = &i
	fmt.Println("pointer value:", intPtr, " point to: ", *intPtr)
	fmt.Println("type of pointer:", reflect.TypeOf(intPtr))

	fmt.Println("---2--------------")
	// 也可以是用推断类型
	intPtr2 := &i
	fmt.Println("pointer value:", intPtr2, " point to: ", *intPtr2)
	fmt.Println("type of pointer:", reflect.TypeOf(intPtr2))

	fmt.Println("---5--------------")
	// 空指针的值是 nil
	var intPtr5 *int
	fmt.Println("intPtr5==nil:", intPtr5 == nil)
}
