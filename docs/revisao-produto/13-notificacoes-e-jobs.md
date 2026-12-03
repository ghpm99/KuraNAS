# 13 — Notificações e jobs

Escopo: `backend/internal/api/v1/notifications/`, `backend/internal/api/v1/jobs/`, queries em `backend/pkg/database/queries/{notifications,jobs}/`, pontos que emitem notificação no worker (`backend/internal/worker/engine/`), no watcher e nos domínios (captura, Takeout, download por URL, backup, tier, e-mail, yt-dlp), rotas em `backend/internal/app/routes.go:564-587`; `frontend/src/components/notifications/`, `frontend/src/components/providers/notificationProvider/`, `frontend/src/service/{notifications,jobs}.ts`, `frontend/src/types/{jobs,notification}.ts`; Android `feature/{notifications,jobs}`. Kiosk (`mobile/`) só lê `GET /notifications` e não muda. O plugin lê `GET /jobs/:id`: o contrato só cresce.

## Diagnóstico (2026-12-03)

Spec: `docs/especificacao/15-notificacoes-e-jobs.md`. A §9 está defasada: a tela de Tarefas do Android já é alcançável (task 39, `711457f8`).

**Backend — já cumpre**: envelope paginado com teto e `items` nunca nulo; notificações em `created_at DESC`, contador e `read-all` com índices; erros 404/500 por chave i18n; retenção de 30 dias de notificações (laço de hora em hora); erros nunca agrupados; `event` em captura, Takeout e pasta monitorada; `GET /jobs/:id`, `/steps` e `POST /jobs/:id/cancel`; cancelar job terminado não é erro; cancelamento interrompe o step (polling de 2 s) e cancela os steps na fila; job e step `running` voltam à fila no reinício (`RN-16`); filtros `status`, `type`, `priority`.

**Backend — lacunas**
- `/jobs` em `COALESCE(next_attempt_at, created_at) ASC`, sem desempate (`list_jobs.sql:17`) — `RN-14`, `CA-10`, `00/RN-17`; filtros não validados — `00/RN-52`.
- Faltam `target_type`/`target_id` (`notifications/dto.go:9-20`) — `RN-04`, §8; faltam `DELETE /notifications/:id`, `DELETE /notifications/read`, `PUT /notifications/:id/unread` — `RN-07`, `RF-04`, `RF-05`; falta `POST /jobs/:id/retry` e `retryable` — `RN-13`; falta `type_label`/`target_label` — `RN-11`.
- Progresso ignora `step.progress` (`jobs/service.go:226-227`): job de um step fica em 0% — `RN-11`, `CA-08`. `CancelJob` sobrescreve `partial_fail` com `canceled` (`jobs/service.go:130`) — `RN-12`. `ListJobs` faz N+1 (`jobs/service.go:70-82`). Sem retenção de jobs — `RN-15`.
- `last_error` cru de job e step e `payload` inteiro no step (`jobs/dto.go:30,42,44`) — `RN-11`, `CA-12`, `00/RN-40`.
- Notificações sem desempate por `id` (`list_notifications.sql:16`); `is_read`/`type` inválidos ignorados (`handler.go:34-38`); lista não filtra por idade (limpeza de hora em hora) — `00/RN-17`, `RN-52`, `RN-07`, `CA-07`.
- Agrupamento troca a mensagem por "N título" (`service.go:141`), não volta a não lida nem atualiza a data ao receber evento (`update_group_count.sql`) — `RN-05`, `RN-08`, `CA-03`. Watcher emite uma notificação por arquivo além da agrupada (`watcher/processor.go:40,54-72`) — `RN-02`, `CA-03`.
- Texto cru e erro interno nas mensagens (`err.Error()` em `worker.go:258,~428`; "Falha ao varrer %s: %v"; `jobType` cru; "veja o log" em backup, tier, Takeout; download por URL sem motivo) — `RN-03`, `CA-02`, `CA-06`. Faltam fontes de `RN-01` (atualização do sistema, falha da limpeza da lixeira). Download por URL concluído sem `event` nem arquivo (`step_remote_fetch.go:150-172`) — `CA-01`, 09/lacuna 35.
- Textos pt-BR sem acento nas chaves de job e notificação; `log.Printf` no worker — `00/RN-43`, `RN-42`.

