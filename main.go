package main

import (
	"fmt"
	"log"
	"os"
	"path"
)

func main() {

	/*const (
		Cyan = iota + 10
		Magenta
		Yellow
	)
	var t int64
	var str string
	name := ""
	s := "gopher"
	fmt.Printf("Enter name:")
	fmt.Scan(&name)
	fmt.Printf("Enter str: %s\n", name)
	fmt.Printf("Hello and welcome, %s!\n", s)
	fmt.Println(t)
	fmt.Println(str)
	fmt.Printf("Cyan = %d\n", Cyan)
	fmt.Println(Magenta)
	fmt.Println(Yellow)
	*/

	/*
		var a, b, c float64
		var d float64
		fmt.Println("Enter a, b, c")
		fmt.Scan(&a, &b, &c)
		fmt.Println(a, b, c)

		d = math.Pow(b, 2) - 4*a*c
		fmt.Printf("Descriminant = %f\n", d)

		var x, x1, x2 float64

		if d > 0 {

			x1 = (-b + math.Sqrt(d)) / (2 * a)
			x2 = (-b - math.Sqrt(d)) / (2 * a)
			fmt.Println(x1, x2)
		} else if d < 0 {
			fmt.Println("Not roots")
		} else {
			x = (-b) / (2 * a)
			fmt.Println(x)
		}
	*/

	/*for i := 0; ; i++ {
		fmt.Println(i)
		if i == 10 {
			break
		}
	}

	nums := []int{10, 20, 30, 40, 50, 60, 70, 80, 90}
	fmt.Println("**********")*/
	/*for i := 0; i < len(nums); i++ {
		fmt.Println(nums[i])
	}*/

	/*for _, n := range nums {
		fmt.Printf("n = %d \n", n)
	}*/
	/*
		s := "valeron"
		fmt.Println(s + " best")
		res := ""
		res += "hello"

		fmt.Println(s)
		fmt.Println(res)

		fmt.Printf("byte=%v\n", res[0])
		fmt.Println(res[0])
		fmt.Println(res[1:3])

		fmt.Println(len(res))
		fmt.Println([]rune(res))

		runes := []rune(res)
		fmt.Println(string(runes))

		char := strconv.Itoa(66)

		fmt.Println(char)
	*/

	/*var names [3]string
	names2 := [3]string{"valeron", "batman", "semen"}
	fmt.Println(names)
	fmt.Println(names2)*/

	/*sysLog, err := syslog.New(syslog.LOG_SYSLOG, "systemLog.go")

	if err != nil {
		log.Println(err)
		return
	} else {
		log.SetOutput(sysLog)
		log.Print("Everything is fine!")
	}
	*/

	/*LOGFILE := path.Join(os.TempDir(), "mGo.log")
	f, err := os.OpenFile(LOGFILE, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	// вызов os.OpenFile() создает файл журнала для записи,
	// если он еще не существует, или же открывает его для записи
	// путем добавления новых данных в конце (ос.O_APPEND)
	if err != nil {
		fmt.Println(err)
		return
	}

	defer f.Close()

	iLog := log.New(f, "iLog ", log.LstdFlags)
	iLog.Println("Hello there!")
	iLog.Println("Mastering Go 3rd edition!")*/

	LOGFILE := path.Join(os.TempDir(), "mGo.log")
	f, err := os.OpenFile(LOGFILE, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer f.Close()
	LstdFlags := log.Ldate | log.Lshortfile
	iLog := log.New(f, "LNum ", LstdFlags)
	iLog.Println("Mastering Go, 3rd edition!")
	iLog.SetFlags(log.Lshortfile | log.LstdFlags)
	iLog.Println("Another log entry!")
}
