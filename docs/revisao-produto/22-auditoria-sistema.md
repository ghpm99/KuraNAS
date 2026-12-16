# 22 — Auditoria do sistema: layout, animações, paginação e requisições

Pedido do dono (2026-12-16): revisar o sistema inteiro atrás do que claramente não funciona — botões que deveriam ser círculos e viram elipses, animações de hover que deslocam o botão (os de navegar entre fotos descem e fogem do clique; hover só pode dar profundidade sutil, nunca mover), scroll infinito repetindo páginas (a mesma foto reaparecendo), layout quebrado e requisições que não funcionam — de preferência vendo o render.

Normas: [`00-padroes-transversais.md`](../especificacao/00-padroes-transversais.md) (listas paginadas, estados, erros, logs) e as specs de cada feature.

## Diagnóstico (2026-12-16)

Três varreduras estáticas com o backend local e o frontend de desenvolvimento rodando (chamadas GET à API, logs do Vite e do backend). O render no navegador headless depende de bibliotecas do sistema (`libnss3`, `libnspr4`) ainda não instaladas; a passada visual entra como lacuna 13.

**Animações.** O botão anterior/próximo do visualizador de fotos (`ImageViewerModal.module.css:75-79` e `:177-188`) é centrado com `transform: translateY(-50%)`; a regra de hover compartilhada troca o `transform` por `translateY(-1px)`, o botão perde a compensação e desce ~22 px — foge do clique e oscila. O mesmo padrão de mover no hover aparece em cards de vídeo, itens da busca global, coleções de imagens, recentes da Home e no botão de play dos cards de música (`translateY(8px)` → `0`); vários botões crescem até `scale(1.1)`.

**Círculos.** Nenhum círculo usa `width/height: 100%`, mas vários de tamanho fixo ficam sem `flex: none` dentro de linhas flex e encolhem só na largura ao lado de texto longo (botões de ação e de play das listas de vídeo, marca da sidebar, amostras de cor, legenda do mapa do aspirador, avatar de artista). Alguns alvos de toque têm 30 px.

**Paginação.** A galeria de imagens pagina por keyset correto (cursor com microssegundos, mesmas colunas e direção do `ORDER BY`, desempate por `file_id`); percorrida página a página no backend local, sem repetição. A foto repetida vem do visualizador: `useImageContent.ts:118-120` anexa a foto pedida pela URL à lista mesmo depois que a paginação já a trouxe, e ela aparece duas vezes no filmstrip e na navegação. Playlists de música e faixas de playlist ordenam sem desempate único com `OFFSET` (podem repetir ou pular entre páginas).

**Requisições.** O roteador de produção não decodifica `%2F` nos parâmetros (`app.go` usa `gin.Default`; a configuração de raw path só existe no roteador de teste), então abrir qualquer pasta em Música → Pastas dá 404, assim como artista/álbum/gênero com `/` no nome. O CORS não aceita `PATCH` (preferências do aspirador falham com a web em outra origem). A detecção do ffmpeg grava "não instalado" no cache por 30 s quando o `-version` estoura 3 s. O estado vazio do player responde 404 e registra `ERROR` com stack a cada cliente novo. Metadados de faixa vazam chaves Go sem tag JSON (`ID`, `FileId`, `Path`, `CreatedAt`). Datas opcionais do `FileDto` chegam como objeto `{Value, HasValue}` e o tipo da web diz `string`. `cover_video_id` da playlist difere entre o cabeçalho e a seção.

### Escolhas técnicas (provisórias, revisáveis pelo dono)
- E1. Hover de botão: só sombra, borda e brilho, ou `scale` ≤ 1.03 com `transform-origin: center`; nunca `translate` nem `top`. Botão centrado por `transform` mantém o mesmo `transform` no hover.
- E2. Círculo de tamanho fixo: `flex: 0 0 auto` + `aspect-ratio: 1`; alvo de toque mínimo de 32 px.
- E3. Listas por `OFFSET`: todo `ORDER BY` termina numa coluna única.
- E4. Estado de player inexistente continua 404 (contrato igual), registrado como recusa esperada sem `ERROR` nem stack (`00/RN-42`).
- E5. Chaves JSON dos metadados de faixa: o `json:"-"` some só se nenhum cliente lê as chaves PascalCase (conferir web, os dois Android e o plugin); senão ganham tag snake_case mantendo o valor.

## Lacunas

