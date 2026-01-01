package main

import "fmt"

type aStructure struct {
	field1 complex128
	field2 int
}

func processPointer(x *float64) {
	*x = *x * *x
}

func returnPointer(x float64) *float64 {
	temp := 2 * x
	return &temp
}

func bothPointers(x *float64) *float64 {
	temp := 2 * *x
	return &temp
}

func main() {
	var f float64 = 12.123
	fmt.Println("Memory address of f:", &f)

	// указатель на f
	fP := &f
	fmt.Println("Memory address of f:", fP)
	fmt.Println("Value of f:", *fP)
	// значение f изменяется
	processPointer(fP)
	fmt.Printf("Value of f: %.2f\n", f)

	// значение f не изменяется
	x := returnPointer(f)
	fmt.Printf("Value of x: %.2f\n", *x)

	// значение f не изменяется
	xx := bothPointers(fP)
	fmt.Printf("Value of xx: %.2f\n", *xx)

	var k *aStructure

	// равно nil, поскольку в настоящее время k указывает в никуда
	fmt.Println(k)
	// следовательно, вам разрешено cделать следующее:
	if k == nil {
		k = new(aStructure)
	}

	fmt.Printf("%+v\n", k)
	if k != nil {
		fmt.Println("k is not nil!")
	}

}
