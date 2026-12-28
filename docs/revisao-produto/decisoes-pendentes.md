# Decisões e verificações pendentes do dono

Tudo o que ficou em aberto nos itens de revisão já concluídos (01–20) e nas tasks de `docs/melhorias/`. O trabalho de cada item seguiu com a **escolha provisória** indicada; nenhuma entrada bloqueia a próxima. Quando o dono decidir, a entrada vira trabalho (cita o `RN`/`RF`/`CA` da [spec](../especificacao/README.md)) e é **removida** daqui no mesmo commit que a resolve (o histórico fica no git).

Ids estáveis: `NN-Dx` (item NN, decisão x), `NN-X-Dx` (item 16, grupo X) e `P-nn` (verificação que depende do ambiente do dono). Os itens 21 e 22 ainda estão em execução e mantêm as decisões nos próprios arquivos (ver o fim).

## Vídeos (06)

- **06-D58.1** — Autoplay do próximo vídeo: setting do servidor (`players.autoplay_next_video`) ou toggle local do cartão? Hoje o servidor só dá o valor inicial. Provisório: valor do servidor como inicial, toggle local por cima.

## Imagens (04)

- **32-D1** — Ligar a análise de fotos por IA: com o modelo atual (`gemma4:cloud`) as fotos saem da rede; a alternativa é um modelo local, mais lento. Provisório: desligada, busca só por nome.

## Favoritos (07)

- **07-D24** — `prioritize_favorites` (campo só no Android, sem backend; `PriorityFavoritesStrategy` não lê estrela): remover a flag e renomear a estratégia, ou implementar peso de favoritos nas playlists de vídeo. Provisório: como está.
- **07-D25** — Playlist automática "Favoritas" para vídeo, como na música: criar ou não. Provisório: não existe.
- **07-D26** — Arquivo movido fora do app perde a estrela (nova linha no scan): aceitar, ou herdar por checksum/nome ao reindexar. Provisório: aceita.

## Lixeira (08)

- **08-D31** — Retenção: permitir "nunca expirar" e/ou teto de espaço (quota) da lixeira.
- **08-D32** — Conflito ao restaurar: manter `409` (hoje), restaurar com sufixo, escolher outro destino ou sobrescrever.
- **08-D33** — Pai ausente ou também na lixeira: recriar pastas faltantes (hoje), exigir o pai antes, ou mesclar pastas ao restaurar.
- **08-D34** — Espaço da lixeira no Analytics (chaves `ANALYTICS_TRASH_*` órfãs): criar `/analytics/trash` ou remover as chaves.
- **08-D35** — Toast "Desfazer" após excluir (exige a exclusão devolver o id do item da lixeira).
- **08-D36** — Notificação in-app quando o expurgo automático remove itens (ou falha): criar ou não.

## Downloads / ingestão por URL (09)

- **09-D24** — Bloquear URLs de hosts internos/loopback (SSRF) ou aceitar, dado que o acesso já é por whitelist de IP.
- **09-D25** — Playlists: manter só o vídeo (`--no-playlist`, hoje) ou oferecer baixar a playlist inteira.
- **09-D26** — Presets extras (720p, só áudio em outros formatos, legendas).
- **09-D27** — Teto de tamanho/duração por download e checagem de espaço livre antes de baixar.
- **09-D28** — Reinício do servidor com download em andamento: hoje o registro vira `failed` com motivo traduzido e o job não recomeça (provisório de `11/D-05`); recomeçar do zero é a alternativa.

## Capturas / plugin (10)

- **10-D1** — Regravar episódio já capturado por completo: hoje regrava sozinho; `RN-02` (spec 12) diz que só por ação explícita (`AlreadyComplete` nunca é devolvido).
- **10-D2** — Captura "em envio" na tela: o registro só nasce no `complete`; mostrar progresso exige criar o registro no `init` ou expor as sessões.
- **10-D3** — Expirar sessões abandonadas em `.uploads/` e capturas `failed` depois de N dias, ou manter (hoje nunca expiram).
- **10-D4** — Filtro de plataforma: lista fixa, texto livre ou endpoint de plataformas distintas (hoje `GET /captures/platforms`).
- **10-D5** — Validação da captura no navegador real com o serviço do dono (`12 D-01`, task 19): se `tabCapture` entregar quadro preto, a captura migra para o nível do SO. Também falta verificar in-loco arma-em-fullscreen, finaliza-no-fim, autoplay→arquivo novo e retomada→arquivo único. Sem DRM: nenhum código de decriptação entra no repositório.

## Takeout (11)

