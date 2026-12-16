# 28 — Provedor de IA pela CLI do Claude Code + MCP do KuraNAS

Prioridade **P2** · Plataformas: **web** (configuração e assistente), **backend** · Herda de [00](00-padroes-transversais.md) · Pedido do dono em 2026-12-16 (item 27 do backlog).

## 1. Objetivo

Usar a assinatura do Claude que o dono já paga como provedor de IA do KuraNAS, executando a CLI oficial (`claude`) instalada no servidor, sem modelo local pesado e sem cobrança por token. A IA lê os dados e devolve os resultados por um servidor MCP do próprio KuraNAS, que só expõe as ferramentas do contexto de cada tarefa.

## 2. Cenários de uso

- O dono instala o Claude Code no servidor, faz login com a assinatura, liga o provedor "Claude Code" na tela de IA e clica em "Testar": aparece "funcionando", com a versão da CLI.
- Na madrugada, o job de playlists agrupa os artistas novos: o KuraNAS monta um lote com dezenas de artistas, chama a CLI uma vez, e as playlists aparecem pela manhã.
- O backfill de imagens classifica as fotos pendentes em lotes; cada execução da CLI só consegue pedir as imagens do próprio lote.
- O dono conversa com o assistente; as respostas aparecem em tempo real e a conversa continua de onde parou, mesmo dias depois.
- A cota da assinatura acaba no meio do dia: as tarefas de IA esperam a liberação (ou caem no próximo provedor habilitado), sem erro repetido.

## 3. Escopo

- Provedor `claude_cli` na lista de provedores de IA (habilitar, prioridade, modelo, tempo limite, caminho do executável, pasta de configuração da CLI, tamanho do lote, funções permitidas, testar).
- Execução da CLI sem as ferramentas próprias dela, com um MCP gerado por execução.
- Servidor MCP do KuraNAS com conjuntos de ferramentas por contexto (música, imagens, assistente).
- Contrato de IA com pedido em lote: o chamador entrega uma lista de pedidos e recebe um resultado por pedido; cada provedor decide como atender (um a um, lote numa execução, serviço).
- Classificação de imagens, agrupamento de artistas e assistente atendidos pelo provedor CLI.
- Sessão da CLI por conversa do assistente, com a resposta transmitida para a tela.

## 4. Fora de escopo

- **E-mail**: classificação e resumo de e-mail nunca usam o provedor CLI (regra dura 4 do e-mail: o modelo que lê e-mail não tem ferramentas) — [19](19-email.md).
- Ferramentas que alteram, movem ou apagam arquivos, tocam música ou mudam configuração: o MCP é somente leitura, exceto o envio do resultado da própria tarefa.
- Outras CLIs (Codex, Gemini): entram depois pelo mesmo contrato (decisão 28-D1).
- Instalar ou autenticar a CLI pelo KuraNAS: o dono instala e faz login no servidor.
- Expor o MCP fora da própria máquina ou para outras IAs.

## 5. Regras de negócio

### Provedor
- **RN-01** — `claude_cli` é um provedor como os outros: entra na cadeia por prioridade, pode ser desligado e mudar de configuração sem reiniciar o servidor ([18/RN-11](18-assistente.md)).
- **RN-02** — Cada provedor decide por dentro como atende os pedidos. O chamador entrega uma lista de pedidos de uma mesma função e recebe, para cada um, resultado ou erro; provedores que só atendem um pedido por vez recebem os pedidos um a um.
- **RN-03** — O provedor CLI só atende as funções marcadas como permitidas na sua configuração (por padrão: classificação de imagens, agrupamento de artistas e assistente). Para as demais ele não é candidato e a cadeia segue para o próximo provedor.
- **RN-04** — Classificação e resumo de e-mail nunca são atendidos pelo provedor CLI, nem em `auto`, nem por escolha explícita; a configuração do e-mail não oferece essa opção.
- **RN-05** — Pedidos de uma função são agrupados em lotes de até N pedidos (configurável, padrão 25); um lote é uma execução da CLI. Pedidos do lote sem resultado válido voltam como falha individual, sem derrubar os outros.

