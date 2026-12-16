# Backlog — o que falta fazer

Este é o **backlog único** do KuraNAS: lista só o que está em aberto, para uma sessão nova retomar sem contexto. Item concluído é **removido** daqui (o git guarda o histórico). Tarefas antigas de melhorias: [`docs/melhorias/README.md`](../melhorias/README.md) (só a task 14, bloqueada). Decisões e verificações que dependem do dono: [`decisoes-pendentes.md`](decisoes-pendentes.md).

**O comportamento esperado de cada feature está em [`docs/especificacao/`](../especificacao/README.md).** A spec é normativa: toda lacuna ou item novo cita a regra (`RN`/`RF`/`CA`) que satisfaz, e só é fechado com o critério verificado no sistema rodando localmente (backend local, API, banco de dev), sem esperar validação do dono.

## Protocolo

1. Retome o item `em execução`; se não houver, pegue o primeiro `pendente`.
2. Análise (critérios básicos × intenção × realidade) em `NN-<nome>.md`, com lacunas numeradas e checkbox.
3. Resolva as lacunas uma por vez; marque `[x]` no mesmo commit do código.
4. Lacuna que exige decisão do dono ou ambiente externo: `🚫` com motivo, registre em `decisoes-pendentes.md` e siga para a próxima.
5. Fim do item: `make ci` verde, remova o arquivo e a linha da tabela, e passe as decisões abertas para `decisoes-pendentes.md`.

Regras invariantes: contrato HTTP só cresce (frontend, 2 apps Android e plugin consomem a API); i18n obrigatório; sem comentários no código; teste de render sem mock em todo componente; seam test em toda mutação nova; commits lógicos em `develop`, sem `Co-Authored-By`; segredo nunca em log.

## Em aberto

| # | Item | Status | O que falta |
|---|---|---|---|
| 24 | Atualização do sistema falha ao verificar | em execução | relato do dono 2026-12-16: a seção mostra "Falha ao verificar atualizações." Causa provável: cada `GET /update/status` consulta a API do GitHub sem autenticação (60 req/h por IP público, compartilhado com a máquina de desenvolvimento); com o limite esgotado o GitHub responde 403 e o servidor devolve 500. Falta: cache com ETag (304 não consome o limite), reaproveitar o último release conhecido e, sem ele, mensagem própria com o motivo — [23/RN-14, RN-17, RF-09](../especificacao/23-configuracoes-e-sistema.md) |
| 25 | Arquivos: pasta grande abre, pisca e some | pendente | relato do dono 2026-12-16: ao clicar numa pasta grande, os itens aparecem e somem; a navegação dispara várias `GET /files/tree` (raiz, pasta e pasta pai) e a resposta que chega por último sobrescreve a tela. Falta: só a resposta da pasta atual pode preencher a lista — [02-arquivos](../especificacao/02-arquivos.md), [00 listas paginadas](../especificacao/00-padroes-transversais.md) |

Decisões e verificações pendentes do dono: [`decisoes-pendentes.md`](decisoes-pendentes.md).

Concluídos (histórico no git): itens 01–23 (até 2026-12-16).
