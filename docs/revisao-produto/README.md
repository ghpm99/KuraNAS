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
| 28 | Monitor do sistema: verificar no Windows | aguardando dono | implementado e verificado no Linux; falta no NAS, depois de atualizar: evento de disco do Windows virar incidente e aviso (CA-06), cabo de rede real (CA-01, CA-02) e 1 h com os discos em repouso (CA-09) — [29](../especificacao/29-monitor-do-sistema.md) |
| 31 | Galeria: conferir as datas no NAS | aguardando dono | a data do nome vale antes da data do arquivo; a migração `0096` corrige as fotos já indexadas (cerca de 7,9 mil mudam de dia). Verificado com fotos novas no sistema local e, na migração, por teste com Postgres; falta conferir a galeria do NAS depois de atualizar — [04/CA-14](../especificacao/04-imagens.md) |
| 32 | Busca de fotos por conteúdo | aguardando dono | não parou: a análise por IA está desligada em produção, e a tela já avisa que a busca é só por nome. O modelo configurado é de nuvem, então ligar envia as fotos para fora da rede. Decidir em [32-D1](decisoes-pendentes.md) — [04/RN-07, RN-08](../especificacao/04-imagens.md) |
| 33 | Android: conferir a galeria no aparelho | aguardando dono | fotos agrupadas por dia, posição mantida ao voltar e "Tentar de novo" na página que falha; testes verdes, tela ainda não vista em um aparelho — [04/RF-17, CA-16](../especificacao/04-imagens.md) |

Decisões e verificações pendentes do dono: [`decisoes-pendentes.md`](decisoes-pendentes.md).

Concluídos (histórico no git): itens 01–25 e 27 (até 2026-12-16).
