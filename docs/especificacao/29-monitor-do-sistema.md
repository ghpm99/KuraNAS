# 29 — Monitor do sistema

Prioridade **P1** · Plataformas: **web**, **backend** · Herda de [00](00-padroes-transversais.md) · Pedido do dono em 2026-12-28 (item 28 do backlog).

## 1. Objetivo

Registrar sozinho as falhas da máquina que afetam o uso (rede, disco, travadas, lentidão) e dizer, depois de uma "queda", o que aconteceu, quando, por quanto tempo e de quem foi a culpa.

## 2. Cenários de uso

- O dono está rolando as fotos e tudo para por 15 segundos. Ele abre o monitor e lê: "17:20:57 — sem rede por 17 s: o cabo ou a placa perdeu o link".
- O disco começa a dar erro. O dono é avisado antes de perder arquivo, com o nome do disco.
- O sistema está lento há dias. O monitor mostra qual tela ou serviço demora e desde quando.
- O servidor amanheceu desligado. O monitor mostra se foi o desligamento programado, uma atualização do Windows ou queda de energia.

Caso que motivou a spec (2026-12-28): o NAS sumiu da rede três vezes em seis minutos, por 10 a 17 s, sem o KuraNAS reiniciar e sem nenhum registro. A causa só pôde ser isolada medindo de outro computador.

## 3. Escopo

Detecção e registro de incidentes de rede, travada, disco, lentidão e desligamento inesperado; leitura dos eventos relevantes do sistema operacional; situação atual; linha do tempo; aviso no sino para o que é grave.

## 4. Fora de escopo

- Corrigir a falha (reiniciar a placa, reparar disco, mudar driver).
- Gráficos contínuos de CPU, memória e temperatura. *(ver D-02)*
- Monitorar outros aparelhos da casa.
- Enviar dados para fora da rede.
- Aviso com o servidor fora do ar: ele não consegue avisar enquanto está desconectado; o incidente aparece quando a rede volta.

## 5. Conceitos

- **Incidente**: uma falha com início, fim (vazio enquanto dura), duração, tipo, gravidade, componente afetado e evidências.
- **Evidência**: a medição ou o evento do sistema operacional que sustenta o incidente.
- **Gravidade**: informação, atenção ou crítico.

## 6. Regras de negócio

### Detecção

- **RN-01** — **Travada**: um relógio interno bate a cada 1 s. Intervalo de 3 s ou mais entre duas batidas é um incidente, com a duração real. Suspensão da máquina, quando informada pelo sistema operacional, não conta como travada.
- **RN-02** — **Rede sem link**: placa de rede física em uso que perde o link é um incidente, com o nome da placa.
- **RN-03** — **Rede isolada**: placa com link, mas o roteador padrão sem responder a 3 verificações seguidas (uma a cada 2 s, por conexão TCP; recusar a conexão conta como resposta), é um incidente distinto de RN-02.
- **RN-04** — As três situações acima nunca se confundem: durante uma travada as verificações de rede não rodam, então a falta de resposta nesse intervalo é atribuída à travada.
- **RN-05** — **Erro de disco**: erro de leitura ou escrita devolvido pelo sistema operacional em uma raiz, e evento de erro, reset ou tempo esgotado de disco, controladora ou sistema de arquivos. Arquivo inexistente ou sem permissão não é erro de disco. Erros repetidos do mesmo disco em 5 min formam um só incidente, com contagem.
- **RN-06** — **Volume ausente**: raiz habilitada que deixa de estar acessível é um incidente até voltar.
- **RN-07** — **Lentidão**: requisição que passa de 2 s até a primeira resposta é registrada com rota (sem parâmetros), duração e quantas requisições estavam em andamento. Repetições da mesma rota em 5 min formam um só incidente. Transmissão, envio, download e respostas de IA não contam.
- **RN-08** — **Desligamento inesperado**: ao iniciar, se a execução anterior não registrou encerramento, há um incidente com o último horário em que o sistema estava vivo. Desligamento programado e atualização do KuraNAS não geram incidente.
- **RN-09** — No Windows, os eventos do log do sistema são lidos a cada 60 s, só os de rede, disco, energia e hardware, a partir do último lido; nada é lido duas vezes nem perdido entre reinícios. Na primeira leitura entram os últimos 7 dias. Eventos a até 30 s de um incidente viram evidência dele. Evento de placa de rede sem link e sem incidente correspondente gera o incidente. Em outros sistemas, ou sem permissão, o monitor funciona sem essa fonte e a tela diz isso.

### Registro

