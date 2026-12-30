"""pip install -r requirements.txt && python consultar.py 33.000.167/0001-01 01001-000"""

import os
import sys

from schemabr import CEP, CNPJ

um_cnpj = sys.argv[1] if len(sys.argv) > 1 else "33000167000101"
um_cep = sys.argv[2] if len(sys.argv) > 2 else "01001000"

key = os.environ["SCHEMA_API_KEY"]

empresa = CNPJ(key=key).get(um_cnpj)
print(f"{empresa['razao_social']} ({empresa['situacao']['descricao']})" if empresa else "CNPJ não encontrado")

endereco = CEP(key=key).get(um_cep)
if endereco:
    m = endereco["municipio"]
    print(f"{endereco['logradouro']}, {m['nome']}/{endereco['uf']} (IBGE {m['codigo_ibge']})")
else:
    print("CEP não encontrado")
