// go run . 33.000.167/0001-01 01001-000
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"

	schemabr "github.com/schemabr/schema-sdk-go"
)

func main() {
	cnpj, cep := "33000167000101", "01001000"
	if len(os.Args) > 1 {
		cnpj = os.Args[1]
	}
	if len(os.Args) > 2 {
		cep = os.Args[2]
	}

	ctx := context.Background()
	schema := schemabr.New(schemabr.Options{
		CNPJKey: os.Getenv("CNPJ_API_KEY"),
		CEPKey:  os.Getenv("CEPS_API_KEY"),
	})

	empresa, err := schema.CNPJ(ctx, cnpj)
	switch {
	case errors.Is(err, schemabr.ErrNotFound):
		fmt.Println("CNPJ não encontrado")
	case err != nil:
		log.Fatal(err)
	default:
		fmt.Printf("%s (%s)\n", empresa.RazaoSocial, empresa.Situacao.Descricao)
	}

	endereco, err := schema.CEP(ctx, cep)
	switch {
	case errors.Is(err, schemabr.ErrNotFound):
		fmt.Println("CEP não encontrado")
	case err != nil:
		log.Fatal(err)
	default:
		m := endereco.Municipio
		fmt.Printf("%s, %s/%s (IBGE %s)\n", endereco.Logradouro, m.Nome, endereco.UF, m.CodigoIBGE)
	}
}
