# 16 — Configurações

Specs: [`20-armazenamento`](../especificacao/20-armazenamento.md), [`21-indexacao`](../especificacao/21-indexacao.md), [`22-acesso-pela-rede`](../especificacao/22-acesso-pela-rede.md), [`23-configuracoes-e-sistema`](../especificacao/23-configuracoes-e-sistema.md) + [`00`](../especificacao/00-padroes-transversais.md).

O item junta quatro specs; a análise é feita por spec, em sequência, e cada uma ganha sua seção de lacunas. Ordem: 20 → 21 → 22 → 23. Dentro da 20, primeiro o que põe dados em risco.

## A. Armazenamento (spec 20) — diagnóstico (2026-12-04)

**Como funciona hoje.** Backend em `storageroots/`, `tiering/`, `backup/` (rotas em `internal/app/routes.go:96-105,157-179`), motores em `internal/worker/tiering/engine.go` e `internal/worker/backup/engine.go`, agendados por `step_tiering.go`/`step_backup.go` (poll de 1 min, intervalo em horas). Web nas seções `storage-roots`, `backup`, `tiering` de Configurações (`components/settings/*SettingsSection.tsx`, hooks `use*Settings.ts`). Android e `mobile/` não consomem nada disso (spec: só web). Datas destas tabelas são `TIMESTAMPTZ` — sem o defeito de fuso.

**Risco de dados**
- Backup percorre o disco pelo caminho lógico (`backup/engine.go` `copyRoot` com `WalkDir(root.Path)`); arquivo movido para o frio não está lá, não é copiado, e `versionDeletedFiles` o trata como excluído na origem: a cópia vai para `_versions/` e é purgada na retenção — `RN-20`, `CA-13`.
- Volume desconectado: `os.MkdirAll` recria o destino do backup e o frio ausentes no disco local (`backup/engine.go`, `tiering/engine.go copyVerified`); `versionDeletedFiles` e a etapa de `mark_deleted` tratam `ErrNotExist` como exclusão — um volume desmontado vira "tudo excluído" — `RN-07`, `CA-05`, `CA-14`, §9.

**Backend — lacunas**: remover raiz só apaga a linha (`delete_storage_root.sql`: "indexed home_file rows are kept") — `RN-06`, `CA-04`; raiz desabilitada só some do nível zero de Arquivos (`files/service.go:153`, `listing.go:163`), segue em busca, bibliotecas e analytics — `RN-05`, `CA-03`; reabilitar não reindexa — `RN-04`; validação de caminho com uma mensagem só, sem permissão, sobreposição só entre raízes (frio e backup só checam "absoluto e fora de raiz habilitada") — `RN-02`, `RN-03`, `RN-09`, `RN-15`; conflitos saem `400` — `00/RN-40`; `/configuration/env/test-path` só aceita loopback — `RF-02/04/07`; sem situação, itens e espaço por raiz — `RF-01`; resultado das execuções não é persistido, conclusão com falhas fica "Concluído" e notifica `info` — `RF-05`, `RF-08`, `RN-19`; sem `POST /backup/run` — `RF-08`; pendentes do backup contam raízes desabilitadas — `CA-11`; valores `<= 0` trocados pelo padrão em silêncio — `00/RN-52`; mutações de raízes sem `applog.ErrorWithStack` — `00/RN-42`; comentários no corpo nos três pacotes.

**Frontend — lacunas**: erro de carga das raízes vira "Nenhuma raiz cadastrada" com chave fixa — `00/RN-10`, `RN-30`, `RN-41`; remover raiz sem confirmação — `RN-06`, `00/RN-37`; sem "Testar caminho", situação, itens, espaço e andamento da indexação — `RF-01–RF-03`; tiering e backup com erro de carga mostram o formulário editável com os padrões (salvar sobrescreve a configuração real); status, uso e pendentes falham em silêncio e não se atualizam — `00/RN-30`, `RN-32`; inputs numéricos viram 0 — `00/RN-52`; datas por `toLocaleString` — `00/RN-44`; `isSaving` trava a seção inteira — `00/RN-34`; invalidação só de `files` — `00/RN-35`; ajuda de recuperação é uma frase — `RF-09`; `extractBackendError` copiado nos três hooks; comentários no corpo; sem render sem mock — `00/RN-30`.