### Web
- [x] 01. Botões anterior/próximo do visualizador de fotos não se movem no hover — E1. `.navButton` centrado por `top: 0; bottom: 0; margin-block: auto` (sem `transform`); hover dos botões do visualizador só com sombra. Verificado no render (Chromium headless, 1440×900, visualizador aberto na galeria): os dois botões 46×46 ficam em x=39/999, y=445,3 antes e depois do hover.
- [x] 02. Demais hovers que deslocam ou crescem demais (cards de vídeo, busca global, coleções, recentes da Home, cards de música, controles do player de vídeo) — E1. Hover com sombra no lugar de `translateY` em cards de vídeo, itens relacionados, busca global, coleções e recentes da Home; play dos cards de música com opacidade e `scale(0.9→1)`; escalas acima de 1,03 reduzidas (controles do player de vídeo, faixas, cabeçalho de categoria, player global).
- [x] 03. Círculos de tamanho fixo sem encolher e alvos de toque de 30 px — E2. `flex: 0 0 auto` + `aspect-ratio: 1` nos círculos fixos (botões de ação e play das listas de vídeo, marca da sidebar, amostras de cor, legenda do aspirador, avatar das bibliotecas, avatar de artista); botões de 30 px passam a 32 px.
- [x] 04. Visualizador de fotos sem a foto repetida quando a página que a contém é carregada. A foto pedida pela URL só entra na lista do visualizador se o `file_id` ainda não foi carregado (`appendRequestedImageIfMissing`); itens do provider deduplicados por `file_id` caso páginas se sobreponham. Testes do helper e do provider com `apiBase` mockado.
- [x] 05. Tipos das datas opcionais do `FileDto` e `useMediaOpener` repassando objeto como string. `OptionalDate` (`{Value, HasValue}`) como tipo de `deleted_at`, `last_interaction` e `last_backup`; `readOptionalDate` em `shared/utils`; `useMediaOpener` e adaptadores repassam o objeto ou `emptyOptionalDate` em vez de `''`.
- [x] 06. `100vw` em painéis (detalhes de vídeo, busca global) que causa rolagem horizontal com barra vertical. Painel de detalhes do vídeo e busca global usam `100%`; os `min(N, 100vw)` dentro de Drawers ficaram (com `100%` a largura colapsa).

### Backend
- [x] 07. Roteador de produção com raw path: pasta, artista, álbum e gênero com `/` deixam de dar 404 em Música. `newProductionRouter` aplica `configureEncodedPathParams` (o mesmo do roteador de teste) e o `app.go` passa a usá-lo; teste pelo caminho de produção recebe `/home/music/AC/DC` decodificado (404 sem a correção).
- [x] 08. CORS aceita `PATCH`. `AllowMethods` com `PATCH` e `HEAD`; teste de preflight falha sem a correção.
- [x] 09. Playlists e faixas de playlist com desempate único no `ORDER BY` — E3. Desempate único em playlists (`p.id`), faixas de playlist (`pt.id`), álbuns, músicas por álbum/artista/gênero (`hf.id`), duplicados e log paginado; varredura de todos os `.sql` com `OFFSET` listou o resto como já correto. Testes Postgres cobrem cada id uma vez com `page_size=1` (não reproduzem o bug antigo: o planner devolveu ordem estável).
- [x] 10. Detecção de dependências: timeout do probe não vira "não instalado" no cache. Timeout do probe vira detecção inconclusiva: mantém a última detecção conclusiva, sem histórico tenta de novo com 10 s, e resposta inconclusiva não vai para o cache; binário ausente segue "não instalado". Contrato igual.
- [x] 11. Estado vazio do player de música e de vídeo sem `ERROR` com stack — E4. `sql.ErrNoRows` no estado de player de música e de vídeo responde o mesmo 404 sem `ERROR` nem stack; erro real de banco passa a 500 com stack (antes também virava 404). Testes capturam o log.
- [x] 12. Chaves PascalCase nos metadados de faixa — E5; `cover_video_id` igual no cabeçalho e na seção de playlists. Metadados de faixa com tags `id`, `file_id`, `path`, `created_at` (nenhum cliente lia as PascalCase: web, os dois Android e plugin conferidos); cabeçalho da playlist calcula a capa pela mesma regra da seção (primeiro item por `order_index`), teste Postgres compara os dois.

