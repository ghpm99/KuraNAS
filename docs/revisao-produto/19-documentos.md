# 19 — Documentos

Spec: [`docs/especificacao/07-documentos.md`](../especificacao/07-documentos.md) + [`00`](../especificacao/00-padroes-transversais.md). Entregue antes pelas tasks [44](../melhorias/44-documentos-biblioteca-backend.md), [45](../melhorias/45-documentos-tela-web.md) e [46](../melhorias/46-documentos-android.md).

## Diagnóstico (2026-12-15)

**Backend** (`internal/api/v1/documenttext/`, rotas `routes.go:812-823`). Lista, contagem, busca, estado de indexação, texto e reindexar existem, um `.sql` por consulta, desempate por `id`, `has_next` por `LIMIT n+1`, filtros inválidos com 400 traduzido, 500 traduzido com stack. Extração em segundo plano com limites (RN-04), busca sem acento/caixa com todos os termos e nome antes de conteúdo (RN-06). Faltam: OCR (RN-05); logs de erro sem método, rota e status (00/RN-42); busca ignora `sort`/`order` sem 400 e limita `page_size` a 50 (00/RN-52, RN-08); sem contagem da busca (07/RF-01, 00/RN-06); `POST /reindex` responde 202 com a preferência de indexação desligada e o job é pulado em silêncio; sem teste de "mover mantém o texto" (RN-08, CA-10).

**Web** (`features/documents/`). Paginação por `has_next`, erro de página sem esvaziar, filtros/ordem/pasta na URL, total por `/documents/count`, visualizadores de PDF/TXT/MD/CSV/texto extraído, render sem mock e testes com `apiBase`. Faltam: item como link real (00/RN-24); situação da indexação no item (RN-07); vazio sem ação; documento corrompido sem explicação; total some na busca; página 50 em vez de 60 (00/RN-08); Recarregar não volta ao topo (00/RN-12); datas fora do formatador compartilhado (00/RN-44); resultado de busca sem estrela nem ícone do formato.

**Android** (`feature/documents`). Paginação, busca com espera, chips de formato, contagem, abrir/baixar, testes JVM com o golden do backend. Faltam: total na busca e no fim; contagem pode chegar fora de ordem; vazio sem ação; situação da indexação; data em padrão fixo; trecho sem reticências; PDF não abre na página do resultado.

### Escolhas técnicas (provisórias, revisáveis pelo dono)
- E1. Contagem da busca em `GET /documents/search/count`, mesmos parâmetros da busca, `{total}`.
- E2. Reindexar com a preferência desligada responde 409 com mensagem traduzida.
- E3. Recarregar reinicia a lista na primeira página (`resetQueries` da lista e da contagem) e rola ao topo, mantendo o conteúdo até a resposta.
- E4. Situação da indexação como rótulo discreto só quando diferente de `indexed`.
- E5. Item da lista como `<a href>`; clique simples mantém o fluxo atual, Ctrl/Cmd/meio abrem em nova aba.

## Lacunas