**Frontend — lacunas**: data relativa própria até 30 dias (`notificationRelativeTime.ts`) em vez de `formatRelativeDate` — `00/RN-44`; não há tela `/jobs` nem `/jobs/:id` — `RF-07`, `RF-08`, `RF-09`; `service/jobs.ts` só tem `getJob`/`cancelJob`; `isJobFinished` ignora `partial_fail` e o polling nunca para; painel do sino sem tarefas em andamento — `RF-02`; tela de notificações sem "Recarregar", "Limpar lidas", menu do item, aba na URL; "Marcar todas" sempre ativo; marcar como lida refaz todas as páginas, sem otimista nem dedupe, erro silencioso — `RF-06`, `CA-05`, `00/RN-33`, `RN-36`; destino deduzido por prefixo de `event`/`group_key` — `RN-04`; telas que iniciam job sem link para o detalhe — `RF-10`; `NotificationDropdown`/`NotificationProvider` sem render sem mock — `00/RN-30`.

**Android — lacunas**: lista de jobs e de notificações sem `page`/`page_size` (só a 1ª página) — `CA-13`; "pending" em vez de "queued", sem `partial_fail`; tipo e erro crus, data ISO crua; sem detalhe do job; cancelar e marcar como lida ignoram falha; contador zera em erro e não acompanha o servidor — `RF-11`, `RN-08`.

**Não verificado**: `CA-01` a `CA-13` no sistema rodando; se cancelar desfaz o parcial em cada tipo de job (`RN-12`); quais tipos são repetíveis frente à lista da spec (`processing_retry`, `reindex_folder` fora dela); quais operações demoradas não viram job (`RN-10`); decode do Android e do kiosk com campos novos; ordem real com `next_attempt_at`.

## Lacunas (uma alteração cada)

### Spec
- [x] 01. Spec 15 §9 atualizada (Tarefas do Android alcançável pela task 39) e referência "spec 21" do `12-analytics.md` corrigida para 15. Commit próprio, antes do código.

### Backend — jobs
- [x] 02. `GET /jobs` na ordem `RN-14` (`running`, `queued`, depois `created_at DESC, id DESC`), `sort`/`order` de §8 e `status`/`type`/`priority` inválidos com `400` i18n — `RN-14`, `CA-10`, `00/RN-16`, `RN-17`, `RN-52`.
- [x] 03. Progresso do job considera o `progress` do step em execução — `RN-11`, `RF-08`, `CA-08`.
- [x] 04. `CancelJob` trata `partial_fail` como terminal — `RN-12`.
- [x] 04.1. Cancelamento por query própria (`cancel_job.sql`) que só altera job `queued`/`running`, para o cancelamento que chega junto do fim do job não sobrescrever o estado terminal — `RN-12`. A query compartilhada com o scheduler (`update_job_execution.sql`) não muda. Depende da 04.
- [x] 05. Item de job ganha `type_label` (chaves `JOB_TYPE_*`), `target_label` e `retryable` — `RN-11`, `RF-08`, §8. Depende da 02.
- [x] 05.1. `target_label` com o nome legível do alvo onde o escopo só traz id ou a própria raiz: `startup_scan` mostra o rótulo da raiz (hoje `/`), `reindex_folder` resolve `root:<id>`/`folder:<id>` para o rótulo da raiz ou o caminho relativo da pasta e `all` para "todas as raízes" — `RN-11`, `RF-08`. Depende da 05.
- [x] 06. `last_error` de job e step traduzido; step sem `payload` cru — `RN-11`, `CA-12`, `00/RN-40`. Depende da 05.
- [x] 06.1. `last_error` de backup e tier (`get_last_backup_job.sql`, `get_last_tiering_job.sql` → `backup/dto.go`, `tiering/dto.go`) passa pelo mesmo motivo traduzido dos jobs, sem o erro cru — `00/RN-40`, `RN-41`. Depende da 06.
- [x] 07. `ListJobs` busca os steps em lote (fim do N+1) — só refatoração.
- [x] 08. `POST /jobs/:id/retry` → `201` com o job novo, `404`, `409` — `RN-13`, §8. Depende da 05.
- [x] 09. Retenção de 30 dias de jobs terminados e seus steps — `RN-15`. Teste `_Postgres`.

