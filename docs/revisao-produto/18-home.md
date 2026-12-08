# 18 — Home

Spec: [`docs/especificacao/14-home.md`](../especificacao/14-home.md) + [`00`](../especificacao/00-padroes-transversais.md).

## Diagnóstico (2026-12-08)

**Como funciona hoje.** Web em `/home` (`components/home/HomeScreen.tsx`, `useHomeScreen.ts`, `HomeSectionShell.tsx`): seis blocos na ordem Recentes, Imagens, Favoritos, Música, Vídeo, Situação. Uma query junta `/analytics/storage`, `/analytics/health` e `/analytics/recent-files` num `Promise.all`; as demais são separadas (`/files/starred`, `/files/images?group_by=date`, `/video/continue` + `/video/playback/state`, `/music/player-state` + fila). `HomeSectionShell` só conhece carregando/vazio. Android (`feature/home`): uma chamada composta de cinco endpoints num `safeApiCall` (`HomeRepository.kt:31-46`); qualquer falha vira erro da tela inteira; mostra armazenamento, quatro atalhos e "Acessados recentemente" (ordenado por criação). Kiosk fora do escopo (spec 25).

**Backend.** `recent_files.sql` ordena só por `created_at`, sem desempate por `id` e sem excluir os caminhos temporários que `storage_kpis.sql` exclui (RN-05, RF-04, 00/RN-17); 500 de `files`/`image` via `Logger.CompleteWithErrorLog` sem stack (00/RN-42, a confirmar); fotos da Home vêm por data EXIF, não pela adição (RF-03); não há contagem de tarefas em andamento (RF-06).

**Frontend.** Nenhum bloco trata erro — falha vira vazio ou skeleton eterno, e a falha de `/analytics/health` derruba "Arquivos recentes" (RN-01, RN-02, CA-03); ordem diferente da spec; faltam Atalhos (RF-07), Recarregar (RF-08), backup e tarefas na Situação (RF-06); favoritos em ordem alfabética (RF-05); vídeo sem série/episódio (RF-01); música sem tocadas recentemente nem "tocar" (RF-02); links levam ao índice da seção, não à lista completa (RN-04, CA-07); upload, exclusão, vídeo assistido e música tocada não atualizam a Home (RN-03, CA-05); vazio sem ação (CA-02); sem render sem mock nem seam test; 11 chaves `HOME_*` órfãs.

**Android.** Um bloco derruba todos (RN-01, CA-10); faltam os blocos de RF-09; rótulo "Acessados recentemente" descreve lista por criação; duas chamadas buscadas e descartadas; comentários de corpo em `HomeScreen.kt:67-68`; sem testes.

### Escolhas técnicas (provisórias, revisáveis pelo dono)
- E1. Ordem dos blocos da spec: Vídeo, Música, Fotos, Arquivos, Favoritos, Situação, Atalhos (D-01 da spec mantém ordem fixa).
- E2. Um `HomeBlock` genérico (carregando, erro com "Tentar de novo", vazio com ação, "Ver todos") e uma consulta por bloco sob `['home', <bloco>]`; Recarregar invalida `['home']` mantendo o conteúdo.
- E3. "Arquivos recentes" = `GREATEST(created_at, updated_at)` (adicionados ou modificados), desempate por `id`.
- E4. "Fotos recentes" = adicionadas ao servidor (`created_at`), não a data EXIF.
- E5. Música sem fila: até 6 tocadas recentemente; clicar toca a faixa.
- E6. Situação destaca: indexação com `status=error` ou erros nas últimas 24 h; backup `failed` ou com `last_error`; tarefas em andamento = `queued` + `running` (contagem nova, endpoint pequeno). Cada destaque leva à tela que resolve.
- E7. "Ver todos": Vídeo → continuar assistindo, Música → música, Fotos → imagens, Arquivos → recentes, Favoritos → favoritos.
- E8. Vídeo fora de série mostra o nome do arquivo.

## Lacunas