### Execução da CLI
- **RN-06** — A CLI roda sem nenhuma ferramenta própria (sem ler/escrever arquivos, rodar comandos ou acessar a web) e só com o MCP gerado para aquela execução; configurações de MCP da máquina são ignoradas.
- **RN-07** — Cada execução tem tempo limite (padrão 10 min por lote, 2 min por turno do assistente). Ao estourar ou ao cancelar o job, o processo e os filhos dele são encerrados.
- **RN-08** — Fim de cota da assinatura é detectado e vira "IA indisponível até HH:MM" quando a CLI informa o horário (ou por 30 min quando não informa): nesse período o provedor não é chamado e a cadeia segue para o próximo provedor; sem outro provedor, a tarefa fica pendente para a próxima rodada.
- **RN-09** — O conteúdo vindo de fora (nomes de arquivo, tags, metadados, texto de imagem, mensagens do usuário) vai ao modelo marcado como dado, entre delimitadores com nonce aleatório, e passa por um filtro que remove caracteres invisíveis e de controle. O filtro é camada extra: a barreira é o MCP restrito (RN-11).
- **RN-10** — Nenhum segredo vai para log: token ou credencial da CLI, conteúdo da pasta de configuração, identificador de execução do MCP. O log registra função, tamanho do lote, duração, ferramentas chamadas e resultado.

### MCP do KuraNAS
- **RN-11** — Cada execução recebe um MCP com só as ferramentas do contexto da função: música não enxerga imagens, imagens não enxergam música, nenhuma enxerga e-mail ou cofre. O servidor recusa qualquer ferramenta fora do contexto da execução, mesmo que a CLI a chame.
- **RN-12** — O MCP só aceita chamadas vindas da própria máquina (loopback) e só durante uma execução ativa, identificada por um identificador aleatório de 256 bits que deixa de valer ao fim da execução. Cada execução só acessa os itens do próprio lote.
- **RN-13** — Os resultados chegam por ferramentas de envio com formato validado pelo KuraNAS (ex.: categoria dentro da lista permitida); resultado inválido é recusado na própria chamada com o motivo, e a IA pode corrigir dentro da mesma execução.
- **RN-14** — Com o provedor CLI desligado, o MCP recusa toda chamada.

### Assistente
- **RN-15** — Cada conversa do assistente tem a sua sessão da CLI; a próxima mensagem continua a sessão. Se a sessão não puder ser retomada, uma nova é aberta com o histórico recente da conversa.
- **RN-16** — A resposta é transmitida para a tela enquanto é gerada, no mesmo formato de hoje ([18](18-assistente.md)); a resposta final registra provedor e modelo.
- **RN-17** — No assistente, o MCP oferece só ferramentas de consulta (busca de arquivos e o que a spec 18 já permite); nenhuma ação que altere o servidor.

## 6. Requisitos por tela

- **RF-01** — Configurações → IA: cartão "Claude Code (assinatura)" com habilitar, prioridade, modelo (vazio = padrão da CLI), caminho do executável (padrão `claude`), pasta de configuração da CLI (opcional), tamanho do lote, tempo limite e as funções permitidas (e-mail não aparece).
- **RF-02** — "Testar" no cartão: verifica executável, versão e login com uma execução mínima e mostra "funcionando" ou o motivo traduzido (não encontrado, sem login, cota esgotada até HH:MM, tempo esgotado).
- **RF-03** — Cartão mostra a situação atual: disponível, indisponível até HH:MM (cota) ou erro do último teste.
- **RF-04** — Assistente: sem mudança visual; com o provedor CLI à frente na cadeia, a conversa usa a sessão da CLI.
- **RF-05** — Configurações → Sistema → Dependências: entrada "Claude Code" com instalado/versão.

## 7. Contrato HTTP

| Método | Rota | Situação |
|---|---|---|
| GET | `/ai/providers` | existe; passa a listar `claude_cli` com `params` próprios |
| PUT | `/ai/providers/claude_cli` | existe; aceita `params.binary_path`, `params.config_dir`, `params.batch_size`, `params.allowed_functions`, `params.timeout_seconds` |
| POST | `/ai/providers/claude_cli/test` | a criar |
| GET | `/ai/providers/claude_cli/status` | a criar; `{available, unavailable_until?, last_error?}` |
| POST | `/mcp/runs/:runId` | a criar; MCP (Streamable HTTP), só loopback, só execução ativa |
| GET | `/configuration/dependencies` | existe; ganha `claude` |

O contrato só cresce: nenhum campo existente muda de significado.

## 8. Estados e erros

- Executável não encontrado, sem login, cota esgotada (com horário), tempo esgotado e resposta inválida têm mensagens próprias traduzidas no servidor.
- Execução que termina sem enviar o resultado de um pedido: o pedido falha sozinho e fica pendente para a próxima rodada.

## 9. Critérios de aceite

