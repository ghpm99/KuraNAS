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
| 26 | Atualização: não insistir no GitHub com a cota esgotada | aguardando dono | proposta 2026-12-16 após o log de produção (403 repetido): guardar o horário de liberação informado pelo GitHub e não consultar até lá; tela de atualização sem novas tentativas automáticas — [23/RN-14, RN-17](../especificacao/23-configuracoes-e-sistema.md) |
| 27 | Provedor de IA pela assinatura do dono (Claude Code / Codex CLI) | aguardando dono | ideia do dono 2026-12-16: o Ollama Cloud deixou de ter uso gratuito (402 em produção) e modelo local pesa demais. Desenho proposto pelo dono: as tarefas de IA (montar playlist, categorizar imagens, agrupar artistas) viram um lote único — cada tarefa com id, dados e JSON de saída esperado — e uma execução só da CLI processa tudo; o job espera o resultado. Implica fila persistente de pedidos de IA (hoje as etapas chamam o provedor de forma síncrona). Falta: escolher a CLI, tamanho/janela do lote; spec antes do código — [18-assistente](../especificacao/18-assistente.md), [05-musica](../especificacao/05-musica.md), [04-imagens](../especificacao/04-imagens.md) |

Decisões e verificações pendentes do dono: [`decisoes-pendentes.md`](decisoes-pendentes.md).

Concluídos (histórico no git): itens 01–25 (até 2026-12-16).