- **11-D1** — Expirar sessões abandonadas em `.takeout_uploads/` depois de N dias, ou manter.
- **11-D2** — `13/D-01` e `13/D-02` (álbuns do Google viram álbuns; organização por data) seguem com resposta provisória da spec.

## Analytics (12)

- **12-D1** — `16/D-01`: tela de sugestões por IA ou remoção de `GET /analytics/insights`.
- **12-D2** — Card "Arquivos em timeout recorrente" não está na spec 16: manter ou tirar.

## Notificações e jobs (13)

- **13-D1** — Tipo `system` de notificação (existe no banco e no DTO, fora da spec): manter ou migrar para `info`.
- **13-D2** — Notificações informativas fora de `RN-01` (varredura iniciada/concluída, trabalhos retomados após reinício, classificação de imagens, sincronização de e-mail concluída, backup e tier concluídos sem falhas): remover ou manter.
- **13-D3** — `/jobs` aceitar lista em `status` (ex.: `running,queued`); a ordem `RN-14` já põe os em andamento no topo.
- **13-D4** — Spec `D-01` (push no Android) e `D-02` (silenciar tipos): seguem fora de escopo (provisório).

## Diário de atividades (14)

- **14-D1** — Spec `D-01`: resumo semanal/mensal e exportação seguem fora de escopo.
- **14-D2** — Spec `D-02`: menu principal ou "Ferramentas" (aplicado "Ferramentas"); as chaves `ABOUT_TOOL_DIARY_*` ("diário técnico") parecem órfãs: remover?
- **14-D3** — Índice único parcial no banco para "uma só em andamento" (exige limpar dados se houver duas abertas) ou só a garantia na transação (hoje).
- **14-D4** — Revisar as escolhas técnicas provisórias E2–E7: `409` com a atividade em conflito ao editar; excluir a em andamento é permitido; lista por dia pelo `start_time` e resumo recortado pelo dia; dia no fuso do servidor; nome guardado como digitado e resumo ignorando caixa/espaços; `GET /diary/names?q=` para sugestões.

## Assistente (15)

- **15-D1** — Spec `D-01`: manter, congelar ou remover o assistente. Provisório em vigor: só `RN-06` e `RN-07` corrigidas; ficam fora Parar com parcial (`RN-05`, `CA-05`), arquivos como link (`RN-04`, `CA-02`), Markdown, copiar, gerar de novo, exemplos (`RF-03`–`RF-05`), idioma do app no prompt (`RN-08`, `CA-08`), renomear e paginação.
- **15-D2** — Configurações → IA (`RN-11`–`RN-14`, `RF-08`–`RF-11`: validação do provedor, Testar, funções que usam IA, confirmação ao remover modelo): tratado no item 16 ou na tela do assistente?
- **15-D3** — `RN-08`: idioma vindo do `LANGUAGE` do servidor ou de um campo novo na requisição.

## Configurações (16)

Armazenamento (spec 20):

- **16-A-D1** — Spec `D-01`: restaurar backup pela interface segue fora; `RF-09` só explica o procedimento.
- **16-A-D2** — Spec `D-02`: fixar arquivo no quente segue fora.
- **16-A-D3** — "Horário da execução" (`RF-04`, `RF-07`, `RN-16`): hora do dia ou o intervalo em horas atual (hoje)?
- **16-A-D4** — Raiz primária: hoje a primeira cadastrada nunca pode ser desabilitada nem removida; a spec só protege a última raiz.
- **16-A-D5** — Editar o nome da raiz (`RF-02`): o nome é a subpasta no backup e no frio; renomear deixa a árvore antiga órfã. Trocar a subpasta para o id (exige migrar backups) ou impedir renomear?
- **16-A-D6** — "Espaço do tier" (`RF-05`, `CA-10`): soma do índice (hoje) ou uso real do volume?
- **16-A-D7** — Remover raiz com itens em favoritos, playlists ou lixeira: o que acontece com eles (hoje o subtree sai do índice e favoritos/playlists seguem a regra da escolha E4).

Indexação (spec 21):

- **16-B-D8** — Pastas monitoradas por eventos (fsnotify + estabilidade) em vez de polling de 60 s; o polling contraria `RN-02`/`CA-06` para essas pastas.
- **16-B-D9** — Prioridade entre etapas (`RN-10`) e contra reprodução (`RN-12`/`CA-10`): basta limitar concorrência ou precisa de prioridade real de I/O? Só se mede no hardware.
- **16-B-D10** — Varredura periódica: o primeiro ciclo espera o intervalo inteiro após o boot (coincide com o `startup_scan`). Aceitável?
- **16-B-D11** — Eventos do watcher criam um job por arquivo (polui `/jobs`): agrupar por rajada ou esconder?
- **16-B-D12** — `last_error` de jobs/etapas guarda erro cru de Go com caminho: sanitizar na origem (spec 15) ou mapear no cliente?

