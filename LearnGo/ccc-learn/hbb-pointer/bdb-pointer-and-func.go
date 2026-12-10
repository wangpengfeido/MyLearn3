package main

import "fmt"

func setValue1(a *int) {
	*a = 10
}

func setValue2(a int) {
	a = 10
}

func swap(a *int, b *int) {
	*a, *b = *b, *a
}

func swap2(a *int, b *int) {
	// 这里交换的只是拷贝的形参，即指针本身。
	a, b = b, a
}

func main() {

	// -----------------------------------

	fmt.Println("---1--------------")

	// 这种可以改变外部传入的实参的值
	a := 1
	setValue1(&a)
	fmt.Println("a=", a)

	// 这种不能改变外部传入的实参的值
	b := 1
	setValue2(b)
	fmt.Println("b=", b)

	// -----------------------------------

	fmt.Println("---2--------------")

	// 这个可以交换外部传入的2个实参的值
	c, d := 1, 2
	swap(&c, &d)
	fmt.Println("c=", c, " d=", d)

	// 这个无法交换外部传入的2个实参的值
	e, f := 1, 2
	swap2(&e, &f)
	fmt.Println("e=", e, " f=", f)
}
