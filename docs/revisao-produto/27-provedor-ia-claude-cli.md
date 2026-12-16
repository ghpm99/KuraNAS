# 27 — Provedor de IA pela CLI do Claude Code + MCP do KuraNAS

Spec: [`docs/especificacao/28-provedor-ia-claude-cli.md`](../especificacao/28-provedor-ia-claude-cli.md) + [`00`](../especificacao/00-padroes-transversais.md). Ideia e decisões do dono em 2026-12-16 (Ollama Cloud sem uso gratuito, modelo local pesado demais; assinatura do Claude já paga).

## Realidade hoje
- `pkg/ai`: `Provider.Complete` síncrono, um pedido por vez; cadeia de provedores global (a mesma para todas as tarefas); wrappers `WithRetry` e `WithUsageRecording` envolvem cada provedor.
- Chamadores: imagem (uma chamada por imagem, `image_classify_backfill`), música (lote de 40 artistas num prompt, `ai_playlist_cluster`), assistente (SSE, transcript achatado a cada turno, ferramenta `buscar_arquivos` só no Ollama), busca, analytics, e-mail (provedor fixado por nome, nunca agente).
- Saída: cada chamador extrai JSON do texto à mão. Nada de MCP no repositório.
- Produção: serviço Windows (kardianos) sem conta definida — provavelmente fora da conta do dono (28-D2).

## Escolhas técnicas (provisórias, revisáveis pelo dono)
- E1. Contrato em lote opcional: `ai.BatchProvider` (`CompleteBatch`) e `ExecuteBatch` no serviço/manager; provedor sem lote recebe os pedidos um a um; fallback por pedido. Filtro de função por provedor (`AcceptsFunction`), com e-mail recusado de forma fixa pelo provedor CLI.
- E2. MCP pelo SDK oficial em Go (`github.com/modelcontextprotocol/go-sdk`), transporte Streamable HTTP em `/api/v1/mcp/runs/:runId`, só loopback.
- E3. CLI (conferido no Claude Code 2.1.348): `claude -p --output-format stream-json --verbose --tools "" --strict-mcp-config --mcp-config <json da execução> --allowedTools mcp__kuranas --disable-slash-commands --settings {"disableAllHooks":true} --system-prompt <próprio>`, prompt pela entrada padrão, pasta de trabalho vazia por execução, `--no-session-persistence` nos lotes e `--resume` no assistente, `--include-partial-messages` para transmitir texto, `CLAUDE_CONFIG_DIR` quando `config_dir` estiver configurado. `--bare` não serve: desliga o login OAuth da assinatura.

## Lacunas

