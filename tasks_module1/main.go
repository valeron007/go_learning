package main

import "fmt"

func createSliceFromArray(x []int, y []int, result *[]int) {
	*result = append(*result, x...)
	*result = append(*result, y...)
}

/*
1. Создайте функцию, которая объединяет два массива в новый срез.
2. z Создайте функцию, которая объединяет два массива в новый массив.
3. z Создайте функцию, которая объединяет два среза в новый массив.
*/

func main() {
	const n = 5
	res := []int{}
	a := []int{1, 2, 3}
	b := []int{4, 5, 6}
	createSliceFromArray(a, b, &res)
	fmt.Println(res)
}
