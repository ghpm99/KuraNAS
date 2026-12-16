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
| 21 | [App Android — conexão, navegação, paridade](21-app-android.md) | em execução | lacunas 01–17 + B1 + A1–A4 entregues; falta o `make ci` final e fechar o item |
| 22 | [Auditoria do sistema](22-auditoria-sistema.md) — layout, animações, paginação, requisições | em execução | lacunas 01–13 (confira no arquivo quais já têm `[x]`); decisões `22-D1` e `22-D2` |
| 23 | [Cofre de senhas](23-cofre-de-senhas.md) — TOTP do Google Authenticator, conteúdo cifrado | em execução | spec [27](../especificacao/27-cofre-de-senhas.md) escrita; lacunas 01–09 (backend, web, verificação). Exceção à regra "sem autenticação" **só para o cofre**; segredos, sementes e códigos nunca em log |
| — | Publicação | bloqueada | commits em `develop` local não enviados: o push falha porque a chave SSH `~/.ssh/id_ed25519` pede passphrase e nenhum agente a tem. O dono desbloqueia com `SSH_AUTH_SOCK=/run/user/1000/openssh_agent ssh-add ~/.ssh/id_ed25519`. Depois: push de `develop` e `make release-main-ff` (um release por item; `make ci` verde antes de cada) |

Decisões e verificações pendentes do dono: [`decisoes-pendentes.md`](decisoes-pendentes.md).

Concluídos (histórico no git): itens 01–20 (até 2026-12-16).