### Visual
- [ ] 13. Passada por todas as telas renderizadas (Chromium headless, desktop e celular) atrás de layout quebrado; cada achado vira sub-item. Chromium headless do cache do Playwright funcionando (dono instalou `libnss3`/`libnspr4`); script em `/tmp/.../scratchpad/audit/`. Primeiro achado: título do mês na galeria "Dezembro De 2026" (o "de" em maiúscula).
  Passada 1 (2026-12-16, 49 rotas × desktop 1440×900 e celular 390×844, screenshots em `scratchpad/audit/pass1/`): sem overflow horizontal, sem página repetida no scroll infinito (Notificações 402/402 únicos, Tarefas, Documentos, Favoritos, Arquivos), sem erro de rede além do estado vazio do player.
  - [ ] 13.1. Acentos ausentes em ~105 valores de `pt-BR.json` ("Inicio", "Navegacao", "Series", "Albuns", "Nao foi possivel"…), Title Case em ~45 rótulos ("Atualizar Dados", "Criar Playlist"), "Tira off/on" no visualizador e asterisco duplicado em "Nome da Atividade * *" (`ACTIVITY_NAME_LABEL` já traz `*`).
  - [ ] 13.2. Chaves cruas (`NAV_*`, `SEARCH_PLACEHOLDER`) visíveis por ~2 s ao abrir qualquer rota: o provider de i18n renderiza antes de `GET /configuration/translation` responder.
  - [ ] 13.3. Números e datas fora do locale: tamanhos com ponto decimal (`formatSize` e afins com `toFixed`), "6 hours ago" intermitente (data relativa lê `document.documentElement.lang`, que fica `en-US` enquanto as configurações carregam).
  - [ ] 13.4. `text-transform: capitalize` gerando "Dezembro De 2026" (grupo de mês e scrubber da galeria) e "Sem Chave De API" (chip de provedores de IA); placeholder cortado sem reticências (busca da galeria, busca de Configurações); estado vazio de Aplicativos em duas colunas.
  - [ ] 13.5. Home: "Ver todos" quebra em duas linhas; cards de Recentes quebram nome e caminho no meio da palavra (grade fixa de duas colunas).
  - [ ] 13.6. Celular: botão "Localizar pelo caminho" de Arquivos deformado (26×37); cabeçalho de Música espreme "Enviar para outra pasta…" em 4 linhas e a busca vira pílula de 20 px de altura; botões de Documentos cortados/quebrados; ações de envio de Música alinhadas diferente de Imagens e Vídeos no desktop.
  - [ ] 13.7. Avisos do React: chave repetida em `AnalyticsIndexingHealth` (`key={recentError}`), `<li>` dentro de `<li>` em Pastas e Playlists de Música.
  - [ ] 13.8. `PUT /music/player-state/` disparado em toda carga de rota, gravando estado vazio para cliente novo.
  - [ ] 13.9. Notificações repetidas ("Atualização do sistema disponível", "Atualização do yt-dlp") — investigar deduplicação no backend.
  - [ ] 13.10. Pluralização: "1 pastas" e afins (`t()` só interpola) — `Intl.PluralRules` com chaves `_ONE`/`_OTHER`; depois da 13.1 (mesmos arquivos de tradução).
  - [ ] 13.11. Home: o rótulo do tipo no ícone dos Recentes quebra no meio da palavra ("Texto simple / s").
  - [ ] 13.12. Home: "Continuar ouvindo" sem fila mostra um bloco cinza vazio (esqueleto que não termina?) em vez do estado vazio.
  - [ ] 13.13. Home, "Fotos recentes": nome e data em texto branco sobre a miniatura ficam ilegíveis em fotos claras (amarelo, ícone branco de arquivo) — falta um véu escuro/gradiente consistente atrás da legenda.
  - Não corrigido de propósito: `<input type="date">` segue o idioma do navegador (mm/dd/yyyy no headless em inglês); abas em dois estilos (Arquivos/Notificações vs. pílulas) e título 20 px mais baixo em Documentos/Capturas ficam como D3.

### Decisões do dono
- 🚫 D1. A spec 06/08 cita `GET /video/library/search` e `/video/catalog/section/:section`, que não existem; a web usa `/video/playlists/search` e `/video/playlists/section/:section`. Implementar as rotas citadas ou corrigir a spec?
- 🚫 D3. Padronizar abas (sublinhadas em Arquivos e Notificações, pílulas no resto) e a altura do título (Documentos e Capturas 20 px abaixo das demais): qual padrão vale?
- 🚫 D2. Listas por `OFFSET` sobre dados que mudam durante a rolagem (jobs, árvore de arquivos, documentos, vídeos, álbuns e pastas de imagem) deslocam quando entram itens novos; trocar por keyset é decisão de desenho por rota.
