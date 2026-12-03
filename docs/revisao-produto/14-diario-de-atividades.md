# 14 — Diário de atividades

Spec: [`docs/especificacao/17-diario-de-atividades.md`](../especificacao/17-diario-de-atividades.md) + [`00`](../especificacao/00-padroes-transversais.md).

## Diagnóstico (2026-12-03)

**Como funciona hoje.** Backend em `backend/internal/api/v1/diary/` (rotas em `internal/app/routes.go:319-327`): `GET /diary/` (só `page`/`page_size`), `GET /diary/summary` (sem parâmetros), `POST /diary/`, `POST /diary/copy`, `PUT /diary/:id` (form `data`). Tabela `activity_diary` (`0001_create_diary_table.sql`: `name`/`description VARCHAR(256)`, `start_time`, `end_time` sem índice). Web em `/internal/activity-diary` (`pages/activityDiary`, `components/activityDiary/*`, `ActivityDiaryProvider`), alcançável só pela busca. Android em `feature/diary/` (lista da 1ª página, criar e editar nome). Os registros vêm só da ação manual do dono.

**Backend — lacunas**
- Resumo olha só a última hora e para em 200 itens (`service.go:96-106`); `daily_summary.sql` existe mas não é usada; `get_daily_diary.sql` é código morto — `RN-07`, `CA-04`, `CA-05`.
- `PUT /diary/:id` nunca lê `:id` (`handler.go:139-148`): o `UPDATE ... WHERE id=0` não afeta nada e a rota sempre devolve 404; só aceita o nome — `RN-05`, `RN-10`, `CA-06`, `CA-10`.
- Criar encerra "a última por `start_time`" sobrescrevendo um fim já existente, com leitura fora da transação (`service.go:30-44`) — `RN-02`, `CA-01`.
- Sem `POST /diary/stop`, sem `DELETE /diary/:id`, sem `ended_at`, sem `date`/`date_from`/`date_to` — `RN-03`, `RN-06`, `RN-08`, `CA-02`, `CA-07`, `CA-08`.
- Nome sem teto de 200 — `RN-01`.

**Frontend — lacunas**: fora do menu — `RF-01`; formulário limita a 50 caracteres, só `[a-zA-Z0-9 ]` e força minúsculas (`activityDiaryProvider/index.tsx:226-246`) — `RN-01`; sem atividade em andamento no topo, "Encerrar" e sugestão de nomes — `RF-02`; resumo sem seletor de dia nem tempo por atividade — `RF-03`; lista sem agrupamento por dia, sem Editar/Excluir, "Repetir" sem `aria-label`, destaque de "em andamento" compara o objeto `end_time` com `null` e nunca acende (`ActivityList.tsx:132`) — `RF-04`; erro do resumo não aparece, sem "Recarregar" — `RF-05`; mensagens de falha fixas em vez da do servidor — `00/RN-40`; `formatDuration` com literal `'Em andamento'` (`utils/index.ts:19`) e datas por `toLocaleString` — `00/RN-44`.

**Android — lacunas**: só a 1ª página; edita só o nome (e a edição sempre falha com 404); campo "Conteúdo" não é enviado; falhas de criar e editar engolidas (`DiaryViewModel.kt:123-134`); sem andamento, encerrar, repetir, excluir, resumo; textos "Entrada/Título/Conteúdo"; nenhum teste — `RF-06`, `CA-09`, `CA-10`.

### Escolhas técnicas (provisórias, revisáveis pelo dono)
- E1. "Uma só em andamento" é garantida na transação de criar/repetir/encerrar/editar; sem índice único no banco por ora (ver D3).
- E2. Editar que resultaria em duas atividades em andamento ou em sobreposição → `409` com a atividade em conflito (a em andamento conta como fim aberto até agora).
- E3. Excluir a atividade em andamento é permitido; nenhuma outra passa a estar em andamento.
- E4. Lista por dia agrupa e filtra pelo `start_time`; o resumo recorta pelo dia (atividade que atravessa a meia-noite conta só a parte do dia).
- E5. O dia (`date`, padrão hoje) é calculado em Go no fuso local do servidor e passado como intervalo à query.
- E6. O nome é guardado como digitado (sem forçar minúsculas); o resumo soma por nome ignorando maiúsculas/minúsculas e espaços nas pontas.
- E7. Sugestão de nomes (RF-02) vem de um endpoint pequeno `GET /diary/names?q=` com os nomes distintos mais recentes.

## Lacunas