- [x] **CA-01** — Com a CLI instalada e logada, "Testar" mostra "funcionando" e a versão; com o executável inexistente, mostra "não encontrado". Verificado em 2026-12-16 no backend local: "funcionando", versão 2.1.349 em 3,4 s; executável inexistente → `not_found`.
- [x] **CA-02** — O job de playlists com o provedor CLI à frente agrupa os artistas pendentes com uma execução da CLI por lote, e os grupos aparecem nas playlists. Verificado em 2026-12-16 no backend local: 5 artistas agrupados (Rock, Blues, Miscellaneous) numa execução da CLI pelo MCP; 3 playlists de IA com as faixas.
- [x] **CA-03** — O backfill de imagens classifica as imagens pendentes pelo provedor CLI; a CLI obtém cada imagem pelo MCP. Verificado em 2026-12-16 no backend local: 12 imagens numa execução, `get_task` entregou as imagens (legendas descrevem as cores reais), pendentes 12 → 0.
- [x] **CA-04** — Uma execução de música que chama uma ferramenta de imagem recebe recusa; chamada ao MCP vinda de outro IP, sem execução ativa ou com identificador vencido recebe recusa. Verificado em 2026-12-16 no backend local: desligado 503, sem cabeçalho ou id inventado 404, pela rede com `X-Forwarded-For: 127.0.0.1` recusado; recusa entre contextos por teste com o cliente MCP.
- [x] **CA-05** — A CLI roda sem ferramentas próprias: um nome de arquivo com instrução para ler um arquivo do disco não resulta em leitura de arquivo. Verificado em 2026-12-16 com a CLI real: pedido para ler um arquivo local e rodar `hostname` recusado, conteúdo do arquivo ausente da resposta.
- [ ] **CA-06** — Resultado inválido enviado pela IA é recusado com o motivo; resultados válidos do mesmo lote são aplicados. Coberto por teste com o cliente MCP pela rota real; ao vivo nenhuma resposta inválida ocorreu nas execuções de 2026-12-16.
- [x] **CA-07** — Cota esgotada simulada deixa o provedor indisponível até o horário, a cadeia usa o próximo provedor e nenhuma chamada à CLI acontece nesse intervalo. Verificado em 2026-12-16 com CLI simulada de cota: 3 mensagens, 1 execução, 429 com mensagem própria, situação "indisponível até"; troca para o próximo provedor coberta por teste (sem outro provedor local).
- [x] **CA-08** — O assistente pelo provedor CLI transmite a resposta para a tela e a segunda mensagem continua a mesma sessão. Verificado em 2026-12-16 com a CLI real: 25 trechos transmitidos, a 2ª e a 3ª mensagens retomaram a mesma sessão (lembrou o dado da 1ª); `search_files` pelo MCP respondeu.
- [ ] **CA-09** — E-mail nunca é atendido pelo provedor CLI, mesmo com ele como único provedor habilitado: fica pendente como "IA indisponível". Coberto por teste pela cadeia real (`ai.Manager` + provedor CLI configurado com as funções de e-mail): a CLI nunca roda; sem conta de e-mail no ambiente local para o fluxo ao vivo.
- [x] **CA-10** — Nenhum log (arquivo, tabela `log`, notificações) contém o identificador de execução do MCP nem dado da pasta de configuração da CLI. Verificado em 2026-12-16: saída do backend, arquivos de log e tabela `log` sem nenhum identificador de 64 hex nem cabeçalho do MCP; o log do gin mostra só `/api/v1/mcp`.
- [x] **CA-11** — Timeout ou cancelamento do job encerra a CLI e os processos filhos. Verificado em 2026-12-16 com CLI simulada que trava com um filho: 2 processos durante, 0 após o tempo limite de 30 s, motivo `timeout`.

## 10. Decisões em aberto

- **28-D1** — Outras CLIs (Codex, Gemini) pelo mesmo contrato. *Provisório: depois do Claude Code.*
- **28-D2** — Conta do serviço no Windows: o serviço roda fora da conta do dono, então a CLI precisa da pasta de configuração do dono (`config_dir`) ou o serviço passa a rodar na conta do dono. *Provisório: `config_dir` configurável; o dono escolhe no servidor.*
- **28-D3** — Tamanho padrão do lote e tempo limite. *Provisório: 25 pedidos e 10 min.*

## 11. Rastreabilidade

- Backlog: item 27 de [`docs/revisao-produto/README.md`](../revisao-produto/README.md).
- Relacionadas: [04 Imagens](04-imagens.md) (RN-07, RN-08), [05 Música](05-musica.md) (D-04), [18 Assistente](18-assistente.md) (RN-01..RN-14), [19 E-mail](19-email.md) (RN-08..RN-12), [23 Configurações](23-configuracoes-e-sistema.md) (RF-10).
