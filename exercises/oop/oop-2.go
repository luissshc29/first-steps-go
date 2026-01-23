package main

import (
	"fmt"
	"strconv"
)

type PaymentMethod interface {
	Pay(amount float64) (string, error)
}

type CreditCard struct {
	CardNumber int64
	HolderName string
	Limit      float64
}

type Pix struct {
	key     string
	Balance float64
}

type Boleto struct {
	Code    int64
	Expired bool
}

type Product struct {
	Name string
	Code string
	Price float64
}

func oop2Main() {

	product1 := Product{
		Name: "PlayStation 5",
		Code: "PS5",
		Price: 3999.99,
	}

	product2 := Product{
		Name: "Bolsa de viagem",
		Code: "TRIP_BAG",
		Price: 399.99,
	}

	creditCard := CreditCard{
		CardNumber: 1111222233334444,
		HolderName: "Mastercard",
		Limit: 2561.92,
	}

	pixTransaction := Pix{
		Balance: 3567.24,
		key: "luis@luis.com",
	}

	boleto1 := Boleto{
		Code: 123456789,
		Expired: true,
	}

	boleto2 := Boleto{
		Code: 987654321,
		Expired: false,
	}

	ProcessPayment(creditCard, product1.Price)
	ProcessPayment(creditCard, product2.Price)


	ProcessPayment(pixTransaction, product1.Price)
	ProcessPayment(pixTransaction, product2.Price)
	
	ProcessPayment(boleto1, product1.Price)
	ProcessPayment(boleto2, product2.Price)

}

func ProcessPayment(p PaymentMethod, amount float64) {
	fmt.Print("\n")
	paymentResult, paymentError := p.Pay(amount)

	if paymentError != nil {
		fmt.Printf("Erro ao realizar o pagamento: %s", paymentError.Error())
		return
	} 

	fmt.Print(paymentResult)
}

func (cc CreditCard) LastDigits(digits int) int {
	return int(cc.CardNumber) % 10000
}

func (cc CreditCard) Pay(amount float64) (string, error) {

	lastDigits := cc.LastDigits(4)

	if len(strconv.FormatInt(cc.CardNumber, 10)) != 16 {
		return "", fmt.Errorf("Número do cartão inválido (Final %d).", lastDigits)
	}

	if amount > cc.Limit {
		return "", fmt.Errorf("Limite insuficiente para a transação (Valor: R$%.2f / Limite: R$%.2f).", amount, cc.Limit)
	}

	return fmt.Sprintf("Compra efetuada no valor de R$%.2f no seu cartão com Final %d.", amount, lastDigits), nil
}

func (p Pix) Pay(amount float64) (string, error) {

	if amount > p.Balance {
		return "", fmt.Errorf("Saldo indisponível para a transação (Valor: R$%.2f / Saldo: R$%.2f).", amount, p.Balance)
	}

	return fmt.Sprintf("Compra efetuada no valor de R$%.2f no PIX.", amount), nil
}

func (b Boleto) Pay(amount float64) (string, error) {

	if b.Expired {
		return "", fmt.Errorf("Boleto expirado.")
	}

	return fmt.Sprintf("Boleto gerado no valor de R$%.2f.", amount), nil
}