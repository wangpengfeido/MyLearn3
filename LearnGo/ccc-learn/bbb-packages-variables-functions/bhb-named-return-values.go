/** 命名返回值 */

package main

import "fmt"

// 可以对返回值进行命名
// 命名的返回值相当于已经声明了变量。当使用裸返回时，会返回声明的变量。
func split(sum int) (x, y int) {
	x = sum * 4 / 9
	y = sum - x
	return
}

func main() {
	fmt.Println(split(17))
}
