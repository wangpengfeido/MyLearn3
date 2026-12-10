/**
goroutine 是 Go 语言里的“轻量级并发执行单元”。
可以把它理解成：你让某个函数 在后台并发运行 ，而当前代码继续往下走，不用等它执行完。
*/

/**
goroutine 不是操作系统线程（OS thread）。
Go 会把大量 goroutine 复用/调度 到少量 OS 线程上执行。
*/

/**
主 goroutine 退出时，子 goroutine 也会被终止。
*/

/**
main() 函数会有一个 main goroutine。所以它退出时程序会直接结束。
*/

package main

import "fmt"

func hello() {
	fmt.Println("hello")
}

func main() {
	/* 开启一个goroutine去执行hello函数 */
	/* 因为 main 可能会提前退出，所以 hello 中的内容可能不会被打印，顺序也不一定。 */
	go hello()
	fmt.Println("main end")
}
