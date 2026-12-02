package ponteiros

import (
	"fmt"
	"errors"
)
// variável,tipo ou função ao começar com uma letra minúsculo, então será privada para outros pacotes que n seja o que a definiu

type Bitcoin int

func (b Bitcoin) String() string {
    return fmt.Sprintf("%d BTC", b)
}
type Carteira struct {
	saldo Bitcoin
}
func (c *Carteira) Depositar(qtd Bitcoin) {
	fmt.Printf("O endereço do saldo no Depositar é %v \n", &c.saldo)
	c.saldo += qtd
}

func (c *Carteira) Saldo() Bitcoin {
	return c.saldo
}

var ErroSaldoInsuficiente = errors.New("não é possível retirar: saldo insuficiente")
func (c *Carteira) Retirar(quantidade Bitcoin) error {

    if quantidade > c.saldo {
        return ErroSaldoInsuficiente
    }

    c.saldo -= quantidade
    return nil
}