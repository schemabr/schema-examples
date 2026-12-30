// npm install && node consultar.mjs 33.000.167/0001-01 01001-000
import { Schema } from "schemabr";

const [cnpj = "33000167000101", cep = "01001000"] = process.argv.slice(2);

const schema = new Schema({
  cnpjKey: process.env.CNPJ_API_KEY,
  cepKey: process.env.CEPS_API_KEY,
});

const empresa = await schema.cnpj(cnpj);
console.log(empresa ? `${empresa.razao_social} (${empresa.situacao.descricao})` : "CNPJ não encontrado");

const endereco = await schema.cep(cep);
console.log(
  endereco
    ? `${endereco.logradouro}, ${endereco.municipio.nome}/${endereco.uf} (IBGE ${endereco.municipio.codigo_ibge})`
    : "CEP não encontrado",
);
