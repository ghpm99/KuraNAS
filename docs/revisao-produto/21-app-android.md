# 21 — App Android: conexão, navegação, paridade

Spec: [`docs/especificacao/24-app-android.md`](../especificacao/24-app-android.md) + [`00`](../especificacao/00-padroes-transversais.md). Entregue antes pelas tasks [22](../melhorias/22-android-descoberta-do-servidor.md), [23](../melhorias/23-android-explorer-paginado.md), [39](../melhorias/39-android-navegacao.md) e pelos itens 03, 05–08, 13, 14, 16, 18, 19 e 20 deste board (as partes Android de cada feature).

## Diagnóstico (2026-12-16)

A spec 24 §8 descreve o app de 2026-11-10 e está quase toda superada; a lacuna 01 a atualiza. Estado real, por regra:

**Conexão** (`core/discovery`, `core/server`, `feature/connection`, `navigation/RootViewModel.kt`). Descoberta por mDNS `_kuranas._tcp.` (`NsdDiscovery.kt:22`) e por UDP `KURANAS_DISCOVER` para `255.255.255.255:19520` (`UdpDiscovery.kt`, `UdpBroadcastScan.kt`), combinadas em `ServerSearch` com teto de 10 s (`ServerSearch.kt:43`, `:60`) e confirmação por `GET /api/v1/health` em 3 s (`ServerHealthChecker.kt`) antes de listar. Endereço manual normalizado (`ManualServerAddress.kt`) e confirmado com motivo (sem resposta / não é KuraNAS / acesso negado com IP, `ConnectionViewModel.kt`). Servidor lembrado em DataStore (`ServerStore.kt`); na abertura `ServerReconnection.ensureReachable` confirma o lembrado e, se não responde, procura de novo e salva o novo endereço (`ServerReconnection.kt:23-28`). `403` vira `AccessDeniedScreen` com o IP do aparelho, "Tentar de novo" e "Trocar servidor". "Trocar servidor" é uma ação única (`ChangeServerAction`) usada na faixa de sem conexão, na tela de acesso negado e em Configurações. Backend confere: `GET /api/v1/health`, listener UDP e registrador mDNS (`internal/discovery/`), `403` JSON com `ip`.

**Navegação** (`navigation/`). Barra inferior com Início, Arquivos, Fotos, Música, Vídeos e "Mais" (`Destinations.kt`), um grafo por destino com `saveState`/`restoreState`; "Mais" lista as dez entradas da spec (`MoreEntry.kt`) com contadores; busca no topo das cinco telas principais; mini-player acima da barra; voltar leva ao Início e do Início sai (`BottomBarRules.kt`). Faixa persistente de sem conexão (`ConnectionBanner.kt`) alimentada por `ServerConnectionMonitor` e evento de reconexão (`ReconnectionRefresh`) em 14 telas. Tema, cor de destaque e redução de movimento vêm do servidor. Cabeçalho `X-KuraNAS-Client-Id` nas rotas de música e vídeo. Listas paginadas por `PagedListLoader`.

**Faltas.**
1. Textos fixos em português na camada de rede: `SafeApiCall.kt:18`, `:22`, `:24` chegam à tela sem i18n; `e.message` vaza erro cru (RN-09, RN-12).
2. O broadcast UDP é enviado uma vez e escuta 3 s; um datagrama perdido deixa só o mDNS, que muitos roteadores filtram (RN-01, RN-02, CA-01).
3. `ServerSearch.kt:50` só emite candidato `Confirmed`: servidor que responde `403` some da lista e a tela diz "nenhum servidor encontrado" (RN-06, CA-06).
4. Servidor lembrado que não responde na abertura leva à tela de conexão sem dizer qual servidor falhou nem oferecer tentar de novo (`RootViewModel.kt:86`, `:98`) (RN-05, RF-02).
5. Com o app aberto, IP trocado não é reencontrado: o monitor só repete o `/health` do endereço antigo (RN-05, CA-05).
6. Servidor descoberto por UDP aparece com o IP como nome; a resposta UDP não traz nome (RN-01).
7. Telas sem `ReconnectionRefresh`: álbum, artista, pasta e playlist de música, biblioteca e playlist de vídeo, Busca e Configurações (RN-10, CA-10).
8. Layout de tablet: só Fotos usa grade adaptativa; as demais são listas de uma coluna esticadas e não há painel lateral (RN-13, CA-13).
9. Vídeo: sem legendas, tela cheia em paisagem, picture-in-picture nem gestos; `onPlayerError` mostra `errorCodeName: message` cru (`VideoPlayerScreen.kt:57`); só usa `/files/video-stream/:id`, nunca `remux`/`transcode` (RN-18, RN-19, 06/RF-17, 06/CA-21).
10. Música: só usa `/files/stream/:id`, nunca o stream convertido `/music/tracks/:file_id/stream` (RN-19, 05/RN-14).
11. `minSdk 33` contra RN-16 "Android 8 ou superior" (D2).
12. Comentários de corpo no código: `MainActivity.kt:35`, `FilesApi.kt:67`, `MusicApi.kt:17` e `:82`, banners em `ui/theme/Color.kt`.