### Backend
- [x] 01. Contrato em lote e filtro de função: `BatchProvider`, `ExecuteBatch` no `Service` e no `Manager`, wrappers (`WithRetry`, `WithUsageRecording`) repassando lote e filtro, fallback por pedido — `RN-02`, `RN-03`, `RN-04`. `FunctionFilter` faz o provedor sair da cadeia para funções que não atende (vale também para `Execute` e `ExecuteStream`); lote com retry só dos pedidos retryable e um registro de uso por pedido; provedor de lote que devolve tamanho errado vira falha individual (`ErrBatchSizeMismatch`) em vez de pânico. Nenhum chamador mudou ainda.
- [x] 02. Provedor `claude_cli` na configuração: migração (nome no CHECK), `params` próprios, validação, montagem na cadeia — `RN-01`, `RF-01` (backend). Migração `0093` (CHECK aceita `claude_cli`, teste Postgres PASS); default desligado, prioridade 3 (depois do Ollama), 600 s, sem repetição, lote 25, funções imagem/artistas/assistente; validação só do `claude_cli` (lote 1–100, tempo 30–3600 s, funções de uma lista explícita, e-mail nunca) com 400 traduzido; entra na cadeia e no `SwapNamed` quando ligado; o MCP passa a responder quando o provedor está ligado (consulta a cada requisição). Na tela, aparece num cartão genérico até a lacuna 10. Intermediário: imagens ainda caem no próximo provedor (`ErrImagesNeedMCP`) e o assistente com ferramenta ignora as ferramentas, até as lacunas 05 e 07.
- [x] 03. Execução da CLI: argumentos sem ferramentas próprias, MCP por execução, entrada padrão, leitura do stream-json, tempo limite e encerramento da árvore de processos, detecção de cota com "indisponível até" — `RN-06` a `RN-08`, `RN-10`, `CA-05`, `CA-07`, `CA-11`. Pacote `pkg/ai/providers/claudecli` (ainda fora da cadeia): CLI sem ferramentas próprias, hooks desligados, pasta de trabalho vazia por execução, prompt pela entrada padrão, configuração do MCP num arquivo `0600` da execução (nunca na linha de comando), stream-json com deltas, cota (`|<unix>`, `resets 3pm`, padrão 30 min) bloqueia o provedor sem chamar a CLI, login ausente vira erro de autenticação, timeout/cancelamento mata o grupo de processos (Linux) ou a árvore via `taskkill /T` (Windows), e-mail recusado sempre. Testado com CLI simulada (processo auxiliar), sem gastar a assinatura.
- [x] 04. Servidor MCP: registro de execuções (id de 256 bits, validade), só loopback, conjuntos de ferramentas por contexto, recusa fora do contexto, ferramentas de envio com validação — `RN-11` a `RN-14`, `CA-04`, `CA-06`. Pacote `internal/mcpserver` com o SDK oficial (`go-sdk` v1.9.1, Streamable HTTP sem estado) em `/api/v1/mcp`, antes do gzip; identificador da execução no cabeçalho `X-KuraNAS-MCP-Run` (nunca na URL, que vai para o log do gin); recusa por origem não loopback pelo endereço real da conexão (403), provedor desligado (503), execução inexistente/encerrada/expirada ou sem toolset (404); servidor montado por requisição só com o toolset do contexto; envio só de itens do lote. Testado com o cliente MCP do SDK (recusa entre contextos, resultado inválido recusado) e varredura do applog e do log do gin sem o identificador. Fica respondendo 503 até a lacuna 02 ligar o provedor.
- [x] 04.1. Toolset genérico de tarefas por execução (`get_task` devolve instruções e dados — com a imagem quando houver —, `submit_result` valida pelo validador da função) e lote do provedor `claude_cli` (divide em execuções de até `batch_size`, uma execução da CLI por parte, resposta de cada pedido = JSON enviado); pedido avulso com imagem passa a usar um lote de um — `RN-05`, `RN-09`, `RN-11`, `RN-13`. Toolset `get_task`/`submit_result`/`list_tasks` por função (música e imagem registrados), entrada sem caracteres invisíveis/de controle e entre delimitadores com nonce por execução, `submit_result` validado por `music.ValidateArtistClustersResult` e `image.ValidateClassificationResult` (mesmo parse dos chamadores); provedor divide em partes de `batch_size`, uma execução da CLI por parte, cota bloqueia as partes seguintes, `End` sempre; resultados aceitos antes de uma falha da execução são aproveitados e só os que faltam recebem o erro.
- [ ] 05. Imagens pelo lote: backfill entrega a página como lote; contexto MCP de imagem (obter imagem, enviar classificação) — `RN-05`, `RN-09`, `CA-03`.
- [ ] 06. Música pelo lote: agrupamento de artistas pelo contexto MCP de música (listar artistas do lote, enviar agrupamento) — `RN-05`, `RN-09`, `CA-02`.
- [ ] 07. Assistente pela sessão da CLI: sessão por conversa (retomar ou abrir com histórico), transmissão para o SSE existente, MCP só de consulta — `RN-15` a `RN-17`, `CA-08`.
- [ ] 08. Testar, situação e dependência: `POST /ai/providers/claude_cli/test`, `GET .../status`, `claude` em `/configuration/dependencies` — `RF-02`, `RF-03`, `RF-05`, `CA-01`.
- [ ] 09. E-mail fora do provedor CLI comprovado por teste pela cadeia real — `RN-04`, `CA-09`; nenhum segredo em log — `RN-10`, `CA-10`.

### Web
- [ ] 10. Cartão "Claude Code (assinatura)" em Configurações → IA com os campos, funções permitidas, "Testar" e situação — `RF-01` a `RF-03`.

### Verificação
- [ ] 11. Fluxo no backend local com a CLI real logada (consome um pouco da assinatura): testar, playlists, imagens, assistente, recusas do MCP, e-mail pendente.

## Decisões do dono
- 🚫 28-D1, 28-D2, 28-D3 — na spec.
