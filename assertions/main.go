package main

import "fmt"

func returnNumber() interface{} {
	return 12
}

func main() {
	anInt := returnNumber()
	number := anInt.(int)
	number++
	fmt.Println(number)

	// следующий оператор завершится неудачей,
	// поскольку нет утверждения типа для получения
	// значения: anInt++
	// следующий оператор завершается с ошибкой,
	// но это контролируемый сбой‚ поскольку
	// переменная ok типа bool сообщает,
	// было ли утверждение типа успешным
	value, ok := anInt.(int64)
	if ok {
		fmt.Println("Type assertion successful: ", value)
	} else {
		fmt.Println("Type assertion failed!")
	}
	// следующий оператор выполняется успешно,
	// но опасен тем, что не гарантирует
	// успешного выполнения утверждения типа
	// он успешен по стечению обстоятельств
	i := anInt.(int)
	fmt.Println("i:", i)

	// следующий код вызовет панику, поскольку anInt не является bool
	_ = anInt.(bool)

}