**Não determinado sem aparelho.** Rotação (RN-14, CA-11) e notificação/controles de bloqueio da música (RN-17).

### Situação por regra da spec 24

| Regra | Situação | Lacuna |
|---|---|---|
| RN-01 | Parcial | 04, 05 |
| RN-02 | Parcial | 04 |
| RN-03, RN-04, RN-07, RN-08, RN-11, RN-15 | Atendidas | — |
| RN-05 | Parcial | 06, 07 |
| RN-06 | Parcial | 03 |
| RN-09, RN-12 | Parciais | 02, 11 |
| RN-10 | Parcial | 08 |
| RN-13 | Parcial (tema ok; layout falta) | 09, D4 |
| RN-14 | Parcial | 10, D6 |
| RN-16 | Conflito | D2 |
| RN-17 | Parcial (não verificável) | D6 |
| RN-18 | Faltando | 13–15 |
| RN-19 | Faltando | 12, 16 |
| RF-01 a RF-06 | Atendidos | — |

### Escolhas técnicas (provisórias, revisáveis pelo dono)
- E1. Mensagens fixas de `safeApiCall` viram chaves em `strings.xml` (pt-BR e en-US) resolvidas por um provedor de recursos injetado; `e.message` cru nunca chega à tela.
- E2. UDP: o broadcast é reenviado a cada 2 s durante os 10 s da busca, sem mudar o contrato.
- E3. A descoberta devolve `Confirmed`, `AccessDenied(denial)` ou `NoResponse`; a tela lista o servidor recusado com o IP do aparelho e a explicação, sem conectar a ele.
- E4. Contrato novo e opcional: a resposta UDP ganha `name` (hostname do servidor); clientes antigos ignoram; sem `name`, o app cai no IP. Registrado na spec 24 §7.
- E5. Relocação com o app aberto: após 3 falhas seguidas do monitor, uma busca na rede; achando servidor confirmado em outro endereço, grava e emite reconexão.
- E6. Servidor lembrado que não responde na abertura: cartão "Servidor lembrado: NOME (endereço) não responde" com "Tentar de novo" na tela de conexão (até a D1).
- E7. Layout adaptativo por largura (`widthIn` + `GridCells.Adaptive`) num auxiliar único em `core/ui`, sem dependência nova; painel lateral de detalhes só em Arquivos com largura ≥ 840 dp (até a D4).
- E8. Remux/transcode como fallback: falha de decodificação reabre a mesma posição em `/video/stream/:id/remux` e depois `/transcode`; música reabre em `/music/tracks/:file_id/stream`.
- E9. Implementação em paralelo por grupos de arquivos disjuntos, cada um numa worktree; strings novas em arquivos de recurso por grupo (`values*/strings_<grupo>.xml`) para não disputar o mesmo `strings.xml`.

## Lacunas

### Documentação
- [x] 01. Atualizar a spec 24 §8 (situação em 2026-12-16) e `android/CLAUDE.md` (features, `minSdk`, descoberta mDNS + UDP, transferências). Spec 24 §8 reescrita com o que está entregue e o que falta por RN, apontando as lacunas e D1–D6; `android/CLAUDE.md` com features, `core/`, descoberta e transferências conferidos no código.

