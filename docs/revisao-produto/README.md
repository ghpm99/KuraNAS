# Revisão de produto — board de execução

Revisão funcionalidade por funcionalidade (iniciada em 2026-10-08) com foco em **produto**: o que todo sistema daquele tipo tem, o que o KuraNAS se propõe a fazer (botões, colunas, rotas, funções, qualquer rastro de intenção) e o que ele realmente faz. Cada funcionalidade vira um arquivo `NN-<nome>.md` com a análise e a lista de lacunas; cada lacuna é resolvida uma por vez, em commits lógicos.

**Este README é a fonte de verdade do andamento.**

**O comportamento esperado de cada feature está em [`docs/especificacao/`](../especificacao/README.md).** Este board lista o trabalho; a spec diz o que o trabalho precisa atingir. Toda lacuna ou task nova cita a regra (`RN`/`RF`/`CA`) que satisfaz, e só é fechada com o critério verificado no sistema rodando.

**Ordem entre os boards** (2026-11-16): as tasks pendentes de [`docs/melhorias/`](../melhorias/README.md) (20 a 46) vêm antes dos itens deste board. O item 09 retoma depois delas.

## Protocolo

1. Pegue a primeira funcionalidade `pendente` (ou retome a `em execução`).
2. Análise completa (critérios básicos × intenção × realidade) → `NN-<nome>.md` com as lacunas numeradas e checkbox.
3. Resolva as lacunas **sequencialmente**, uma por vez; marque `[x]` no mesmo commit do código.
4. Lacuna que exige decisão do dono ou ambiente externo → `🚫` com motivo, segue para a próxima.
5. Fim da funcionalidade: `make ci` verde → `✅ concluída (data)`.

Regras invariantes: contrato HTTP só cresce (campos/params novos, nunca remover/renomear — frontend, 2 apps Android e plugin consomem a API); i18n obrigatório; sem comentários no código; teste de render sem mock em todo componente; seam test em toda mutação nova; commits lógicos em `develop`.

## Board