### Backend — notificações
- [x] 10. `target_type` e `target_id` (migração com colunas nulas, DTO, `INSERT`, valores de §8) — `RN-04`, §8.
- [x] 11. Download por URL concluído leva `target_type: ingest_download` e o id do download, com `event` (o arquivo ainda não está indexado na hora da notificação; abrir o arquivo fica na 30.1) — `RN-04`, `CA-01`. Depende da 10. Destrava 09/lacuna 35.
- [x] 11.1. Captura e Takeout passam o destino — `RN-04`. Depende da 10.
- [x] 11.2. Backup, tier e indexação passam `screen` — `RN-04`, `CA-02`. Depende da 10.
- [x] 11.3. E-mail, yt-dlp e desligamento automático passam o destino — `RN-04`. Depende da 10.
- [x] 11.4. `GET /ingest/downloads/:id` devolve o `DownloadDto` de um download (com `state` e `file_id`), `404` quando não existe — para o clique da notificação abrir o arquivo baixado. Contrato só cresce.
- [x] 12. `DELETE /notifications/:id`, `DELETE /notifications/read`, `PUT /notifications/:id/unread` — `RN-07`, `RF-05`. Seam no handler.
- [x] 13. Lista com desempate por `id`, `is_read`/`type` inválidos com `400`, e filtro de idade ≤ 30 dias — `00/RN-17`, `RN-52`, `RN-07`, `CA-07`.
- [x] 14. Agrupamento preserva a mensagem, atualiza a data e volta a não lida a cada evento — `RN-05`, `RN-08`, `CA-03`.
- [x] 15. Watcher emite um aviso agrupado por pasta, sem o aviso por arquivo — `RN-02`, `RN-05`, `CA-03`.
- [x] 16. Mensagens de falha com motivo traduzido, sem `err.Error()`, caminho nem "veja o log" (inclui `watch_path` absoluto no metadata do aviso de pasta monitorada) — `RN-03`, `CA-02`, `CA-06`.
- [x] 17. Fontes de `RN-01` que faltam: atualização do sistema disponível e falha da limpeza automática da lixeira — `RN-01`. Depende da 10.
- [x] 17.1. Checagem periódica de atualização do sistema (hoje só sob demanda, quando a tela de status abre — e aí o dono já está vendo, `RN-02`), para a notificação de versão nova chegar sem abrir a tela — `RN-01`. Depende da 17.
- [x] 18. Acentuação pt-BR nas chaves de job e notificação; `applog` no lugar de `log.Printf` no worker — `00/RN-43`, `RN-42`.
- [x] 19. Testes de handler fixam os campos de `/notifications` e `/jobs` — `00/CA-16`. Só teste.