### Escolhas técnicas (provisórias, revisáveis pelo dono)
- E1. Volume presente = um marcador `.kuranas-volume` na pasta-base do destino do backup e do frio, criado ao salvar a configuração. Sem o marcador, a execução falha sem tocar a origem nem criar pastas; `MkdirAll` só abaixo da pasta-base existente.
- E2. Raiz disponível = pasta existe, é pasta e tem o marcador `.kuranas-root` (criado ao cadastrar; raízes antigas recebem o marcador na subida quando a pasta existe e não está vazia). Raiz indisponível é pulada por scan, `mark_deleted`, backup e tiering — nada é marcado como excluído nem versionado.
- E3. O backup lê o conteúdo pelo caminho físico (`ResolveContentPath`) e decide "excluído na origem" pelo índice (`deleted_at`), não pelo `stat` do caminho lógico.
- E4. Remover raiz retira do índice os itens sob o caminho antes de apagar a raiz (soft-delete do subtree num único `UPDATE`, o mesmo efeito do `mark_deleted`; síncrono, sem job — um comando indexado pelo prefixo); se a retirada falhar, a raiz fica cadastrada. Arquivos no disco não são tocados; favoritos e playlists continuam apontando para as linhas (D7).

## A. Armazenamento — lacunas

### Backend — risco de dados
- [x] 01. Backup copia arquivos frios pelo caminho físico e só versiona como excluído o que o índice marca excluído — E3, `RN-20`, `CA-13`.
- [x] 02. Destino do backup e frio ausentes falham sem criar pastas nem tocar a origem (marcador de volume, sem `MkdirAll` da base) e notificam como erro — E1, `CA-14`, §9.
- [x] 03. Raiz indisponível (sem pasta ou sem marcador) é pulada por scan, `mark_deleted`, backup e tiering — E2, `RN-07`, `CA-05`.
  - [x] 03.1. `mark_deleted` de arquivo no tier frio com o volume frio desconectado (sem `.kuranas-volume`): hoje o `stat` do caminho físico dá `ErrNotExist` e o arquivo é marcado excluído; deve ser pulado — `CA-14`, §9.

### Backend — raízes
- [x] 04. Remover raiz retira os itens do índice — E4, `RN-06`, `CA-04`.
- [x] 05. Raiz desabilitada fora de busca, bibliotecas (imagens, música, vídeos, documentos) e analytics — `RN-05`, `CA-03`. View `disabled_storage_root_prefix` (migração 0085) + `NOT EXISTS` nas consultas de leitura; fila do player, reconstrução das playlists automáticas e workers seguem vendo as linhas.
- [x] 06. Reabilitar raiz dispara a indexação — `RN-04`.
- [x] 07. Validação de caminho com motivo próprio (vazio, relativo, inexistente, não é pasta, sem leitura/escrita) e sobreposição cruzada raiz × frio × backup nos dois sentidos, citando o conflito; conflito `409` — `RN-02`, `RN-03`, `RN-09`, `RN-15`, `00/RN-40`.
- [x] 08. Testar caminho acessível da LAN para as telas de armazenamento, com o mesmo motivo da 07 — `RF-02`, `RF-04`, `RF-07`.
- [x] 09. Situação (ativa, desabilitada, indisponível), itens indexados e espaço usado/livre do volume por raiz, em endpoints pequenos — `RF-01`.
- [x] 10. Mutações de raízes logam com `applog.ErrorWithStack`; sai o comentário do corpo — `00/RN-42`.