### Backend
- [x] 01. `/analytics/recent-files` por `GREATEST(created_at, updated_at)` com desempate por `id`, sem caminhos temporários — E3, `RN-05`, `RF-04`, `00/RN-17`. Mesmos filtros de caminho temporário de `storage_kpis.sql`; índice de expressão novo (migração 0091) para a ordenação; textos da Home e do Analytics passam a dizer "adicionados ou modificados". Verificado no backend local: 0091 aplicada e o índice usado no plano; um arquivo de 2015 com `updated_at` de agora sobe para o topo da lista.
- [x] 02. 500 de `files` e `image` com stack no log de arquivo — `00/RN-42`. Não procede: `LoggerService.CompleteWithErrorLog` já grava no log de arquivo o erro com `debug.Stack()` (`pkg/logger/service.go`); o diagnóstico tinha lido só a chamada. Sem mudança de código.
- [x] 03. Fotos recentes pela adição ao servidor — E4, `RF-03`. `GET /image/library` ganha `sort=added_at` (contrato só cresce): `created_at DESC, id DESC` por padrão, `ASC` com `order=asc`; fragmentos SQL próprios, como os outros sorts. Verificado no backend local: `sort=added_at` devolve as mesmas três imagens, na mesma ordem, que a consulta direta por `created_at` no banco; valor inválido segue 400. A Home passa a usar na 11.
- [x] 04. Contagem de tarefas em andamento (endpoint pequeno) — E6, `RF-06`. `GET /jobs/active-count` → `{queued, running, total}` numa consulta (`count_active_jobs.sql`); 500 traduzido com stack no log. Verificado no backend local: `{queued:7, running:1, total:8}`, igual ao banco; `/jobs/:id` continua respondendo.