- **RN-10** — Todo incidente vai para o log em arquivo no momento em que é detectado e para o banco. Com o banco indisponível, fica em memória e é gravado quando ele volta, com o horário original.
- **RN-11** — Incidentes nunca são apagados automaticamente.
- **RN-12** — O incidente guarda fatos medidos. O texto não afirma causa que a evidência não sustenta: diz "a placa perdeu o link", não "o cabo está com defeito".
- **RN-13** — Falhas repetidas do mesmo tipo e componente continuam registradas uma a uma; a tela e o aviso as agrupam.

### Custo

- **RN-14** — O monitor não acorda disco em repouso nem lê arquivos do dono para medir. Usa os erros de quem já acessa o disco e os eventos do sistema.
- **RN-15** — Falha do monitor nunca derruba nem atrasa o servidor. Uma fonte que falha é desligada, registrada no log e mostrada como indisponível; as outras seguem.

### Aviso

- **RN-16** — Geram notificação ([15](15-notificacoes-e-jobs.md)): erro de disco, volume ausente e desligamento inesperado, sempre; rede e travada, a partir de 3 incidentes do mesmo tipo em 1 h, no máximo um aviso por tipo a cada 6 h. Lentidão não notifica. O aviso leva ao monitor.

## 7. Requisitos por tela

### Configurações → Sistema → Monitor

- **RF-01** — Situação atual por componente (rede, discos, servidor): normal, com problema agora ou com problema nas últimas 24 h. Fonte indisponível aparece como indisponível, nunca como normal.
- **RF-02** — Lista paginada de incidentes, do mais recente ao mais antigo: horário, duração, o que aconteceu em uma frase, componente e gravidade. Incidente em andamento aparece no topo.
- **RF-03** — Filtros por tipo, gravidade e período.
- **RF-04** — Detalhe do incidente: evidências em ordem de horário, com o texto original do evento do sistema operacional quando houver, e "Copiar detalhes".
- **RF-05** — Resumo do período: quantos incidentes por tipo e o tempo total fora do ar.

## 8. Contrato HTTP

| Método | Rota | Uso |
|---|---|---|
| GET | `/system-monitor/status` | situação por componente e fontes indisponíveis |
| GET | `/system-monitor/incidents` | lista paginada, com filtros |
| GET | `/system-monitor/incidents/:id` | um incidente |
| GET | `/system-monitor/incidents/:id/evidence` | evidências do incidente |
| GET | `/system-monitor/summary` | contagem e tempo fora do ar por tipo no período |

## 9. Estados e erros

- Sem incidentes: "nenhum problema registrado desde <data em que o monitor começou>".
- Fonte indisponível: nome da fonte e motivo traduzido.
- Log do sistema operacional limpo ou rotacionado: a leitura recomeça do evento mais antigo disponível, e a lacuna é registrada.

## 10. Critérios de aceite

Além dos CA de [00](00-padroes-transversais.md) na lista de incidentes:

- [x] **CA-01** — Desconectar o cabo de rede do servidor por 15 s gera um incidente "sem link" com início e duração corretos (tolerância de 2 s), visível quando a rede volta.
- [x] **CA-02** — Com link e sem roteador, o incidente é "rede isolada", e não "sem link".
- [x] **CA-03** — Congelar o processo por 10 s gera uma travada de cerca de 10 s e nenhum incidente de rede.
- [x] **CA-04** — Encerrar o processo à força e iniciar de novo gera "desligamento inesperado"; o desligamento programado não gera.
- [x] **CA-05** — Uma rota que demora 3 s aparece como lentidão, com a rota; dez repetições em 5 min são um só incidente.
- [ ] **CA-06** — Um evento de erro de disco no log do Windows vira incidente e notificação em até 60 s, e reiniciar o KuraNAS não o duplica.
- [x] **CA-07** — Com o banco parado durante um incidente, ele está no log em arquivo e aparece na tela depois que o banco volta, com o horário original.
- [x] **CA-08** — Cinco quedas de rede em 1 h geram cinco registros e um só aviso.
- [ ] **CA-09** — Com o monitor ligado por 1 h sem uso, nenhum disco em repouso é acordado por ele.

CA-01, CA-02, CA-03, CA-04, CA-05, CA-07 e CA-08 foram verificados em 2026-12-28 no Linux, com placa, roteador e banco simulados. Em CA-04, o encerramento testado foi o normal do serviço. Falta no servidor de produção (Windows): CA-06 e a repetição de CA-01 e CA-02 com o cabo real. CA-09 pede 1 h de medição com os discos em repouso.

## 11. Decisões em aberto

- **D-01** — O navegador e o app também registram quando não conseguiram falar com o servidor e enviam isso quando a conexão volta, o que mostra a queda vista de fora? *Provisório: não, primeiro o lado do servidor.*
- **D-02** — Histórico de CPU, memória, temperatura e SMART. *Provisório: fora; entra se os incidentes não bastarem para explicar as falhas.*
- **D-03** — Limites de 3 s para travada e 2 s para lentidão. *Provisório até uso real.*