### Backend
- [x] 01. Logs de erro de `documenttext` com método, rota e status — `00/RN-42`. Os seis 500 do pacote (lista, busca, serviço ausente, estado, texto, reindexar) passam por `respondDocumentServerError`: log de arquivo com método, rota (`FullPath`), status, IP, erro e stack; o cliente segue com a mensagem traduzida. Teste captura o log de cada rota e confere os campos e que o erro cru não vaza na resposta.
- [x] 02. Busca valida `sort`/`order` com 400 e usa o teto geral de `page_size` — `00/RN-52`, `00/RN-08`. A busca só ordena por relevância: aceita `sort` vazio ou `relevance` e `order` vazio ou `desc`; outro valor responde 400 traduzido (`ERROR_DOCUMENT_INVALID_SORT`/`_ORDER`) sem chamar o serviço. Sai o teto próprio de 50; vale o teto geral de 500 do `ParsePagination`. Nenhum cliente mandava `sort` na busca (web e Android conferidos).
- [x] 03. Contagem da busca `GET /documents/search/count` — E1, `07/RF-01`, `00/RN-06`. Mesma validação de `q` (extraída para `parseSearchQuery`) e mesmos filtros da busca; a contagem reusa a cláusula de match da busca sobre a base da lista (`COUNT(*)`), sem `.sql` novo; pasta inexistente → 404; 500 pelo log com rota. Teste Postgres: o total é igual à soma dos itens de todas as páginas da busca, sem filtro e com pasta, formato, favoritos e pasta+texto. Verificado no backend local: `q=contrato` → 1 item e `total:1`; `format=pdf` 1/1; `format=text` 0/0; `q=a` → 400; `folder_id` inexistente → 404.
- [x] 04. Reindexar com a preferência desligada responde erro traduzido em vez de 202 — E2, `07/RF-11`, `00/RN-33`. `ReindexDocument` consulta a preferência `index_document_text` a cada chamada (adaptador sobre o serviço de configuração no composition root), depois do 404 e antes de criar o job; desligada → `409` com `ERROR_DOCUMENT_TEXT_INDEXING_DISABLED`. A web já mostrava a mensagem do servidor (teste novo com 409 confirma o texto literal). Verificado no backend local: preferência desligada → 409 com a mensagem; religada → 202 com `job_id`; documento inexistente → 404; preferências restauradas ao valor original.
- [x] 05. Teste Postgres: mover (na raiz e entre raízes) mantém o texto e o documento continua achado — `07/RN-08`, `CA-10`. Renomear e mover na mesma raiz já mantinham id, `updated_at` e mtime (`os.Rename` + `UpdateFile` na mesma linha). Mover **entre raízes** copiava sem preservar o mtime: o scan de reconciliação via tamanho/mtime diferentes, regravava `updated_at` e o documento voltava a `queued` com `/text` vazio até reindexar. Correção: a cópia entre raízes recebe o mtime da origem (inclusive descendentes frios) antes de apagar a origem; falha descarta a cópia. Três testes Postgres pelo `files.Service` real com arquivo em disco (renomear, mover na raiz, mover entre raízes): mesmo id, `updated_at` e mtime iguais, `indexed` na lista, texto em `/text` e achado pela busca de conteúdo; o de entre raízes falha sem a correção. Não exercitado pela API HTTP (o banco local tem uma raiz só).

### Web
- [x] 06. Itens como link real para o visualizador — E5, `07/RF-06`, `00/RN-24`. Linha, card e resultado de busca viram `<Link>` do react-router para o mesmo endereço que o clique navegava (`/documents/view/:id` com `from=` e `page=`): clique simples navega no app, Ctrl/Cmd/meio abrem nova aba pelo navegador; menu e checkbox ficam fora do link. Testes conferem o `href` (com `from` e `page`), a navegação por clique simples e que o menu não está dentro do link. Não exercitado em navegador.
- [x] 07. Situação da indexação na linha e no card — E4, `07/RN-07`. `DocumentIndexStateBadge`: rótulo discreto ao lado do nome (linha) e abaixo da pasta (card) quando a situação não é `indexed` — Parcial, Só pelo nome, Na fila, Falhou (este em cor de erro); estado desconhecido ou ausente não mostra nada. O mapa estado → chave sai de `DocumentsFilterControls` para `documentIndexStateLabelKey.ts`, usado pelo filtro e pelo rótulo. Resultado de busca fica de fora até D5. Testes: render sem backend, `indexed`/desconhecido escondidos, os quatro rótulos, linha e card com `queued`. Não exercitado em navegador.
- [x] 08. Vazio com ação: "Enviar documentos" e link para configurar a pasta — `07 §9`, `00 §5`. `DocumentsLibraryEmptyState` substitui o vazio só com texto: "Enviar documentos" abre o seletor e enfileira na pasta de destino (desabilitado sem pasta pronta) e, com a pasta não configurada, "Configurar pasta de documentos" leva a `/settings#libraries`. O envio do cabeçalho e o do vazio usam o mesmo hook (`useDocumentsFilePicker`, extraído de `DocumentsUploadActions`). Testes: render sem backend, envio enfileirado na pasta configurada, botão desabilitado e link com a pasta não configurada. Não exercitado em navegador.
- [x] 09. Documento corrompido (`failed`) explicado no visualizador com "Baixar original" — `07 §9`. `DocumentFailedNotice`: alerta de erro que explica (`DOCUMENTS_VIEWER_FAILED`), mostra a mensagem do servidor (`error` de `/index-state`) literal quando vier e oferece "Baixar original". PDF: o alerta fica acima do quadro (o navegador ainda pode conseguir abrir); demais formatos: o alerta substitui o texto extraído, sem pedir `/text`. Testes: render sem backend, mensagem do servidor e link de download, sem mensagem só a explicação; visualizador com `failed` em PDF e em DOCX. Não exercitado em navegador.
- [x] 10. Total na busca, no cabeçalho e no fim da lista de resultados — depende da 03, `07/RF-01`, `00/RN-06`. `countDocumentSearch` pede `/documents/search/count` com o mesmo `q` e os mesmos filtros da busca; durante a busca o cabeçalho mostra `DOCUMENTS_SEARCH_TOTAL` com esse total (o `/documents/count` da lista não é pedido) e, com todos os resultados carregados, o fim da lista repete o total (cai para a quantidade carregada se a contagem falhar). Recarregar durante a busca pede de novo resultados e total. Testes: parâmetros exatos da contagem, total no cabeçalho e no fim, contagem com falha mantém os resultados, fim escondido com próxima página, Recarregar repete as duas chamadas. Verificado no backend local: `q=contrato` → `{"total":1}` e 1 item na busca; a chave é servida em `/configuration/translation`. Não exercitado em navegador.
- [x] 11. Página de 60 na lista, na grade e na busca — `00/RN-08`. `documentsPageSize` (lista e grade, a mesma consulta) e `documentsSearchPageSize` passam de 50 e 20 para 60; trocar entre lista e grade não pede a lista de novo (a visão não entra na chave da consulta). Testes conferem `page_size: 60` na lista e na busca e que alternar a visão não gera pedido novo. Verificado no backend local: `/documents` e `/documents/search` com `page_size=60` respondem `page_size: 60`.
- [ ] 12. Recarregar recomeça da primeira página e volta ao topo — E3, `00/RN-12`.
- [ ] 13. Datas pelo formatador compartilhado — `00/RN-44`.
- [ ] 14. Resultado de busca com estrela clicável e ícone do formato — `07/RF-06`.

