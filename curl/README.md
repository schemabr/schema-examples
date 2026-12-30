# cURL

```bash
# O cadastro de um CNPJ
curl https://cnpj.schema.com.br/v1/cnpj/33000167000101 \
  -H "Authorization: Bearer $SCHEMA_API_KEY"

# Só o nome
curl https://cnpj.schema.com.br/v1/cnpj/33000167000101/nome \
  -H "Authorization: Bearer $SCHEMA_API_KEY"

# Um CEP
curl https://ceps.schema.com.br/v1/cep/01001000 \
  -H "Authorization: Bearer $SCHEMA_API_KEY"
```
