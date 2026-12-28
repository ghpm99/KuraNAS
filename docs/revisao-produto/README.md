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
| 28 | Monitor do sistema | aguardando dono (confirmar a spec) | pedido do dono em 2026-12-28, após o NAS sumir da rede por 10 a 17 s sem registro. Spec escrita: [29](../especificacao/29-monitor-do-sistema.md). Ordem sugerida: travada e rede (RN-01 a RN-04) com registro em arquivo e banco (RN-10); eventos do Windows (RN-09); disco, lentidão e desligamento inesperado; tela; aviso |
| 29 | Galeria: seletor de mês ilegível | proposto | o painel de meses abre com 26 px e os nomes se sobrepõem; mesmo com largura certa, as fotos o cobrem. Reproduzido em 1600×900 em 2026-12-28 — [04/RF-03](../especificacao/04-imagens.md) |
| 30 | Galeria: rolagem para e fica pesada | proposto | em tela a 150% a grade pede miniatura de 800 px, só a de 400 é pré-gerada, e a próxima página espera na fila (9 ms sozinha; mediana 735 ms e máximo 4,2 s no navegador) — [04/RN-04](../especificacao/04-imagens.md); a grade não é virtualizada (1.440 fotos = 15 mil elementos) — [00/RN-28](../especificacao/00-padroes-transversais.md) |
| 31 | Galeria: fotos de WhatsApp no dia errado | aguardando dono | sem EXIF, vale a data do arquivo: 2.253 de 3.739 `IMG-AAAAMMDD-WA` estão a mais de 2 dias da data do nome. Proposta: usar a data do nome antes da data do arquivo e reprocessar as existentes; muda "Data da foto" em [04](../especificacao/04-imagens.md) §5 |
| 32 | Busca de fotos por conteúdo | proposto | 13.866 de 19.425 imagens sem classificação e nenhum job na fila em 2026-12-28; descobrir por que parou — [04/RN-07, CA-08](../especificacao/04-imagens.md) |
| 33 | Android: galeria sem agrupamento por dia | proposto | o app não lê `taken_at` da listagem e não mostra data — [04/RF-17](../especificacao/04-imagens.md) |

Decisões e verificações pendentes do dono: [`decisoes-pendentes.md`](decisoes-pendentes.md).

Concluídos (histórico no git): itens 01–25 e 27 (até 2026-12-16).