### Android
- [ ] 15. Total na busca e no fim da lista — depende da 03, `07/RF-12`, `00/RN-06`.
- [ ] 16. Contagem em ordem: cancelar a carga anterior ao trocar filtro — `00/RN-01`.
- [ ] 17. Situação da indexação no item — E4, `07/RN-07`.
- [ ] 18. Data pela localidade do aparelho, relativa até 7 dias — `00/RN-44`.
- [ ] 19. Trecho com reticências e realce do termo — `07/RF-12`.

### Decisões do dono
- 🚫 D1. OCR de digitalizados (07/D-01, RN-05, CA-09) e o aviso de IA desligada: qual provedor/ferramenta.
- 🚫 D2. Android com ação de envio no vazio (escopo do app, 24 §4).
- 🚫 D3. Formato "Imagem" (07/D-03): implementar ou esconder o filtro.
- 🚫 D4. Leitor de PDF próprio (realce do termo, página do resultado no Android) ou o do navegador.
- 🚫 D5. Busca devolver `index_state` por resultado.
- 🚫 D6. Miniatura da primeira página na grade: exige poppler/mutool no servidor (`melhorias/pendencias-do-dono.md`).

## Achados fora do escopo
- `PUT /configuration/settings` parcial (`{"indexing":{"index_document_text":false}}`) zerou `scan_on_startup`, `extract_metadata` e `generate_previews`, que estavam ligados (visto na verificação da 04, 2026-12-15). Atualização parcial não pode desligar o que não foi enviado — vira sub-item 04.1.
  - [x] 04.1. `PUT /configuration/settings` preserva os campos de indexação não enviados — `00/RN-52`, spec 21. `scan_on_startup`, `extract_metadata` e `generate_previews` passam a ser opcionais no pedido (como `index_document_text` e `scan_interval_hours` já eram): ausentes mantêm o valor salvo. Contrato só cresce — o web manda o grupo inteiro e continua igual; o Android não grava preferências. Teste decodifica `{"indexing":{"index_document_text":true}}` sobre um documento salvo com valores não padrão e confere que nada mais muda. Verificado no backend local: PUT parcial → 200 e as preferências de indexação idênticas antes e depois.
