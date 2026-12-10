package main

import "fmt"

func main() {
	// 数组指针
	fmt.Println("---1--------------")
	myArray := [3]int{1, 2, 3}
	// 指向数组的指针。
	// 注意这里跟 C++ 不同。C++ 中数组是指向首元素的指针，而 go 中不是。所以这里赋值时要使用取地址运算符。
	var myArrayPtr *[3]int = &myArray
	for i := 0; i < len(myArray); i++ {
		// 对于指向数组的指针 x，x[i] 等价于 (*x)[i]
		// myArrayPtr[i] 等价于 myArray[i]
		// 注意：这对切片不适用。
		fmt.Printf("myArrayPtr[%d]=%d,%d\n", i, myArrayPtr[i], (*myArrayPtr)[i])
	}

	// -------------------------------------------------
	// 指针数组
	fmt.Println("---2--------------")
	const SIZE = 5
	var myPtrArray [SIZE]*int
	a := [5]int{1, 2, 3, 4, 5}
	for i := 0; i < SIZE; i++ {
		myPtrArray[i] = &a[i]
	}

	for i := 0; i < SIZE; i++ {
		fmt.Printf("%d ", *myPtrArray[i])
	}
	fmt.Println()

	// -------------------------------------------------
	// 指向指针的指针

	fmt.Println("---3--------------")
	var b int = 100
	var ptr1 *int = &b
	var ptr2 **int = &ptr1
	var ptr3 ***int = &ptr2
	// 不能这么写，因为 &b 是临时值，不可寻址
	// var ptr4 **int = &(&b)

	fmt.Println("*ptr1=", *ptr1)
	fmt.Println("**ptr2=", **ptr2)
	fmt.Println("***ptr3=", ***ptr3)
}
