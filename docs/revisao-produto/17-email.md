# 17 — E-mail

Spec: [`docs/especificacao/19-email.md`](../especificacao/19-email.md) + [`00`](../especificacao/00-padroes-transversais.md).

## Diagnóstico (2026-12-08)

**Como funciona hoje.** Backend em `backend/internal/api/v1/email/` (rotas em `internal/app/routes.go:131-157`; sem `EMAIL_TOKEN_KEY` todas as rotas respondem `503` `EMAIL_FEATURE_DISABLED_NO_KEY`). Contas OAuth Google (redirect) e Microsoft (device code), tokens cifrados, só leitura (RN-02). Job `email_sync` a cada `EMAIL_SYNC_INTERVAL_MINUTES` com três etapas (`email_fetch`, `email_prefilter` + expurgo de 30 dias, `email_analyze`) em `internal/worker/engine/step_email*.go`. Classificação por IA com falha fechada e resumo só de legítimas; corpo zerado depois de analisado. Tabelas `email_account`, `email_message`, `email_analysis` (`TIMESTAMPTZ`, cascade na remoção da conta). Web: só a seção Configurações → E-mail (`components/settings/EmailSettingsSection.tsx`, `useEmailSettings.ts`); não há tela `/email`. Kiosk (`mobile/`) tem o painel (`EmailApi`, `EmailAdapter`). Android Kotlin fora de escopo (spec §1).

**Recorte.** D-01 (tela web) e D-02 (sem evolução antes das P0) são provisórios na spec; todas as P0 e P1 deste board estão concluídas, então entra o escopo completo da spec.

**Backend.** `last_error` grava `err.Error()` cru em inglês e sai na API e na tela (RN-03, CA-10, 00/RN-40); qualquer falha de refresh (rede, timeout, 5xx) marca `reauth_required` (RN-05); conta `reauth_required` continua no ciclo e a notificação se repete a cada 10 min (RN-05); `POST /accounts/:id/sync` sincroniza todas as contas e em conta pausada responde `202` sem fazer nada (CA-07); poll do device code Microsoft fora do `applog.Go`, sem log nos erros e com estado global (00/RN-42); falha de fetch só em `log.Printf` (00/RN-42); `GET /email/messages` sem filtros, sem desempate e com teto silencioso de 100 → 50 (RF-06, 00/RN-08, 00/RN-17); spam do pré-filtro sem evidência (`/summary` dá 404) (RF-07, RF-08); sem como saber o que falta configurar (RF-01); comentários de corpo em `service*.go`, `sanitizer.go`, `prefilter.go`, `step_email.go`.

**Frontend.** Sem tela de mensagens (RF-05–RF-08, CA-11); Configurações sem situação da feature (RF-01), sem "Sincronizar agora", revincular e última sincronização (RF-03), remover sem confirmação (00/RN-37), `last_error` e provedor crus, mutações sem sucesso visível e com fallback de erro de "vincular" para tudo (00/RN-33), `isSaving` trava todos os controles (00/RN-34), provedor de IA cai em `ollama` quando a carga falha (RF-04), aviso de nuvem só depois de gravar (RN-12), Google não revalida a lista ao voltar (RF-02); testes da seção mockam o hook (sem render sem mock) e não há seam do device code (00/RN-30).

**Kiosk.** Spam barrado no pré-filtro aparece como e-mail normal (`EmailItem.isFlagged` só vê `verdict`) — RF-09.

### Escolhas técnicas (provisórias, revisáveis pelo dono)
- E1. `last_error` continua no contrato, mas o backend grava um código curto e devolve o texto traduzido na origem (o erro cru vai para o log de arquivo); clientes mostram como veio.
- E2. Só `invalid_grant`/`invalid_client`/`unauthorized_client` do provedor marcam `reauth_required`; falha transitória mantém `linked`, registra no log e tenta no ciclo seguinte. A notificação sai só na transição; contas `reauth_required` ficam fora do ciclo até revincular.
- E3. Sincronização manual leva o `account_id` no job: `email_fetch` busca só essa conta; conta pausada ou `reauth_required` → `409` traduzido.
- E4. Filtros em uma query (`account_id`, `verdict`, `importance`, `pending_only`), valor inválido → `400` com `field`; `ORDER BY received_at DESC, id DESC`; teto pelo `ParsePagination` (500).
- E5. `/summary` de spam do pré-filtro devolve as regras (`prefilter_rules`, campo novo) em vez de `404`; nomes das regras traduzidos no cliente.
- E6. `GET /email/status` sempre registrado (mesmo sem chave): `{encryption_key_configured, google_configured, microsoft_configured}`.
- E7. Revincular = refazer o fluxo do provedor da conta (o upsert já rotaciona os tokens); sem rota nova.

