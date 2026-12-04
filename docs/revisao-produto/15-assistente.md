# 15 — Assistente

Spec: [`docs/especificacao/18-assistente.md`](../especificacao/18-assistente.md) + [`00`](../especificacao/00-padroes-transversais.md).

## Diagnóstico (2026-12-03)

**Como funciona hoje.** Backend em `backend/internal/api/v1/assistant/` (rotas em `internal/app/routes.go:647-658`): `POST /assistant/chat`, `POST /assistant/chat/stream` (SSE `delta`/`done`/`error`), `GET /assistant/conversations`, `GET /assistant/conversations/:id/messages`, `DELETE /assistant/conversations/:id`. Tabelas `assistant_conversations` e `assistant_messages` (`0031_create_assistant_tables.sql`). A busca na biblioteca é a única ferramenta (`buscar_arquivos`, `internal/app/context.go:429-495`), só leitura, pela busca global (sem lixeira). Web em `/assistant` (`components/assistant/ChatScreen.tsx`, `ConversationSidebar.tsx`, `useAssistantChat.ts`, `service/assistant.ts`), no menu. Android e `mobile/` não têm assistente (fora de escopo na spec §4).

**Recorte.** A spec D-01 tem o provisório "manter como está, corrigindo apenas RN-06 e RN-07; nenhuma evolução antes das features P0". Esta revisão segue o recorte: entram RN-06, RN-07 (com o aviso de IA indisponível de RN-01, que é o mesmo erro), as regras transversais da 00 que a tela viola e os defeitos achados. A evolução (Parar, links de arquivo, Markdown, idioma, renomear, paginação, provedor por resposta, Configurações → IA) fica em 🚫 até a decisão.

**Backend — lacunas**
- Todo erro responde "Falha ao carregar configurações" (`ERROR_CONFIGURATION_LOAD_FAILED` em `handler.go:62,82,100,153,163,166`); conversa inexistente usa `ERROR_INVALID_REQUEST` (`handler.go:161`) — `RN-07`.
- `ErrAIUnavailable` só dispara com `AIService == nil` (`service.go:332`), o que nunca acontece em produção: sem provedor o erro real é `ai.ErrServiceUnavailable` e sai como `500`; `ai.ErrProviderTimeout` também cai no `500` — `RN-07`, `RN-01`.
- O stream escreve `200` e os cabeçalhos SSE antes de validar (`handler.go:66-71`): `400`/`404`/`503` viram `event: error` sem motivo — `RN-07`.
- Modelo não instalado chega como texto cru do Ollama (`ollama/provider.go:326-338`), sem erro tipado — `RN-07` (`409`).
- A pergunta é gravada antes de gerar (`service.go:353`); se a IA falha, fica órfã e o próximo prompt leva duas perguntas seguidas; não há `status` nem `retry_message_id` — `RN-06`.
- Sem teste de decode do corpo `{conversation_id, message}` — `00/CA-16`, convenção de seam test.

**Frontend — lacunas**: `onError` do stream não recebe a mensagem (`assistant.ts:131-134,156-159`), a tela mostra sempre `ASSISTANT_ERROR` (`ChatScreen.tsx:228-232`) — `RN-07`, `00/RN-41`; sem indicação de IA indisponível apontando para Configurações — `RN-01`, `CA-03`; pergunta que falha perde a marca e o texto digitado, sem "Tentar de novo" (`useAssistantChat.ts:119-129`) — `RN-06`, `CA-04`; excluir conversa sem confirmação e com o erro "Não consegui responder agora" (`useAssistantChat.ts:67-82`) — `RN-09`, `CA-07`, `00/RN-37`; falha ao listar conversas vira "Nenhuma conversa ainda", com comentário no corpo (`useAssistantChat.ts:40-43`) — `00/RN-10`, `RN-30`; trocar de conversa durante a resposta grava a resposta na conversa errada (`replaceLast` por posição e `conversationId` capturado em `send`); mensagens sem `id` estável (chave por índice em `ChatScreen.tsx:207`); nenhum teste de render sem mock — `00/RN-30`.