Acesso pela rede (spec 22):

- **16-C-D9** — Dispositivos atrás de NAT/bridge chegam com o IP do gateway; como `X-Forwarded-For` é ignorado (`RN-05`), liberar o gateway libera todos. Aceitar e documentar?
- **16-C-D10** — "Liberar este dispositivo" por IPv6 cadastra o `/128`, que muda com a extensão de privacidade. Cadastrar o `/64`?

Sistema (spec 23):

- **16-D-83** — Situação dos processos de fundo para o Sobre (`RF-08`): lacuna parada por `16-D-D14`.
- **16-D-D11** — Idioma (spec `D-01`): um só para servidor e interface (hoje) ou dois com aviso quando diferem (exige preferência por dispositivo). Provisório: um só (E22); `RF-04` parado.
- **16-D-D12** — Linux de produção: como o processo é supervisionado (systemd, Docker)? A lacuna 74 assume que sair basta para o supervisor reiniciar.
- **16-D-D13** — Porta do servidor configurável no assistente (`RF-15`)? Hoje `:8000` é fixa e muda descoberta, OAuth e apps. Provisório: o passo Geral não oferece porta.
- **16-D-D14** — O que conta como "processos de fundo" no Sobre (workers de indexação, agendador de desligamento, verificador de atualização, backup/tiering)?
- **16-D-D15** — Faixa de contagem do desligamento também no app Android, ou a notificação basta?
- **16-D-D16** — Grupo das seções Vacuum no índice (a spec não as lista).

## E-mail (17)

- **17-D1** — `CA-02` a `CA-05` exigem apps OAuth registrados (Google Cloud, Entra), `EMAIL_TOKEN_KEY` e contas reais: não verificáveis no ambiente local; o redirect do Google é fixo em `localhost:8000`. É a task `melhorias/14` (🚫 bloqueada): o dono registra os apps, define `EMAIL_TOKEN_KEY`/`EMAIL_*` e vincula as contas pela UI.
- **17-D2** — Corpo de spam do pré-filtro fica até a retenção (`RN-06` só fala de analisadas): zerar ao marcar spam?
- **17-D3** — Provedor `auto` pode cair em nuvem: também avisa (`RN-12`)?
- **17-D4** — Mensagens de erro citam variáveis de ambiente (`EMAIL_TOKEN_KEY`, `EMAIL_*`): manter para o operador ou texto genérico?

## Home (18)

- **18-D1** — Blocos configuráveis (spec `D-01`). Provisório: ordem fixa (E1).
- **18-D2** — Atalhos da Home Android: os seis do `RF-07` ou os quatro atuais.

## Documentos (19)

- **19-D1** — OCR de digitalizados (`07/D-01`, `RN-05`, `CA-09`) e o aviso de IA desligada: qual provedor/ferramenta.
- **19-D2** — Android com ação de envio no vazio (escopo do app, spec 24 §4).
- **19-D3** — Formato "Imagem" (`07/D-03`): implementar ou esconder o filtro.
- **19-D4** — Leitor de PDF próprio (realce do termo, página do resultado no Android) ou o do navegador.
- **19-D5** — Busca devolver `index_state` por resultado.
- **19-D6** — Miniatura da primeira página na grade: exige poppler/mutool no servidor (ver `P-01`).

## Transferência entre dispositivos (20)

- **20-D1** — Caminho curto da web (≤64 MB) por `/files/upload` ou tudo por envio em partes: a spec congela a rota (§7), e o caminho curto não tem checksum ("já existia"), data original nem "aguardando conexão" (`RN-05`, `RN-06`, `RN-10`, `CA-04`).
- **20-D2** — Retomar envio da web depois de recarregar ou fechar a aba (`RN-06` diz "reinício do aplicativo"; a task 35 deixou fora).
- **20-D3** — Zip de pasta no Android: baixar o zip como arquivo ou deixar de fora (hoje a seleção com pasta avisa).
- **20-D4** — Pedir `ACCESS_MEDIA_LOCATION` para manter o GPS das fotos enviadas pela câmera (permissão extra, privacidade).
- **20-D5** — Acesso parcial a fotos (`READ_MEDIA_VISUAL_USER_SELECTED`, Android 14+) no envio da câmera.
- **20-D6** — Limite de 1000 itens do zip: aviso orientando (hoje) ou teto maior.
- **20-D7** — Limite de tempo do foreground service `dataSync` no Android 15 para backlog grande da câmera (exige aparelho real).