## Lacunas

### Backend
- [x] 01. `last_error` traduzido na origem, erro cru só no log de arquivo — E1, `RN-03`, `CA-10`, `00/RN-40`. O refresh que falha grava o código `reauth_required` (o erro do provedor vai para o log de arquivo com stack); o DTO devolve o texto traduzido: revincular quando a conta está em `reauth_required` (inclui as linhas antigas com texto cru) e "A última sincronização desta conta falhou" para outro valor, nunca o texto guardado. Verificado no backend local (chave temporária no ambiente): contas com `last_error` cru e com o código voltam com as mensagens traduzidas em `GET /email/accounts`.
- [x] 02. Falha transitória de refresh não marca `reauth_required` — E2, `RN-05`. O erro de OAuth passa a ser tipado com o código; só `invalid_grant` e `interaction_required` (token revogado ou expirado) marcam revincular. Rede, 5xx, resposta ilegível ou outro código devolvem `ErrTokenRefreshUnavailable`: a conta fica `linked`, sem `last_error`, o erro vai para o log de arquivo e o ciclo conta como falha. Validado por testes contra servidor HTTP de teste (5xx com HTML, `temporarily_unavailable`, conexão recusada, `invalid_grant`); refresh contra o provedor real depende de D1.
- [x] 03. Notificação de revincular uma vez por transição; conta `reauth_required` fora do ciclo — E2, `RN-05`. `SyncEnabledAccounts` pula contas em `reauth_required`: a lista de revincular só traz quem mudou de estado no ciclo, e a notificação sai uma vez; vincular de novo (upsert) volta a conta para `linked` e ao ciclo. Verificado no backend local: conta em `reauth_required` + `POST /email/accounts/:id/sync` → `email_fetch` `skipped`, nenhum refresh no log e nenhuma notificação `email_reauth`.
- [x] 04. "Sincronizar agora" sincroniza só a conta pedida; pausada ou `reauth_required` → `409` — E3, `RF-03`, `CA-07`. O passo `email_fetch` do job manual leva `{"account_id"}` e o worker chama `SyncAccount` (o ciclo periódico, sem payload, segue com todas as contas); `409` com "sincronização pausada" ou "precisa ser vinculada novamente". Verificado no backend local: pausada → 409, à espera de revincular → 409, ativa → 202 com o passo `email_fetch` levando `{"account_id":6}`.
- [x] 05. Poll do device code Microsoft com `applog.Go`, erros no log de arquivo e estado por vinculação — `00/RN-42`. O poll roda em `applog.Go` (pânico com stack no log); cada falha (requisição, código de erro do provedor, `id_token`, gravação da conta) vai para o log de arquivo com o motivo; cada vinculação tem uma geração: iniciar outra faz o poll anterior parar sem tocar a situação da nova. Validado por testes (vinculação substituída que receberia `access_denied` não sobrescreve a nova e para de consultar; `-race` limpo); vinculação real depende de D1.
- [x] 06. Falha de fetch por conta no log de arquivo com stack (sai o `log.Printf`) — `00/RN-42`. Também a falha ao enfileirar o ciclo periódico (`applog.ErrorWithStack`) e o aviso de ciclo enfileirado (`applog.Info`). Verificado no backend local: conta com token indecifrável + `POST /email/accounts/:id/sync` → linha `email: account sync failed` com `account_id`, provedor, erro e stack em `log/kuranas-*.log`.
- [x] 07. `GET /email/messages` com filtros, desempate por `id` e teto de 500 — E4, `RF-06`, `00/RN-08`, `00/RN-17`. `account_id`, `verdict`, `importance` e `pending_only` (`true`/`false`) combináveis numa query só; inválido → `400 {error, field}` com mensagem por campo; `ORDER BY received_at DESC, id DESC`; sai o teto silencioso 100 → 50 (vale o do `ParsePagination`). Verificado no backend local com mensagens de teste: cada filtro e a combinação, desempate de duas mensagens no mesmo instante, `verdict=spam` → 400 com `field`, `page_size=200` respeitado.
- [x] 08. Evidência do pré-filtro no `/summary` — E5, `RF-07`, `RF-08`. `GET /email/messages/:id/summary` ganha `prefilter_rules` (campo novo, sempre lista; consulta própria `get_message_prefilter.sql`): spam barrado no pré-filtro responde `200` só com as regras (sem veredito nem resumo), mensagem analisada traz a análise e as regras que tenha casado; pendente ou inexistente segue `404`. Verificado no backend local: spam → 200 com `["dmarc_fail","spam_subject"]`, analisada → veredito + `[]`, pendente → 404.
- [x] 09. `GET /email/status` com o que falta configurar — E6, `RF-01`, `CA-01`. Rota nova registrada antes do ramo desligado, responde mesmo sem chave: `encryption_key_configured` (chave válida, a feature ligou), `google_configured` (client id e secret), `microsoft_configured` (client id); segredos só são checados por presença. Verificado no backend local: sem chave → todos `false` com `/email/accounts` em 503; com chave temporária e `EMAIL_MS_CLIENT_ID` → `true`/`false`/`true` com `/email/accounts` 200.
- [x] 10. Comentários de corpo no pacote `email` e nas etapas `step_email*` reescritos como código. Extraídos `isInvisibleRune`, `isSenderLinkMismatchWithWeakAuth`, `isPinnedProviderDisabled`, `isEmailFeatureOff`, as constantes `emailSyncFirstPassDelay` e `attachmentMetadataFieldsOnly` (`mailfetch/graph`); `syncStart` vira `cursorTakenBeforeFetch`, `return nil // conflict` vira `isAlreadyStored`; `_ = step` vira parâmetro `_`. Ficam só docs de símbolo (métodos de interface, campos). Refatoração sem mudança de comportamento; testes do pacote, de `mailfetch` e do worker verdes.

