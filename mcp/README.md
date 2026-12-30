# MCP

A Schema tem um servidor MCP em `https://schema.com.br/mcp`, com as ferramentas `consultar_cnpj`, `nome_cnpj` e `consultar_cep`. As consultas usam a sua chave e contam na sua cota.

## Claude Code

```bash
claude mcp add --transport http schema https://schema.com.br/mcp \
  --header "Authorization: Bearer $CNPJ_API_KEY"
```

## Claude (web e desktop)

Adicione um conector personalizado com o endereço acima, escolha **API key** e cole a chave, enviada como **Authorization: Bearer**. Para CNPJ e CEP, adicione dois conectores, um com cada chave.

## Cursor

No `mcp.json`:

```json
{
  "mcpServers": {
    "schema": {
      "url": "https://schema.com.br/mcp",
      "headers": {
        "Authorization": "Bearer sk_cnpj_…",
        "X-Schema-Cep-Key": "sk_ceps_…"
      }
    }
  }
}
```

Mais em https://schema.com.br/docs/mcp.
