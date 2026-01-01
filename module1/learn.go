package main

import (
	"fmt"
	"strconv"
	"unicode"
)

func main() {
	/*aString := "Hello World! €"
	fmt.Println("First character", string(aString[0]))

	r := '€'
	fmt.Println("As an int32 value:", r)
	// преобразование рун в текст
	fmt.Printf("As a string: %s and as a character: %c\n", r, r)
	// вывести существующую строку в виде рун
	for _, v := range aString {
		fmt.Printf("%x ", v)
	}

	fmt.Println()*/
	n := 65
	input := strconv.Itoa(n)
	fmt.Printf("input = %v\n", input)
	input = strconv.FormatInt(int64(n), 10)
	fmt.Printf("input = %v\n", input)
	input = string(n)
	fmt.Printf("input = %v\n", input)

	sL := "1992valeron07"

	for i := 0; i < len(sL); i++ {
		if unicode.IsPrint(rune(sL[i])) {
			fmt.Printf("%c\n", sL[i])
		} else {
			fmt.Println("Not printable!")
		}
	}

}
