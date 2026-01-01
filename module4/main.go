package main

import "fmt"

func main() {
	// создать пустой срез
	aSlice := []float64{}
	// и длина, и емкость равны 0, поскольку aSlice пуст
	fmt.Println(aSlice, len(aSlice), cap(aSlice))
	// добавить элементы в срез
	aSlice = append(aSlice, 1234.56)
	aSlice = append(aSlice, -34.0)
	fmt.Println(aSlice, "with length", len(aSlice), "capacity", cap(aSlice))

	// срез длиной 4
	t := make([]int, 4)
	t[0] = -1
	t[1] = -2
	t[2] = -3
	t[3] = -4
	// теперь нужно использовать append
	t = append(t, -5)
	fmt.Println(t)
	fmt.Println(len(t), "capacity", cap(t))

	twoD := [][]int{{1, 2, 3}, {4, 5, 6}}

	for _, i := range twoD {
		for _, k := range i {
			fmt.Print(k, " ")
		}
		fmt.Println()
	}

	make2D := make([][]int, 2)
	fmt.Println(make2D)
	make2D[0] = []int{1, 2, 3, 4}
	make2D[1] = []int{-1, -2, -3, -4}
	fmt.Println(make2D)

	fmt.Println("**********")
	// Определена только длина. Capacity = length
	a := make([]int, 4)
	fmt.Println("L:", len(a), "C:", cap(a))
	// Инициализировать срез. Capacity = length
	b := []int{0, 1, 2, 3, 4}
	fmt.Println("L:", len(b), "C:", cap(b))
	// одинаковая длина и емкость
	aSlice1 := make([]int, 4, 4)
	fmt.Println(aSlice1, len(aSlice1), cap(aSlice1))
	aSlice1 = append(aSlice1, 5)
	fmt.Println(aSlice1)
	// емкость увеличивается вдвое
	fmt.Println("L:", len(aSlice1), "C:", cap(aSlice1))
	// теперь добавим четыре элемента
	aSlice1 = append(aSlice1, []int{-1, -2, -3, -4}...)
	fmt.Println(aSlice1, len(aSlice1), cap(aSlice1))
	fmt.Println(aSlice1)
	// емкость увеличивается вдвое
	fmt.Println("L:", len(aSlice1), "C:", cap(aSlice1))
}
