package main

import (
	"errors"
	"fmt"
	// "unicode/utf8"
)

func main() {
	// var intNum int16 = 32767
	// intNum = intNum + 1
	// fmt.Println(intNum)

	// var floatNum float32 = 234
	// fmt.Println(floatNum)

	// var myString string = "hello world"
	// fmt.Println(myString)

	// var char string = "Ɣ"
	// fmt.Printf("Number of bytes are: %d\n", len(char))
	// fmt.Printf("Actual length of string is %d\n", utf8.RuneCountInString(char))

	// var result, remainder, err = intDivision(0, 0)
	// if err != nil {
	// 	fmt.Printf("Error: %v\n", err.Error())
	// } else {
	// 	fmt.Printf("Result is %d\n", result)
	// 	fmt.Printf("Remainder is %d\n", remainder)
	// }

	arrays()
	maps()
}

func printMe(printValue string) {
	fmt.Println(printValue)
}

func intDivision(numerator int, denominator int) (int, int, error) {

	var err error
	if denominator == 0 {
		err = errors.New("Cannot Divide by Zero")
		return 0, 0, err
	}
	var result int = numerator / denominator
	var remainder int = numerator % denominator

	return result, remainder, err
}

func arrays() {
	var intArr [4]int64
	fmt.Println(intArr[0])

	var mySlice []int32 = []int32{1, 2, 3}
	mySlice = append(mySlice, 4)

	mySlice = append(mySlice, 5, 5, 6, 7, 8, 8)
	fmt.Println(mySlice)

	var capSlice []int32 = make([]int32, 3, 8)
	capSlice = append(capSlice, 1)
	fmt.Println(capSlice)

}

func maps() {
	var myMap map[string]uint8 = make(map[string]uint8)
	fmt.Println(myMap)

}
