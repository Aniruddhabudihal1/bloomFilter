package main

import (
	"fmt"
	"os"
)

func firstHashFunction(inp string) int {
	length := len(inp)
	if length < 40 && length > 8 {
		length = length % (length / 5)
	}
	for length > 40 {
		length = length / 4
	}
	return length
}

func secondHashFunction(inp string) int {
	count := 0
	for i := 0; i < len(inp) && count < 40; i++ {
		if inp[i] == 'a' || inp[i] == 'A' || inp[i] == '.' || inp[i] == 'o' || inp[i] == 'O' || inp[i] == 'e' || inp[i] == 'u' {
			count++
		}
		if inp[i] == 'j' || inp[i] == 'd' || inp[i] == ',' {
			count--
		}
	}
	return count
}

func isStringThere(arr1 []int, arr2 []int, arr3 []int, index1, index2 int) (bool, bool, bool) {
	test1 := 0
	test2 := 0
	test3 := 0
	if arr1[index1] == 1 && arr1[index2] == 1 {
		test1 = 1
	}
	if arr2[index1] == 1 && arr2[index2] == 1 {
		test2 = 1
	}
	if arr3[index1] == 1 && arr3[index2] == 1 {
		test3 = 1
	}
	if test1 == 1 && test2 == 0 && test3 == 0 {
		return true, false, false
	} else if test1 == 1 && test2 == 1 && test3 == 0 {
		return true, false, false
	} else if test1 == 1 && test2 == 1 && test3 == 1 {
		return true, true, true
	} else {
		return false, false, false
	}
}

func addToBitField(arr1 [40]int, arr2 [40]int, arr3 [40]int, index1, index2 int) ([40]int, [40]int, [40]int, int) {
	addToDatabase := 0
	if arr1[index1] == 0 || arr1[index2] == 0 {
		arr1[index1] = 1
		arr1[index2] = 1
	} else if arr1[index1] == 1 && arr1[index2] == 1 {
		if arr2[index1] == 0 || arr2[index2] == 0 {
			arr2[index1] = 1
			arr2[index2] = 1
		} else if arr2[index1] == 1 && arr2[index2] == 1 {
			if arr3[index1] == 0 || arr3[index2] == 0 {
				arr3[index1] = 1
				arr3[index2] = 1
			} else if arr3[index1] == 1 && arr3[index2] == 1 {
				addToDatabase = 1
			}
		}
	}
	return arr1, arr2, arr3, addToDatabase
}

func find(bitfield1 [40]int, bitfield2 [40]int, bitfield3 [40]int, index1, index2 int) (int, int, int) {
	flag1 := 0
	flag2 := 0
	flag3 := 0
	if bitfield1[index1] == 1 && bitfield1[index2] == 1 {
		flag1 = 1
		if bitfield2[index1] == 1 && bitfield2[index2] == 1 {
			flag2 = 1
			if bitfield3[index1] == 1 && bitfield3[index2] == 1 {
				flag3 = 1
			}
		}
	}
	return flag1, flag2, flag3
}

func findInterpret(flag1, flag2, flag3 int) {
	if flag1 == 0 && flag2 == 0 && flag3 == 0 {
		fmt.Println("String not present in data")
	} else if flag1 == 1 && flag2 == 0 && flag3 == 0 {
		fmt.Println("string might be there with confidence of 1 (3 being the  highest)")
	} else if flag1 == 1 && flag2 == 1 && flag3 == 0 {
		fmt.Println("string might be there with confidence of 2 (3 being the highest)")
	} else {
		fmt.Println("string might be there with highest level of confidence")
	}
}

func main() {
	bitField1 := [40]int{0: 40}
	bitField2 := [40]int{0: 40}
	bitField3 := [40]int{0: 40}
	var index1 int
	var index2 int
	var foo string
	var inputString string
	choice := 0
	fmt.Println("1)add to bitfield")
	fmt.Println("2)does the string exist ? ")
	fmt.Println("3)exit")
	for {
		fmt.Println("Enter your choice: ")
		fmt.Scanf("%v", &choice)
		switch choice {
		case 1:
			addToDatabase := 0
			fmt.Println("Enter the string you wish to add: ")
			fmt.Scan(&inputString)
			index1 = firstHashFunction(inputString)
			index2 = secondHashFunction(inputString)
			bitField1, bitField2, bitField3, addToDatabase = addToBitField(bitField1, bitField2, bitField3, index1, index2)
			if addToDatabase == 1 {
				fmt.Println("Not a one shot wonder ; Can add data to the database as it resides in all 3 levels")
			}
			continue
		case 2:
			fmt.Println("Enter the string to search : ")
			fmt.Scan(&foo)
			index1 = firstHashFunction(foo)
			index2 = secondHashFunction(foo)
			findInterpret(find(bitField1, bitField2, bitField3, index1, index2))
		case 3:
			fmt.Println("Exiting...")
			os.Exit(0)
		default:
			fmt.Println("Enter a vaild input")
		}
	}
}
