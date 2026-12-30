// go run . 33.000.167/0001-01 01001-000
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/schemabr/schema-sdk-go/cep"
	"github.com/schemabr/schema-sdk-go/cnpj"
)

func main() {
	umCNPJ, umCEP := "33000167000101", "01001000"
	if len(os.Args) > 1 {
		umCNPJ = os.Args[1]
	}
	if len(os.Args) > 2 {
		umCEP = os.Args[2]
	}

	ctx := context.Background()
	empresas := cnpj.Client{Key: os.Getenv("SCHEMA_API_KEY")}
	enderecos := cep.Client{Key: os.Getenv("SCHEMA_API_KEY")}

	empresa, err := empresas.Get(ctx, umCNPJ)
	switch {
	case errors.Is(err, cnpj.ErrNotFound):
		fmt.Println("CNPJ não encontrado")
	case err != nil:
		log.Fatal(err)
	default:
		fmt.Printf("%s (%s)\n", empresa.RazaoSocial, empresa.Situacao.Descricao)
	}

	endereco, err := enderecos.Get(ctx, umCEP)
	switch {
	case errors.Is(err, cep.ErrNotFound):
		fmt.Println("CEP não encontrado")
	case err != nil:
		log.Fatal(err)
	default:
		m := endereco.Municipio
		fmt.Printf("%s, %s/%s (IBGE %s)\n", endereco.Logradouro, m.Nome, endereco.UF, m.CodigoIBGE)
	}
}