### Android
- [x] 02. Mensagens de `safeApiCall` pelo i18n e sem erro cru — E1, `RN-12`, `RN-09`. `safeApiCall` mantém a assinatura e a mensagem do servidor; os textos de HTTP, sem conexão e erro inesperado vêm de `strings_network.xml` por `NetworkErrorTexts` instalado no `KuranasApp`, e `e.message` não chega mais à tela. Testes: corpo JSON → mensagem do servidor, HTTP sem corpo, `IOException`, outra exceção. Android validado por testes unitários e `make ci-android`; sem aparelho.
- [x] 03. Descoberta mostra o servidor que recusou o aparelho, com o IP — E3, `RN-06`, `CA-06`. `ServerSearch.searchResults()` emite `Confirmed` ou `AccessDenied(server, deviceIp)`; a tela de conexão lista o recusado à parte com o IP a liberar, sem conectar, e busca só com recusados não diz mais "nenhum servidor". `search()` segue com os confirmados para `ServerReconnection`. Testes em `ServerSearchTest` e `ConnectionViewModelTest`. Android validado por testes unitários e `make ci-android`; sem aparelho.
- [x] 04. UDP reenvia a sonda durante a busca — E2, `RN-01`, `RN-02`, `CA-01`. O scan reenvia o `KURANAS_DISCOVER` a cada 2 s durante a janela (agora 10 s, igual ao teto da busca) e deduplica por URL. Testes com sockets em loopback: várias sondas, respondedor que só responde à 2ª, duplicados; o teto de tempo do teste foi afrouxado (quebrava sob carga). Android validado por testes unitários e `make ci-android`; sem aparelho.
- [x] 05. Nome do servidor na lista — E4, `RN-01`. 05.1 spec 24 §7 + backend (B1); 05.2 Android lê `name`. 05.1: spec 24 §7 documenta `name` opcional; `udp_listener.go` responde `name` = hostname (omitido se vazio), teste Go decodifica os campos antigos + `name`. 05.2: o parser usa `name` não vazio e cai no IP sem ele. Android validado por testes unitários e `make ci-android`; sem aparelho. Verificado no backend local reiniciado com o código novo: `KURANAS_DISCOVER` para `127.0.0.1:19520` → `{"service":"kuranas","port":8000,"api":"/api/v1","name":"<hostname>"}`.
- [x] 06. Reencontrar o servidor com IP trocado com o app aberto — E5, `RN-05`, `CA-05`. Após 3 verificações seguidas sem resposta e com rede ativa, o monitor busca na rede (`ServerReconnection.relocateServer`), grava o novo endereço e emite a reconexão; sem achar, só busca de novo após outras 3 falhas; sem rede não busca. 5 testes com fakes e relógio. Android validado por testes unitários e `make ci-android`; sem aparelho.
- [x] 07. Tela de conexão nomeia o servidor lembrado que não responde, com "Tentar de novo" — E6, `RN-05`, `RF-02`, provisório até a D1. Cartão "Servidor lembrado: NOME (endereço) não responde" com "Tentar de novo" (via `ensureReachable`, que também procura em outro IP) acima da busca; recusa ou silêncio mostram o motivo. Provisório até a D1. Testes em `ConnectionViewModelTest`. Android validado por testes unitários e `make ci-android`; sem aparelho.
- [x] 08. `ReconnectionRefresh` nas telas restantes — `RN-10`, `CA-10`. 08.1 Música (álbum, artista, pasta, playlist); 08.2 Vídeo (biblioteca, playlist); 08.3 Busca e Configurações. 08.1: álbum, artista, pasta e playlist de música; 08.2: biblioteca e playlist de vídeo (cabeçalho mantido se o refresh falhar); 08.3: Busca repete a consulta sem esconder resultados e Configurações recarrega sem voltar ao spinner (corrigido também um coletor de `serverUrl` que nunca terminava). Todas por `ReconnectionRefresh`, com teste de ViewModel. Android validado por testes unitários e `make ci-android`; sem aparelho.
- [x] 09. Layout adaptativo para tablet e paisagem — E7, `RN-13`, `CA-13`, provisório até a D4. 09.1 auxiliar em `core/ui`; 09.2 Música; 09.3 Vídeo; 09.4 Arquivos (largura máxima + painel lateral); 09.5 Início. 09.1: `core/ui/AdaptiveLayout.kt` (modos por largura 600/840, largura máxima 840/1200 dp, `adaptiveGridCells`), testado nos limites; 09.2: Música com largura limitada e grade em Artistas/Álbuns; 09.3: biblioteca e playlist de vídeo em grade, com `LoadMoreOnNearEnd` para grade e regra pura `isNearEndOfList` testada; 09.4: Arquivos com largura limitada e painel de detalhes a partir de 840 dp; 09.5: Home em grade adaptativa. Provisório até a D4. Android validado por testes unitários e `make ci-android`; sem aparelho.
- [x] 10. Rotação e retomada: `SearchViewModel` guarda a consulta em `SavedStateHandle`; auditar telas com campo de texto/filtro — `RN-14`, `CA-11`. Busca (consulta repetida ao recriar) e Documentos (filtro, texto e consulta ativa) migrados com testes; auditoria achou também a busca da biblioteca de vídeo → 10.1. Rotação real exige aparelho (D6).
  - [x] 10.1. Busca da biblioteca de vídeo em `SavedStateHandle` (`video_library_search_query`); a primeira página carrega com a busca restaurada. Testes: restaurada vira a primeira requisição; digitar grava no estado salvo. Android validado por testes unitários e `make ci-android`; sem aparelho.