### Frontend
- [x] 05. `HomeBlock` com erro e "Tentar de novo" por bloco, vazio com ação, uma consulta por bloco (sai o `Promise.all` de analytics) — E2, `RN-01`, `RN-02`, `CA-02`, `CA-03`. `HomeBlock` (carregando, erro com a mensagem do servidor e "Tentar de novo", vazio com ação, conteúdo) substitui o `HomeSectionShell`; um hook e um componente por bloco (sai o `useHomeScreen`, `HomeScreen` cai para ~25 linhas); analytics em três consultas (`recent-files`, `storage`, `health`) — a Situação mostra a parte que veio e o erro da outra; vídeo e música com o estado do player independente da lista/fila; 404 de `/video/playback/state` é "sem sessão" (vazio), não erro; vazios com ação (Arquivos, Imagens, Vídeos, Música). Validado por render sem mock (backend ausente: cada bloco mostra o seu erro) e testes com `apiBase` (saúde, favoritos e estado do vídeo falhando isolados, "Tentar de novo" refaz só a consulta do bloco); não exercitado em navegador.
- [x] 06. Ordem dos blocos da spec — E1. Vídeo, Música, Fotos, Arquivos, Favoritos, Situação (Atalhos entra na 13); grade de 12 colunas refeita para não deixar buraco: Vídeo 8 + Música 4, Fotos 6 + Arquivos 6, Favoritos 6 + Situação 6 (abaixo de 1200 px, um por linha). Teste confere a ordem dos títulos; não exercitado em navegador.
- [x] 07. Recarregar no cabeçalho — E2, `RF-08`. Botão "Recarregar" no `PageHeader` invalida `['home']`: todos os blocos refazem a consulta mantendo o conteúdo na tela; desabilitado enquanto há consulta da Home em andamento. Validado por teste com `apiBase` (refaz recentes e favoritos, o conteúdo continua visível); não exercitado em navegador.
- [x] 08. Favoritos pelos favoritados mais recentemente — `RF-05`, `CA-06`. O bloco pede `/files/starred` com `sort=starred_at` (o backend já ordenava por `starred_at DESC, id DESC`); favoritar já invalidava `['home','favorites']` (CA-06). Seam test confere os parâmetros da chamada.
- [x] 09. Continuar assistindo: série e episódio, retoma do ponto, bloco independente do estado de reprodução — E8, `RF-01`, `CA-04`. `/video/continue` ganha `playlist_id`, `series_name`, `season`, `episode` (anuláveis; a mesma consulta resolve a playlist `series` não oculta, com o override manual de temporada/episódio); o bloco depende só dessa consulta (sai `/video/playback/state` e o destaque), até 4 itens com série + "T1 · E2" ou nome do arquivo + pasta, link com `?playlist=`. Verificado no backend local: episódio de série volta com `Serie Teste`, T1 E2, playlist 19; vídeo avulso com nulos; `playback/start` desse episódio retoma em 42 s (CA-04).
- [x] 10. Continuar ouvindo: tocadas recentemente quando a fila está vazia e "tocar" — E5, `RF-02`. Bloco renomeado "Continuar ouvindo"; com faixa/fila, o botão toca/pausa pelo player global (sem player, link para Música); fila vazia (consulta da fila carregada, sem faixa) → `/music/library/recent-plays` com até 6 faixas, cada uma com "Tocar agora" (`replaceQueue(faixas, índice)`); erro dessa consulta é erro do bloco. Verificado no backend local: fila vazia e `recent-plays` devolve as duas faixas tocadas, mais recente primeiro; o clique em tocar coberto por teste (player mockado), não exercitado em navegador.
- [x] 11. Fotos recentes pela adição — E4, `RF-03`. Depende da 03. O bloco "Fotos recentes" pede `/image/library?sort=added_at&order=desc&page_size=6` (sai `/files/images?group_by=date`); o item da biblioteca ganha `created_at` (contrato só cresce), mostrado como data no cartão; clique abre a foto no visualizador da galeria (`useMediaOpener`). Verificado no backend local: as 6 devolvidas são as mesmas, na mesma ordem e com o mesmo `created_at`, que a consulta direta no banco. `getImageFiles` ficou sem uso em produção — sai na 16.
- [x] 12. Situação com backup e tarefas, destaque com link para a tela que resolve — E6, `RF-06`, `CA-08`, `CA-09`. Depende da 04. Situação em quatro partes independentes (armazenamento, indexação, backup via `/backup/status`, tarefas via `/jobs/active-count`), cada uma com seu erro; parte com problema (indexação `error` ou erros em 24 h; backup `failed`/`partial_fail` ou com `last_error`) fica destacada e é link para a tela que resolve (`/settings#indexing`, `/settings#backup`); tarefas levam a `/jobs`. Verificado no backend local: os três endpoints respondem no formato dos tipos; com os dados reais (28 erros em 24 h) a indexação fica destacada. CA-08 (soma de todas as raízes) segue no `/analytics/storage`, não mudou aqui; não exercitado em navegador.
- [x] 13. Atalhos (enviar arquivos, música, vídeos, fotos, documentos, busca) — `RF-07`. Último bloco, largura inteira: "Enviar arquivos" abre o seletor e enfileira na fila de upload global para a raiz (sem `FileProvider` na Home, hook próprio `useHomeUploadPicker`); links para Arquivos, Imagens, Música, Vídeos e Documentos (a spec RF-07 lista estes seis, sem busca). Verificado no backend local: upload sem `target_folder_id` (init → chunk → complete) grava o arquivo na raiz (`ENTRY_POINT`); arquivo de teste removido depois. Seletor do sistema não exercitado em navegador.
- [ ] 14. "Ver todos" em cada bloco de conteúdo levando à lista completa — E7, `RN-04`, `CA-07`.
- [ ] 15. Home reflete upload, exclusão, restauração, vídeo assistido e música tocada — `RN-03`, `CA-05`.
- [ ] 16. Render sem mock e seam tests por bloco; saem as chaves `HOME_*` órfãs — `00/RN-30`.

### Android
- [ ] 17. Blocos independentes: um estado por bloco, falha de um não derruba os outros — `RN-01`, `CA-10`.
- [ ] 18. Recentes com o rótulo certo; saem as chamadas descartadas e os comentários de corpo — `RN-05`.
- [ ] 19. Blocos de `RF-09`: continuar assistindo, continuar ouvindo, fotos recentes, favoritos e situação — `RF-09`. Um sub-item por bloco.
- [ ] 20. Testes do ViewModel com um bloco falhando — `CA-10`.

### Decisões do dono
- 🚫 D1. Blocos configuráveis (spec D-01): provisório ordem fixa (E1).
- 🚫 D2. Atalhos da Home Android: os seis do RF-07 ou os quatro atuais.
