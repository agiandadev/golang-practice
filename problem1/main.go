///
/*
🟢 Level 1 – Basic Syntax & Variables

✅ Goal: Learn Go syntax, input/output, conditionals, and loops.

1. Hello World

Print "Hello, Golang!".

2. Sum of Two Numbers

Read two integers and print their sum.

3. Even or Odd

Check if a number is even or odd.

4. Largest of Three Numbers

Input three integers, print the largest.

5. Simple Calculator

Take two numbers and an operator (+ - * /) and compute the result.

6. Factorial

Compute the factorial of a given number.

7. Fibonacci Sequence

Print the first n Fibonacci numbers.

8. Reverse a Number

Reverse the digits of an integer.

9. Count Digits

Count how many digits are in a number.

10. Palindrome Number

Check if a number reads the same backward and forward.
*/

package main

import "fmt"

func main(){
	// problem 1
	/*
	fmt.Println("Hello, Golang!")
	// problem 2
	count := 5
	count2 := 10
	count3 := 8
	fmt.Println(count + count2)
	// problem 3
	if count % 2 == 0 { fmt.Printf("Number %d is even\n", count)
    } else { fmt.Printf("Number %d is odd\n", count) }
	//fmt.Printf("Type %T\n", count)
	// problem 4
	fmt.Println(max(count, count2, count3))
	// problem 5
	var countinput1 int
	var countinput2 int
	var operator string
	var result int
	result2 := 1
	fmt.Print("No 1: ")
	fmt.Scanln(&countinput1)
	fmt.Print("No 2: ")
	fmt.Scanln(&countinput2)
	fmt.Print("Operator (+ - * /): ")
	fmt.Scanln(&operator)
	if operator == "+" {
		result = countinput1 + countinput2
	} else if operator == "-" {
		result = countinput1 - countinput2
	} else if operator == "*" {
		result = countinput1 * countinput2
	} else if operator == "/" {
		result = countinput1 / countinput2
	}
	fmt.Println("Result:", result)
	// problem 6
	var factorialnumber int
	fmt.Print("Factorial of No: ")
	fmt.Scanln(&factorialnumber)
	for i := 1; i <= factorialnumber; i ++ {
		result2 *= i
	}
	fmt.Println("Result:", result2)
	// problem 7
	fibonacciResult := []int{0, 1}
	var fibonacci int
	var lastDigit int
	fmt.Print("Fibonacci Sequence of n: ")
	fmt.Scanln(&fibonacci)
	if fibonacci <= 0 {
		fmt.Printf("No fibonacci will be printed because of %d input\n", fibonacci)
		return
	} else if fibonacci == 0 {
		fmt.Printf("No fibonacci will be printed because of %d input\n", fibonacci)
	} else {
		for i := 1; i <= fibonacci; i ++ {
			fmt.Println(fibonacciResult[i-1])
			if len(fibonacciResult) < fibonacci {
				lastDigit = fibonacciResult[len(fibonacciResult)-1] + fibonacciResult[len(fibonacciResult)-2]
				fibonacciResult = append(fibonacciResult, lastDigit)
			}
		}
	}
	// problem 8
	var digit_int int
	//ans := ""
	fmt.Print("Digit to be reversed: ")
	fmt.Scanln(&digit_int)
	//fmt.Println(digit_int)
	digit_str := fmt.Sprintf("%d", digit_int)
	//fmt.Printf("Type of str: %T\n", digit_str)
	fmt.Println(digit_str)
	for i, let := range digit_str {
		fmt.Printf("Printing index: %d, and letter %d", i, let)
	}
	*/
	// 1. FizzBuzz
    //Print 1-100. For multiples of 3 print "Fizz", multiples of 5 print "Buzz", both print "FizzBuzz".
	for i := 1; i <= 100; i ++ {
		if i % 5 == 0 && i % 3 == 0 {
			fmt.Println("FizzBuzz")
		} else if i % 3 == 0{
			fmt.Println("Fizz")
		} else if i % 5 == 0{
			fmt.Println("Buzz")
		} else {
			fmt.Println(i)
		}
	}
}

// twoSum([]int{2, 7, 11, 15}, 9) → (0, 1)
func twoSum(nums []int, target int) (int, int) {
	i := 0
	k := 0
	var ans int
	for i <= len(nums) {
		for k <= len(nums) {
			k ++
		}
		i ++
	}
}