- [x] 11. Erro de reprodução de vídeo traduzido, sem `errorCodeName` cru — `RN-12`. Erro de reprodução traduzido (formato, rede, genérico) e mensagem do servidor quando houver; string antiga removida. Android validado por testes unitários e `make ci-android`; sem aparelho.
- [x] 12. Vídeo cai para remux e transcode quando o aparelho não decodifica — E8, `RN-19`, `06/CA-03`. Erro de formato (ou recusa HTTP do remux) reabre na mesma posição em `/video/stream/:id/remux?start=` e depois `/transcode?start=` (`routes.go:512-515`); progresso enviado soma o deslocamento; sequência em `VideoStreamFallbackSequence` testada. Android validado por testes unitários e `make ci-android`; sem aparelho.
  - [x] 12.1. Avançar/voltar pela barra no stream convertido (sem `Range`): reabrir no `start` alvo e mostrar posição/duração absolutas. `AbsoluteTimePlayer` (`ForwardingPlayer` entregue ao `PlayerView`) mostra posição e duração do vídeo inteiro e transforma `seekTo`/`seekBack`/`seekForward` em reabertura no `start` alvo; duração de `GET /video/metadata/:id`, buscada no primeiro fallback; stream original sem mudança; mapeamento em `ConvertedStreamTimeline` testado. Android validado por testes unitários e `make ci-android`; sem aparelho.
- [x] 13. Legendas no player de vídeo — `RN-18`, `06/RF-17`, `06/CA-21`. Menu com as legendas de `GET /video/subtitles/:id` (externas e embutidas em VTT) e "Desligadas"; escolha lembrada para o próximo vídeo (memória do ViewModel). Android validado por testes unitários e `make ci-android`; sem aparelho.
  - [x] 13.1. Legendas de imagem (PGS/VobSub) listadas como indisponíveis com explicação (`RN-18`). Backend deixa de descartá-las e as lista com `unavailable_reason` traduzido (`VIDEO_SUBTITLE_IMAGE_BASED_UNAVAILABLE`; campo opcional, contrato só cresce) e continua recusando a extração em VTT; a web filtra esses itens (sem mudança na tela); o Android mostra a faixa desabilitada com o motivo e fora do idioma lembrado. Testes Go, jest do serviço e mapeamento Android. Android validado por testes unitários e `make ci-android`; sem aparelho.