### Escolhas técnicas (provisórias, revisáveis pelo dono)
- E1. Erros do provedor viram sentinelas em `pkg/ai` (`ErrServiceUnavailable`, `ErrProviderTimeout`, novo `ErrModelNotInstalled`); o handler do assistente mapeia para `503`/`504`/`409` com chaves `ERROR_ASSISTANT_*` próprias; o resto é `500` com chave do assistente.
- E2. No stream, a validação, a conversa e a disponibilidade da IA são checadas antes dos cabeçalhos SSE (saem como HTTP); falha durante a geração sai como `event: error` com `{"error": "<mensagem traduzida>"}`.
- E3. Pergunta falha: coluna `status` (`ok`/`failed`, padrão `ok`) em `assistant_messages`; a pergunta é gravada como `failed` e passa a `ok` quando a resposta é gravada. `retry_message_id` gera a resposta da pergunta `failed` sem duplicá-la; o histórico do prompt ignora perguntas `failed`. Contrato só cresce.
- E4. Texto parcial de uma geração que falha não é gravado (o "Parar" com parcial é RN-05, fora do recorte).

## Lacunas

### Backend
- [x] 01. Erros do provedor tipados em `pkg/ai` (indisponível, tempo esgotado, modelo não instalado — este detectado no `404` do Ollama) — E1, `RN-07`.
- [x] 02. Handler do assistente com chaves próprias: `503` IA indisponível, `504` tempo esgotado, `409` modelo não instalado, `404` conversa inexistente, `500` do assistente; sai o ramo morto `ErrAIUnavailable`/`AIService == nil` — `RN-07`, `RN-01`. Depende da 01.
- [x] 03. Stream valida antes de abrir o SSE e o `event: error` leva a mensagem traduzida — E2, `RN-07`. Depende da 02.
- [x] 04. Pergunta com `status` e `retry_message_id` em `/chat` e `/chat/stream`; histórico sem perguntas `failed`; mensagens expõem `status` — E3, `RN-06`, `CA-04`.
- [x] 04.1. Datas de conversas e mensagens no fuso do servidor: as colunas são `TIMESTAMP` sem fuso com a hora local, mas saem rotuladas `Z` (visto `22:55:10Z` para 22:55 em −03:00) — mesmo defeito da revisão 14, lacuna 05.1; `00/RN-44`.
- [x] 05. Testes de handler com decode do corpo (`conversation_id`, `message`, `retry_message_id`) e dos campos de `/conversations/:id/messages` — `00/CA-16`. Depende da 04.

### Frontend
- [x] 06. Service: stream e chamadas entregam a mensagem do servidor (status HTTP + `{"error"}` + `event: error`); tipos com `id`, `created_at`, `status` — `RN-07`, `00/RN-41`. Depende da 03 e 04.
- [x] 07. Tela mostra a mensagem do servidor; com IA indisponível (`503`) explica e aponta para Configurações — `RN-07`, `RN-01`, `CA-03`. Depende da 06.
- [x] 08. Pergunta que falha fica visível marcada como falha, com "Tentar de novo" (envia `retry_message_id`); reabrir a conversa mostra a marca — `RN-06`, `CA-04`. Depende da 06.
- [x] 09. Excluir conversa com confirmação; falha com a mensagem do servidor e aviso de sucesso — `RN-09`, `CA-07`, `00/RN-33`, `RN-37`.
- [ ] 10. Lista de conversas com carregando, erro com "Recarregar" (não vira vazio); sai o comentário do corpo — `00/RN-10`, `RN-30`.
- [ ] 11. Trocar de conversa durante a resposta não a grava na conversa errada; mensagens com `id` estável como chave.
- [ ] 12. Render sem mock de `ChatScreen`, `ConversationSidebar` e da página contra backend ausente — `00/RN-30`.

Ordem: backend 01–05 → frontend 06–12 (09, 10, 11 e 12 independentes).

### Decisões do dono
- 🚫 D1. Spec D-01: manter, congelar ou remover o assistente. Com o provisório, ficam fora: Parar com parcial (RN-05, CA-05), arquivos como link (RN-04, CA-02), Markdown, copiar, gerar de novo, exemplos (RF-03–RF-05), idioma do app no prompt e no roteador de ferramentas (RN-08, CA-08), renomear e paginação (RN-09, RF-01, CA-06), provedor/modelo por resposta (RN-10, RF-06), painel recolhível (RF-07), aviso de nuvem (RN-02).
- 🚫 D2. Configurações → IA (RN-11–RN-14, RF-08–RF-11: validação do provedor, Testar, funções que usam IA, confirmação ao remover modelo) — tratar no item 16 (Configurações) ou aqui?
- 🚫 D3. RN-08: idioma vindo do `LANGUAGE` do servidor ou de um campo novo na requisição.
