# Exemplos da Schema

Exemplos prontos para as APIs da [Schema](https://schema.com.br): CNPJ (Receita Federal) e CEP (com código IBGE e coordenadas).

| Pasta | O quê |
|---|---|
| [`curl/`](curl) | as chamadas no terminal |
| [`node/`](node) | Node 18+ com o SDK `schemabr` |
| [`python/`](python) | Python 3.10+ com o SDK `schemabr` |
| [`go/`](go) | Go 1.23+ com o SDK `schema-sdk-go` |
| [`nextjs/`](nextjs) | uma rota do Next.js que consulta o CNPJ no servidor, sem expor a chave |
| [`mcp/`](mcp) | a Schema num assistente de IA (Claude Code, Cursor, Claude Desktop) |

Todos leem as chaves de variáveis de ambiente:

```bash
export CNPJ_API_KEY=sk_cnpj_…   # crie grátis em https://schema.com.br/entrar
export CEPS_API_KEY=sk_ceps_…
```

As chaves são secretas: chame as APIs do servidor, nunca do navegador.

Documentação: https://schema.com.br/docs/inicio · SDKs: [JavaScript](https://github.com/schemabr/schema-sdk-js), [Python](https://github.com/schemabr/schema-sdk-python) e [Go](https://github.com/schemabr/schema-sdk-go).