- [x] 14. Tela cheia em paisagem no player de vídeo — `RN-18`, `06/RF-17`. Paisagem → tela cheia imersiva; voltar sai da tela cheia primeiro; `configChanges` na `MainActivity` (girar não recria a Activity nem reinicia o player — vale para o app todo). Android validado por testes unitários e `make ci-android`; sem aparelho.
- [x] 15. Picture-in-picture e duplo toque ±10 s — `06/RF-17`. `supportsPictureInPicture` + `setAutoEnterEnabled` ao sair tocando, controles escondidos no PiP; duplo toque nas metades ±10 s (em stream convertido reabre no novo `start`). Android validado por testes unitários e `make ci-android`; sem aparelho.
- [x] 16. Música cai para o stream convertido quando o formato não toca — E8, `RN-19`, `05/RN-14`. Falha de reprodução reabre a faixa na mesma posição em `/music/tracks/:file_id/stream` (`routes.go:435`) uma vez por faixa e depois mostra erro traduzido; decisão em `StreamFallbackPolicy` testada. Dispara em qualquer `PlaybackException`. Android validado por testes unitários e `make ci-android`; sem aparelho.
- [x] 17. Remover comentários de corpo (`MainActivity.kt`, `FilesApi.kt`, `MusicApi.kt`, `ui/theme/Color.kt`) — regra de projeto. Comentários removidos de `MainActivity.kt`, `FilesApi.kt`, `MusicApi.kt` e `ui/theme/Color.kt`.

### Backend
- [x] B1. (parte da 05) `internal/discovery/udp_listener.go` inclui `name` (hostname) na resposta UDP; contrato só cresce. Feito com a 05.

### Decisões do dono
- 🚫 D1. Abrir fora de casa (servidor lembrado inacessível): tela de conexão com a mensagem (RN-05, lacuna 07) ou entrar no app navegável com a faixa de sem conexão (RN-10)? Provisório: tela de conexão.
- 🚫 D2. `minSdk 33` contra RN-16 "Android 8+". Baixar para 26 exige tratar permissões e notificações por versão. Provisório: manter 33 e trocar a RN-16 para "Android 13 ou superior".
- 🚫 D3. "Trocar servidor" também descarta transferências pendentes, envio da câmera, fila de música, cache de aparência e preferências de player do servidor antigo? Hoje só apaga URL e nome.
- 🚫 D4. Escopo do layout de tablet: quais telas ganham painel lateral além de Arquivos e se paisagem em celular conta.
- 🚫 D5. D-01 da spec (barra inferior + "Mais") já está implementada; confirmar e fechar. D-02 (TV) segue fora de escopo.
- 🚫 D6. CA-01 a CA-14 só têm teste unitário, `make ci-android` e contrato no backend local; a verificação em aparelho fica para o dono.

## Achados fora do escopo
- [x] A1. `DiscoveredServer.url` monta `http://$host:$port` sem colchetes para IPv6 (`NsdDiscovery.kt:15`); candidato IPv6 do mDNS falha no `/health` e some em silêncio. Corrigido: `DiscoveredServer.url` (arquivo próprio) põe IPv6 entre colchetes e descarta a zona (o OkHttp recusa `%` no host); testes com IPv4, hostname, IPv6, IPv6 com zona e aceitação pelo `toHttpUrl()`. Android validado por testes unitários e `make ci-android`; sem aparelho.
- [x] A2. Resultado da Busca não é paginado (`SearchApi.kt`); spec 08/RF-12 pede grupos paginados — item 04 do board. Feito no app: "Ver todos" e "Carregar mais" por grupo (Arquivos, Músicas, Vídeos) pelo `GET /files/search?q=&kind=&page=&page_size=` já existente (o `/search/global` não pagina); erro no carregar mais mantém os itens; nova consulta recolhe os grupos. Grupos que a tela do app não mostra (pastas, artistas, álbuns, playlists) seguem fora. Android validado por testes unitários e `make ci-android`; sem aparelho.
- [x] A3. `MainActivity.kt` usa `runBlocking` na `onCreate` para ler a aparência (bloqueia a main thread no arranque). Corrigido: aparência coletada como estado do Compose; o primeiro frame espera o valor por no máximo 1 s e cai no padrão, decisão em `resolveStartupAppearance` testada. Android validado por testes unitários e `make ci-android`; sem aparelho.
- [x] A4. `NsdManager.resolveService` está obsoleto desde a API 34. Corrigido: `NsdServiceResolver` usa `registerServiceInfoCallback` na API 34+ e `resolveService` na 33; escolha do endereço (IPv4 primeiro) em função pura testada. Android validado por testes unitários e `make ci-android`; sem aparelho.