| # | Funcionalidade | Status | Notas |
|---|---|---|---|
| 01 | [Arquivos](01-arquivos.md) — navegação, CRUD, upload/download, detalhes, paginação, preview por tipo, localização física (tiering) | ✅ concluída (2026-10-08) | 26 lacunas resolvidas; `make ci` verde |
| 02 | [Shell e layout](02-shell-layout.md) — responsividade, sidebar, ocultação adaptativa, scroll | ✅ concluída (2026-10-08) | shell não montava desde 717b3f4; 24 lacunas; `make ci` verde |
| 03 | [Imagens](03-imagens.md) — galeria, paginação, busca por conteúdo, álbuns, timeline | ✅ concluída (2026-10-09) | 19 lacunas; HEIC/AVIF dependem de ffmpeg ≥ 7.1 no servidor; `make ci` verde |
| 04 | [Busca global](04-busca-global.md) | ✅ concluída (2026-10-09) | 13 lacunas; índices trigram/fold, conteúdo de documentos; `make ci` verde |
| 05 | [Música](05-musica.md) | ✅ concluída (2026-10-09) | 21 lacunas (sub-itens em commits próprios); transcodificação depende de ffmpeg; `make ci` verde |
| 06 | [Vídeos](06-videos.md) | ✅ concluída (2026-10-15) | 85 lacunas (sub-itens em commits próprios); 58.1 🚫 aguarda decisão de autoplay; `make ci` verde |
| 07 | [Favoritos](07-favoritos.md) | ✅ concluída (2026-11-10) | 31 lacunas (sub-itens em commits próprios); 24–26 🚫 aguardam decisão do dono; `make ci` verde |
| 08 | [Lixeira](08-lixeira.md) | ✅ concluída (2026-11-10) | 30 lacunas (web, backend e Android); 31–36 🚫 aguardam decisão do dono; Android validado só por build e testes unitários; `make ci` verde |
| 09 | [Downloads / ingestão por URL](09-ingestao-por-url.md) | ✅ concluída (2026-11-25) | lacunas resolvidas; 24–28 🚫 aguardam decisão do dono; `make ci` verde |
| 10 | [Capturas (plugin)](10-capturas.md) | ✅ concluída (2026-11-25) | 35 lacunas + sub-itens 21.1, 23.1 (`GET /captures/platforms`), 23.2; D1–D5 🚫; `make ci` verde |
| 11 | [Takeout](11-takeout.md) | ✅ concluída (2026-12-03) | 35 lacunas + 13.1, 13.2, 32.1, 33.1 (data router), 33.2 (fila no shell); D1–D2 🚫; `make ci` verde |
| 12 | [Analytics](12-analytics.md) | ✅ concluída (2026-12-03) | 36 lacunas + 03.1, 07.1, 24.1, 30.1, 31.1; `AnalyticsProvider` removido, um bloco por consulta; D1–D2 🚫; `make ci` verde |
| 13 | [Notificações e jobs](13-notificacoes-e-jobs.md) | ✅ concluída (2026-12-03) | 39 lacunas + sub-itens (11.1–11.3, 26.1, 26.2, 32.1, 32.2, 39.1); Android validado por testes unitários e contrato no backend local; D1–D4 🚫; `make ci` verde |
| 14 | [Diário de atividades](14-diario-de-atividades.md) | ✅ concluída (2026-12-03) | 28 lacunas (backend, web, Android; 25 e 26 em commits por parte); escolhas E1–E7 provisórias; Android validado por testes unitários e contrato no backend local; D1–D4 🚫; `make ci` verde |
| 15 | [Assistente](15-assistente.md) | ✅ concluída (2026-12-04) | 12 lacunas + 04.1 (fuso) no recorte provisório da spec D-01 (RN-06, RN-07); 08 com parte backend (ids na falha); D1–D3 🚫; `make ci` verde |
| 16 | [Configurações](16-configuracoes.md) — raízes, tiering, backup, watch folders, bibliotecas, acesso, desligamento, atualizador, IA | ✅ concluída (2026-12-08) | análise por spec: 20 armazenamento (28 lacunas); 21 indexação (29–50 + 37.1, 39.1, 48.1); 22 acesso (51–72 + 61.1, 61.2, 71.1); 23 sistema (73–110 + sub-itens; 83 🚫 por D14); Android validado por testes unitários e contrato no backend local; D1–D16 🚫; `make ci` verde |
| 17 | [E-mail](17-email.md) — contas OAuth, sincronização, análise por IA, tela de mensagens, painel do kiosk | ✅ concluída (2026-12-08) | 21 lacunas (backend 01–10, web 11–20 com a tela `/email` nova, kiosk 21); CAs que dependem de OAuth real (CA-02 a CA-05) ficam com D1; D1–D4 🚫; `make ci` verde |
| 18 | [Home](18-home.md) — blocos de conteúdo, situação do sistema, atalhos (web e Android) | ✅ concluída (2026-12-15) | 20 lacunas (backend 01–04, web 05–16, Android 17–20) + 14.1, 19.1–19.5, 19.4.1, 19.5.1; Android validado por testes unitários e contrato no backend local; D1–D2 🚫; `make ci` verde |
| 19 | [Documentos](19-documentos.md) — biblioteca, categorias, busca por conteúdo, abrir/baixar (web e Android) | ✅ concluída (2026-12-15) | 19 lacunas (backend 01–05, web 06–14, Android 15–19) + 04.1; `GET /documents/search/count` novo; formatador de data relativa compartilhado no Android; Android validado por testes unitários e contrato no backend local; D1–D6 🚫; `make ci` verde |
| 20 | [Transferência entre dispositivos](20-transferencia.md) — upload e download (web e Android) | em execução | spec 03 (P0, N1/N2) |
| 21 | App Android — conexão, navegação, paridade | pendente | spec 24 (P0) |