### Frontend
- [x] 20. Data relativa das notificações por `shared/utils/formatRelativeDate`; apaga `notificationRelativeTime` — `00/RN-44`.
- [x] 21. `JobStatus` e `isJobFinished` com `partial_fail` (polling para) — `RN-12`.
- [x] 22. `service/jobs.ts` e `types/jobs.ts`: lista, passos, retry e campos novos; formato inválido é erro — `00/RN-11`, §8. Depende da 02, 05, 06, 08. Seam do retry.
- [x] 23. Rotas `/jobs` e `/jobs/:id`, item no menu — `RF-07`, `RF-09`.
- [x] 24. Lista de tarefas: scroll infinito, filtros de estado e tipo na URL, em andamento no topo atualizando sozinhas — `RF-07`, `CA-10`. Depende da 22 e 23.
- [x] 24.1. Lista de tarefas com "Recarregar" (volta ao topo e busca da primeira página sem esvaziar a lista) e total ao fim quando a lista termina (`has_next` falso) — `00/RN-06`, `RN-12`. Depende da 24.
- [x] 25. Item da lista: tipo, alvo, estado, barra, tempo, Cancelar e Tentar de novo — `RF-08`, `CA-08`, `CA-09`. Seam. Depende da 24.
- [x] 26. Detalhe da tarefa com passos, horários, motivo e destino — `RF-09`, `CA-12`. Depende da 22 e 23.
- [x] 26.1. Job ganha destino estruturado do resultado (`result_target_type`/`result_target_id`, mesmos valores do destino de notificação: `file`, `capture`, `takeout_import`, `ingest_download`, `screen`…) preenchido pelos tipos que produzem algo — `RF-09`. Contrato só cresce.
- [x] 26.2. Detalhe da tarefa mostra "Abrir resultado" pelo destino estruturado, com a mesma resolução de rota das notificações — `RF-09`. Depende da 26.1 e da 30.
- [x] 27. Painel do sino mostra as tarefas em andamento com barra e link — `RF-02`. Depende da 22.
- [x] 28. Analytics: "Reindexar" mostra o link "Ver tarefa" para o detalhe do job iniciado — `RF-10`, melhorias/30. Depende da 26.
- [x] 28.1. Baixar de URL: cada download em andamento ou terminado linka o detalhe da tarefa — `RF-10`. Depende da 26.
- [x] 28.2. Takeout: a importação (fila e histórico) linka o detalhe da tarefa — `RF-10`. Depende da 26.
- [x] 28.3. Armazenamento (backup e tier): o reindex da raiz linka o detalhe da tarefa (backup e tier ficam na 28.5) — `RF-10`. Depende da 26.
- [x] 28.5. Status de backup e de tier expõe `job_id` da última execução (ou da em andamento) e as seções linkam o detalhe da tarefa — `RF-10`. Contrato só cresce.
- [x] 28.4. Configurações de IA: o download de modelo em andamento linka o detalhe da tarefa — `RF-10`. Depende da 26.
- [x] 29. `service/notifications.ts`: excluir, limpar lidas, marcar como não lida; `target_*` no tipo — `RF-05`. Seam. Depende da 10 e 12.
- [x] 30. Clique navega por `target_type`/`target_id`; tipo desconhecido não navega — `RN-04`. Depende da 11 e 29.
- [x] 30.1. Clique em download por URL concluído abre o arquivo: rota de redirecionamento lê o download (`GET /ingest/downloads/:id`), e com `file_id` abre o arquivo por `GET /files/location/:id`; sem arquivo, cai em "Baixar de URL" — `CA-01`, 09/lacuna 35, 11/`CA-07`. Depende da 11.4 e da 30.
- [x] 31. Tela de notificações: aba na URL, "Marcar todas" só com não lidas, "Recarregar", total no fim — `RN-06`, `00/RN-06`, `RN-12`, `RN-21`.
- [x] 32. Marcar como lida otimista com reversão, dedupe por `id`, sem refazer páginas, erro visível e sem clique duplo — `RF-06`, `CA-05`, `00/RN-07`, `RN-33`, `RN-36`, `RN-38`.
- [x] 32.1. `GET /notifications` aceita paginação por cursor (`before_created_at` + `before_id`, ordem `created_at DESC, id DESC`) além de `page`, devolvendo o cursor da próxima página — para a lista não pular item quando outro sai da aba "Não lidas" — `CA-05`, `00/RN-03`, `RN-07`. Contrato só cresce.
- [x] 32.2. Tela de notificações pede a próxima página pelo cursor — `CA-05`. Depende da 32.1.
- [x] 33. Menu do item (lida/não lida, excluir) e "Limpar lidas" com confirmação — `RF-04`, `RF-05`. Depende da 29.
- [x] 34. Render sem mock de `NotificationDropdown` e `NotificationProvider` — `00/RN-30`.

### Android
- [x] 35. Notificações com `page`/`page_size`, scroll infinito, filtros e aba "Não lidas" — `RF-11`, `CA-13`.
- [x] 36. Marcar como lida e marcar todas revertem e avisam em falha — `RF-11`, `00/RN-36`.
- [x] 37. Contador acompanha o servidor (não zera em erro, atualiza ao voltar) — `RF-11`, `RN-08`.
- [x] 38. Tarefas: paginação, `queued`, `partial_fail`, `type_label` e erro traduzido, data formatada, cancelar com falha visível — `RF-11`, `CA-13`. Depende da 05 e 06.
- [ ] 39. Detalhe da tarefa com passos (rota `JOB_DETAIL` já existe) — `RF-11`. Depende da 06.
- [x] 39.1. Passo do job ganha `type_label` (nome traduzido do tipo do passo pelas chaves `JOB_STEP_TYPE_*`, genérico para tipo desconhecido), traduzido no servidor como o `type_label` do job, para o Android não duplicar o catálogo — `RN-11`, `RF-09`, `RF-11`. Contrato só cresce. A 39 depende dela.

Ordem: 01 → backend 02–19 (10 antes de 11.x e 17; 05 antes de 06 e 08) → frontend (20 e 21 independentes; 22 depois de 02, 05, 06, 08; 29 depois de 10 e 12) → Android (38 e 39 depois de 05 e 06).

### Decisões do dono
- 🚫 D1. Tipo `system` de notificação (existe no banco e no DTO, fora da spec): manter ou migrar para `info`.
- 🚫 D2. Notificações informativas fora de `RN-01` (varredura iniciada/concluída, trabalhos retomados após reinício, classificação de imagens, sincronização de e-mail concluída, backup e tier concluídos sem falhas): remover ou manter.
- 🚫 D3. `/jobs` aceitar lista em `status` (ex.: `running,queued`) — a ordem `RN-14` já põe os em andamento no topo.
- 🚫 D4. Spec `D-01` (push no Android) e `D-02` (silenciar tipos) seguem com a resposta provisória (fora de escopo).