### Backend
- [x] 01. Nome obrigatório até 200 e descrição até 256, com `400` i18n em criar e editar; nome sem espaços nas pontas — `RN-01`.
- [x] 02. Item ganha `ended_at` (ISO ou `null`), mantendo `end_time` — §7, `RN-10`. Contrato só cresce.
- [x] 03. Criar e repetir na mesma transação, encerrando só a atividade em andamento (`end_time IS NULL`), sem sobrescrever um fim existente — `RN-02`, `RN-04`, `CA-01`, `CA-03`.
- [x] 04. `POST /diary/stop` → `200` com a atividade encerrada; `409` sem atividade em andamento — `RN-03`, `CA-02`. Depende da 02 e 03.
- [x] 05. `PUT /diary/:id` lê o id do caminho e aceita JSON (`name`, `description`, `start_time`, `ended_at`) além do form `data`; `400` para fim antes do início, `404` para id inexistente — `RN-05`, `RN-10`, `CA-06`. Depende da 01 e 02.
- [x] 05.1. Horários do diário no fuso do servidor também na leitura: as colunas são `TIMESTAMP` sem fuso e guardam a hora local do servidor, mas saem rotuladas `Z` (ex. `08:00Z` para 08:00 em −03:00); a leitura passa a devolver o offset do servidor, sem mudar a duração — E5, `RN-07`, `CA-06`.
- [x] 06. Edição recusa sobreposição e segunda atividade em andamento com `409` citando a atividade em conflito (E2) — `RN-05`. Depende da 05.
- [x] 07. `DELETE /diary/:id` → `204`; `404` se não existe — `RN-06`, `CA-07`.
- [x] 08. `GET /diary/` aceita `date_from`/`date_to` (`AAAA-MM-DD`, inclusivos, pelo `start_time`), `400` para data inválida — `RN-08`, `CA-08`.
- [x] 09. `GET /diary/summary?date=AAAA-MM-DD` numa consulta agregada única: dia inteiro, sem limite, `activities` por nome (`name`, `duration_seconds`, `occurrences`), recorte pelo dia, em andamento até agora; remove `getLongestActivity`/`calculateDailyDuration` e `get_daily_diary.sql` — `RN-07`, `CA-04`, `CA-05`, `CA-08`.
- [x] 10. `GET /diary/names?q=` com os nomes distintos mais recentes (E7) — `RF-02`.
- [x] 11. Testes de handler fixam os campos de `/diary/`, `/diary/summary` e `/diary/names`, e decode de cada mutação — `00/CA-16`. Depende das anteriores.

### Frontend
- [x] 12. Tipos e service: `ended_at`, `date`/`date_from`/`date_to`, `update`, `stop`, `delete`, `names`, resumo com `activities`; seam test de cada mutação — `RN-10`. Depende da 02–10.
- [x] 13. Diário no menu, em "Ferramentas" (D-02 provisório) — `RF-01`.
- [x] 14. Formulário: até 200 caracteres, acentos e pontuação, sem forçar minúsculas; mensagens i18n corrigidas — `RN-01`. Depende da 01.
- [x] 15. Atividade em andamento no topo com cronômetro e "Encerrar" (reverte e avisa em falha) — `RF-02`, `RN-03`, `CA-01`, `CA-02`. Depende da 12.
- [x] 16. Sugestão de nomes já usados no campo nome — `RF-02`. Depende da 12.
- [x] 17. Seletor de dia (hoje, anterior, seguinte) dirigindo resumo e lista; resumo com tempo por atividade — `RF-03`, `CA-04`, `CA-05`, `CA-08`. Depende da 12.
- [x] 18. Lista agrupada por dia com Repetir (com `aria-label`), Editar e Excluir (com confirmação); destaque de "em andamento" por `ended_at` — `RF-04`, `RN-06`, `RN-08`, `CA-07`. Depende da 17.
- [x] 19. Diálogo de edição (nome, descrição, início, fim) mostrando o `400`/`409` do servidor — `RF-04`, `RN-05`, `CA-06`. Depende da 18.
- [x] 20. "Recarregar" da tela; loading e erro do resumo visíveis; falhas das mutações com a mensagem do servidor — `RF-05`, `00/RN-40`. Depende da 17.
- [x] 21. Datas pelo formatador comum e duração sem literal — `00/RN-44`.
- [x] 22. Render sem mock de `ActivityDiaryForm`, `ActivitySummary`, `ActivityList`, `ActivityDiaryMessage` e `ActivityDiaryProvider` — `00/RN-30`.

### Android
- [x] 23. `DiaryApi`/DTOs: `ended_at`, paginação, `date`, `stop`, `delete`, `PUT` JSON; textos "atividade/nome/descrição" sem os apelidos `title/content/createdAt` — `RN-10`. Depende da 02–09.
- [x] 24. Lista paginada com scroll infinito — `RF-06`, `CA-09`. Depende da 23.
- [ ] 25. Atividade em andamento com Encerrar; Repetir por item; falhas de criar visíveis — `RF-06`, `RN-03`, `RN-04`, `CA-02`. Depende da 23.
- [ ] 26. Edição de todos os campos com falha visível — `RF-06`, `CA-10`. Depende da 23.
- [ ] 27. Excluir com confirmação — `RN-06`, `CA-07`. Depende da 23.
- [ ] 28. Resumo do dia com seletor de dia — `RF-06`, `RN-07`. Depende da 23.

Ordem: backend 01–11 → frontend 12–22 (13, 14 e 21 independentes) → Android 23–28.

### Decisões do dono
- 🚫 D1. Spec D-01: resumo semanal/mensal e exportação seguem fora de escopo.
- 🚫 D2. Spec D-02: menu principal ou "Ferramentas" (aplicado o provisório "Ferramentas"); as chaves `ABOUT_TOOL_DIARY_*` ("diário técnico") parecem órfãs — remover?
- 🚫 D3. Índice único parcial no banco para "uma só em andamento" (exige limpar dados se houver duas abertas) ou só a garantia na transação (E1).
- 🚫 D4. Revisar as escolhas E2–E7.