## Verificações que dependem do ambiente do dono (herdadas de `melhorias/`)

O agente verificou o que pôde no backend local (task 47); o resto exige instalar algo na máquina, aparelho, navegador ou ação do dono. Instalar programas só com autorização.

- **P-01** — Miniatura de PDF na grade de Documentos (`07/RF-01`, task 45 item 4): exige `pdftoppm` (poppler) ou `mutool` no servidor. Hoje a grade mostra o ícone do formato; com a ferramenta, `/files/thumbnail/:id` passa a gerar a miniatura sem mudar o contrato.
- **P-02** — Aparelho real ou emulador para as tasks Android 22–24 e 36–39 e para o app inteiro (`21-D6`): só há build, testes unitários e chamadas à API; o que não foi exercitado está anotado em cada `CA`.
- **P-03** — Avanço por `currentTime` no player web depois de trocar a faixa de áudio (task 43.1): backend verificado (o remux começa no quadro-chave informado), falta navegador.
- **P-04** — Telas web de Documentos (task 45) num navegador real: PDF de 300 páginas, página do trecho, Markdown/CSV.
- **P-05** — Publicar o próximo release com `SHA256SUMS` e atualizar a partir dele; tentar um pacote adulterado (task 32, `23/CA-11`). Atenção: servidor com este código recusa atualizar para release sem `SHA256SUMS`.
- **P-06** — Deixar o desligamento automático chegar ao fim sem cancelar (task 33, `23/CA-08`): executa `shutdown` na máquina.
- **P-07** — Montar o WebDAV no Windows Explorer e com davfs2 (task 11); verbos já verificados com `curl`.
- **P-08** — App legado no Galaxy Tab 2 (tasks 17 e 18, payload do painel medido < 4 KB no backend local) e watcher fsnotify no `kuranas.exe` do Windows (task 06; verificado no Linux).

## 21 — App Android (spec 24)

- **21-D1** — Abrir fora de casa (servidor lembrado inacessível): tela de conexão com a mensagem (RN-05, lacuna 07) ou entrar no app navegável com a faixa de sem conexão (RN-10)? Provisório: tela de conexão.
- **21-D2** — `minSdk 33` contra RN-16 "Android 8+". Baixar para 26 exige tratar permissões e notificações por versão. Provisório: manter 33 e trocar a RN-16 para "Android 13 ou superior".
- **21-D3** — "Trocar servidor" também descarta transferências pendentes, envio da câmera, fila de música, cache de aparência e preferências de player do servidor antigo? Hoje só apaga URL e nome.
- **21-D4** — Escopo do layout de tablet: quais telas ganham painel lateral além de Arquivos e se paisagem em celular conta.
- **21-D5** — D-01 da spec (barra inferior + "Mais") já está implementada; confirmar e fechar. D-02 (TV) segue fora de escopo.
- **21-D6** — CA-01 a CA-14 só têm teste unitário, `make ci-android` e contrato no backend local; a verificação em aparelho fica para o dono.

## 22 — Auditoria do sistema

- **22-D1** — A spec 06/08 cita `GET /video/library/search` e `/video/catalog/section/:section`, que não existem; a web usa `/video/playlists/search` e `/video/playlists/section/:section`. Implementar as rotas citadas ou corrigir a spec?
- **22-D2** — Listas por `OFFSET` sobre dados que mudam durante a rolagem (jobs, árvore de arquivos, documentos, vídeos, álbuns e pastas de imagem) deslocam quando entram itens novos; trocar por keyset é decisão de desenho por rota.
- **22-D3** — Padronizar abas (sublinhadas em Arquivos e Notificações, pílulas no resto) e a altura do título (Documentos e Capturas 20 px abaixo das demais): qual padrão vale?

## 27 — Provedor de IA pela CLI do Claude Code (spec 28)

- **28-D1** — Outras CLIs (Codex, Gemini) pelo mesmo contrato. *Provisório: depois do Claude Code.*
- **28-D2** — O serviço do Windows roda fora da conta do dono: apontar `config_dir` para a pasta `.claude` do dono ou rodar o serviço na conta dele? *Provisório: `config_dir` configurável no cartão.*
- **28-D3** — Lote de 25 e tempo limite de 10 min. *Provisório até uso real.*
- **28-D4** — Modelo da CLI: vazio usa o padrão da assinatura (na verificação local foi o Opus, o mais caro em cota). Fixar `sonnet` ou `haiku` para os lotes de imagem e música? *Provisório: padrão da CLI.*

## Itens em execução (decisões nos próprios arquivos)

- 23 Cofre de senhas: `27-D1` a `27-D3` (na spec 27).
