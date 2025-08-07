package main

import (
	"fmt"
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
	} else if arr1[index1] == 1 && arr2[index2] == 1 {
		if arr2[index1] == 0 || arr2[index2] == 0 {
			arr2[index1] = 1
			arr2[index2] = 1
		} else if arr2[index1] == 1 && arr2[index2] == 1 {
			if arr3[index1] == 0 || arr3[index2] == 0 {
				arr3[index1] = 1
				arr3[index2] = 1
			} else if arr3[index1] == 1 && arr3[index2] == 1 {
				addToDatabase = 1
				return arr1, arr2, arr3, addToDatabase
			}
		}
	}
	return arr1, arr2, arr3, addToDatabase
}

func main() {
	bitField1 := [40]int{0: 40}
	bitField2 := [40]int{0: 40}
	bitField3 := [40]int{0: 40}

	for {
		fmt.Println("1)add to bitfield")
		fmt.Println("2)does the string exist ? ")
		fmt.Println("3)display")
		fmt.Println("4)exit")
		fmt.Println("Enter your choice: ")
		choice := 0
		fmt.Scanf("%v", &choice)
		if choice == 1 {
			addToDatabase := 0
			var inputString string
			fmt.Println("Enter the string you wish to add: ")
			fmt.Scan(&inputString)
			index1 := firstHashFunction(inputString)
			index2 := secondHashFunction(inputString)
			fmt.Println("Index1 is : ", index1)
			fmt.Println("Index2 is : ", index2)
			bitField1, bitField2, bitField3, addToDatabase = addToBitField(bitField1, bitField2, bitField3, index1, index2)
			if addToDatabase == 1 {
				fmt.Println("Not a one shot wonder ; Can add data to the database as it resides in all 3 levels")
			}
		}

	}
}
