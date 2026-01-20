package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {

	// 1º bloco //
	// response, err := TestString()

	// if err != nil {
	// 	fmt.Print(err)
	// } else {
	// 	fmt.Println(response)
	// }

	// 2º Bloco //

	desiredArray := ForLoop()
	fmt.Print(desiredArray, "\n")

}

// Retornos múltiplos e retorno de erro //
func TestString() (string, error) {

	var str1 string = "Luis"
	var str2 string = "Henrique"

	if str1 != str2 {
		return "Strings diferentes", fmt.Errorf("Strings diferentes")
	}

	return "Strings iguais", nil

}

// Loops for aninhados, busca por um termo em outro array //
func ForLoop() []int {

	var strArray []string = []string{"string5", "string2", "string8", "string9"}
	var intArray []int = []int{7, 5, 1, 8}

	var desiredArray []int = []int{}

	for i := range intArray {

		found := false

		for j := range strArray {

			auxArray := strings.Split(strArray[j], "")

			for k := range auxArray {

				if auxArray[k] == strconv.Itoa(intArray[i]) {
					found = true
				}

			}

		}

		if found {
			desiredArray = append(desiredArray, intArray[i])
		}

	}

	return desiredArray
}

// func FindFirstInMap(key *string, value *string) {

// 	users := []map[string]any {
// 		{
// 			"name": "Luis",
// 			"address": nil,
// 			"age": 22,
// 		},
// 		{
// 			"name": "Henrique",
// 			"email": "luis@gmail.com",
// 			"stack": map[string]any{
// 				"name": "React",
// 				"class": "Front-end",
// 			},
// 		},
// 		{
// 			"alias": "LH",
// 			"address": nil,
// 			"stack": map[string]any{
// 				"name": "C#",
// 				"class": "Back-end",
// 			},
// 		},
// 	}

// 	// for  := range users {

// 	// }

// }