### Frontend
- [ ] 11. Configurações → E-mail mostra a situação da feature e o que falta configurar; vincular desabilitado com o motivo — `RF-01`, `CA-01`. Depende da 09.
- [ ] 12. Lista de contas: provedor traduzido, última sincronização, erro do servidor, "Sincronizar agora", revincular (E7), remover com confirmação — `RF-03`, `00/RN-37`. Depende da 01 e 04.
- [ ] 13. Mutações com sucesso visível, erro do servidor com fallback próprio e pendente só no controle envolvido — `00/RN-33`, `00/RN-34`.
- [ ] 14. Vincular: passo a passo por provedor e lista revalidada ao voltar da aba do Google — `RF-02`.
- [ ] 15. Provedor de IA: erro de carga com "Tentar de novo" (sem cair em `ollama`); escolher nuvem confirma o aviso antes de gravar — `RF-04`, `RN-12`.
- [ ] 16. Tela `/email` com rota, menu, lista paginada (scroll infinito, total, estados, "Recarregar") — `RF-05`, `CA-11`.
- [ ] 17. Filtros na URL (conta, classificação, importância, pendentes) — `RF-06`. Depende da 07 e 16.
- [ ] 18. Expandir: resumo das legítimas, evidências e regras do pré-filtro; sem link clicável — `RF-07`, `RF-08`. Depende da 08 e 16.
- [ ] 19. Notificação de mensagem abre a mensagem em `/email` — `RF-08`. Depende da 16.
- [ ] 20. Render sem mock e seam tests (device code, sincronizar, filtros) — `00/RN-30`.

### Kiosk
- [ ] 21. Painel sinaliza spam barrado no pré-filtro — `RF-09`.

### Decisões do dono
- 🚫 D1. CA-02 a CA-05 exigem apps OAuth registrados (Google Cloud, Entra), `EMAIL_TOKEN_KEY` e contas reais: não verificáveis no ambiente local; o redirect do Google é fixo em `localhost:8000`.
- 🚫 D2. Corpo de spam do pré-filtro fica até a retenção (RN-06 só fala de analisadas): zerar ao marcar spam?
- 🚫 D3. Provedor `auto` pode cair em nuvem: também avisa (RN-12)?
- 🚫 D4. Mensagens de erro citam variáveis de ambiente (`EMAIL_TOKEN_KEY`, `EMAIL_*`): manter para o operador ou texto genérico?
