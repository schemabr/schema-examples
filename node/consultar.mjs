// npm install && node consultar.mjs 33.000.167/0001-01 01001-000
import { CEP, CNPJ } from "schemabr";

const [umCnpj = "33000167000101", umCep = "01001000"] = process.argv.slice(2);

const key = process.env.SCHEMA_API_KEY;

const empresa = await new CNPJ({ key }).get(umCnpj);
console.log(empresa ? `${empresa.razao_social} (${empresa.situacao.descricao})` : "CNPJ não encontrado");

const endereco = await new CEP({ key }).get(umCep);
console.log(
  endereco
    ? `${endereco.logradouro}, ${endereco.municipio.nome}/${endereco.uf} (IBGE ${endereco.municipio.codigo_ibge})`
    : "CEP não encontrado",
);
