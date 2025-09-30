package main

import (
	"fmt"

	"github.com/redyf/go-oop/contas"
)

func PagarBoleto(conta verificarConta, valorDoBoleto float64) {
	conta.Sacar(valorDoBoleto)
}

type verificarConta interface {
	Sacar(valor float64) string
}

func main() {
	contaDoMateus := contas.ContaPoupanca{}
	contaDoDenis := contas.ContaCorrente{}
	contaDoMateus.Depositar(200)
	contaDoMateus.Sacar(55)
	contaDoMateus.ObterSaldo()
	fmt.Println(contaDoMateus)
	fmt.Println(contaDoDenis)
	PagarBoleto(&contaDoDenis, 60)
	fmt.Println(contaDoDenis.ObterSaldo())
	contaDaLuisa := contas.ContaCorrente{}
	contaDaLuisa.Depositar(500)
	PagarBoleto(&contaDaLuisa, 200)
	fmt.Println(contaDaLuisa.ObterSaldo())
}