### Backend — tiering e backup
- [x] 11. Configuração com valores inválidos (`<= 0`, fora de faixa) responde `400` com o campo, sem cair no padrão — `00/RN-52`.
- [x] 12. Resultado de cada execução persistido (movidos para cada lado, copiados, versionados, falhas com motivo, duração) e exposto no status com a próxima execução; conclusão com falhas não é "Concluído" e notifica como aviso — `RF-05`, `RF-08`, `RN-19`.
- [x] 13. `POST /backup/run` (`202 {"job_id"}`, `409` desligado ou em andamento) — `RF-08`.
- [x] 14. Pendentes do backup só de raízes habilitadas e disponíveis — `CA-11`.

### Frontend
- [x] 15. Raízes: carregando, erro com a mensagem do servidor e "Tentar de novo" (não vira vazio), vazio com "Adicionar raiz" — `00/RN-10`, `RN-30`, `RN-41`.
- [x] 16. Remover raiz com confirmação dizendo que sai do índice — `RN-06`, `00/RN-37`. Depende da 04.
- [x] 17. Colunas de situação, itens e espaço — `RF-01`. Depende da 09.
- [x] 18. "Testar caminho" em raiz, frio e destino do backup — `RF-02`, `RF-04`, `RF-07`. Depende da 08.
- [x] 19. Andamento da indexação da raiz nova — `RF-03`. O cadastro (e a reabilitação) indexa por um job de reindexação da raiz e devolve `indexing_job_id`; o job termina quando o processamento por arquivo foi enfileirado, como no reindex manual — a contagem de itens se completa logo depois.
- [x] 20. Tiering e backup: erro de carga não mostra o formulário com padrões; status, uso e pendentes com estado próprio e atualização — `00/RN-30`, `RN-32`.
- [x] 21. Campos numéricos validados, com o erro do servidor no campo — `00/RN-52`. Depende da 11.
- [x] 22. Datas pelo formatador comum — `00/RN-44`.
- [x] 23. Resultado da última execução (movidos, copiados, falhas com motivo, duração) e próxima execução — `RF-05`, `RF-08`. Depende da 12.
- [x] 24. "Executar agora" do backup — `RF-08`. Depende da 13.
- [x] 25. Como recuperar um arquivo do backup, passo a passo — `RF-09`.
- [x] 26. Salvando trava só o controle envolvido; mutação de raiz invalida busca, bibliotecas, analytics e favoritos — `00/RN-34`, `RN-35`.
- [x] 27. `extractBackendError` dos três hooks sai para o `extractBackendErrorMessage` comum; saem os comentários do corpo. As cópias em `useTrashScreen`, `useAutoShutdownSettings`, `useEmailSettings`, `useAccessControlSettings`, `useImageClassificationBackfill` e `useSettingsScreen` ficam para a análise da spec 23 (seção D).
- [x] 28. Render sem mock das três seções — `00/RN-30`.

Ordem: 01–03 → 04–14 → 15–28.

### Decisões do dono (armazenamento)
- 🚫 D1. Spec D-01: restaurar pela interface segue fora; RF-09 só explica o procedimento.
- 🚫 D2. Spec D-02: fixar arquivo no quente segue fora.
- 🚫 D3. "Horário da execução" (RF-04, RF-07, RN-16): hora do dia ou o intervalo em horas atual?
- 🚫 D4. Raiz primária: hoje a primeira cadastrada nunca pode ser desabilitada nem removida; a spec só protege a última raiz.
- 🚫 D5. Editar o nome da raiz (RF-02): o nome é a subpasta no backup e no frio; renomear deixa a árvore antiga órfã. Trocar a subpasta para o id (exige migrar backups existentes) ou impedir renomear?
- 🚫 D6. "Espaço do tier" (RF-05, CA-10): soma do índice (hoje) ou uso real do volume?
- 🚫 D7. Remover raiz com itens em favoritos, playlists ou lixeira: o que acontece com eles.

## B. Indexação (spec 21) — análise pendente
## C. Acesso pela rede (spec 22) — análise pendente
## D. Configurações e sistema (spec 23) — análise pendente
