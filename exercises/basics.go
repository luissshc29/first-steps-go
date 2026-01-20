package main

import (
	"fmt"
)

type Stack struct {
	name  string
	level string
}

type User struct {
	name  *string
	age   *int
	email *string
	// stack map[string]string
	stack Stack
}

func main() {

	fmt.Print("\n\n")

	// Parte 1 //
	var name1 string = "Luis"
	var name2 string = "Luiz"

	comparisonResponse, comparisonError := CompareNames(name1, name2)

	if comparisonError != nil {
		fmt.Printf("Erro em CompareNames(): (%s)", comparisonError.Error())

	} else {
		fmt.Printf("Resultado de CompareNames(): (%s)", comparisonResponse)

	}

	fmt.Print("\n\n")

	// Parte 2 //
	var age int = 22
	fmt.Printf("Resultado de PrintUser() COM idade: %s \n", PrintUser(name1, &age))
	fmt.Printf("Resultado de PrintUser() SEM idade: %s", PrintUser(name1, nil))

	fmt.Print("\n\n")

	// Parte 3 //
	users := []User{
		{
			name: ConvertToPointer("Luis"),
			age:  ConvertToPointer(22),
			stack: Stack{
				name:  "React",
				level: "Advanced",
			},
		},
		{
			name:  ConvertToPointer("Henrique"),
			email: ConvertToPointer("henrique@gmail.com"),
			stack: Stack{
				name:  "GraphQL",
				level: "Intermediate",
			},
		},
		{
			age:   nil,
			email: ConvertToPointer("ana@ana.com"),
			stack: Stack{
				name:  "Typescript",
				level: "Advanced",
			},
		},
	}

	userName1Response, userName1Error := GetUserName(users[1])
	userName2Response, userName2Error := GetUserName(users[2])

	if userName1Error != nil {
		fmt.Printf("Erro do GetUserName() com o Usuário na posição 1: (Erro: %s)", userName1Error.Error())
	} else {
		fmt.Printf("Resultado do GetUserName() com o Usuário na posição 1: (String: %s)", *userName1Response)
	}

	fmt.Print("\n")

	if userName2Error != nil {
		fmt.Printf("Erro do GetUserName() com o Usuário na posição 2: (Erro: %s)", userName2Error.Error())
	} else {
		fmt.Printf("Resultado do GetUserName() com o Usuário na posição 2: (String: %s)", *userName2Response)
	}

}

// Funções principais //
func CompareNames(name1 string, name2 string) (string, error) {
	if name1 == name2 {
		return "Nomes iguais", nil
	} else {
		return "Nomes diferentes.", fmt.Errorf("Erro: Os nomes '%s' e '%s' não coincidem.", name1, name2)
	}
}

func PrintUser(name string, age *int) string {
	if age == nil {
		return fmt.Sprintf("Usuário: %s | Idade não informada.", name)
	} else {
		return fmt.Sprintf("Usuário: %s | Idade: %d.", name, *age)
	}
}

func GetUserName(user User) (*string, error) {

	if user.name == nil {
		return nil, fmt.Errorf("Erro: Nome não informado.")
	}

	return user.name, nil
}

// Funções auxiliares //
func ConvertToPointer[T any](arg T) *T {
	return &arg
}
