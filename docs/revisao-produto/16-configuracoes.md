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

## B. Indexação (spec 21) — diagnóstico (2026-12-04)

**Como funciona hoje.** Raízes: watcher fsnotify recursivo por raiz criado **uma vez no boot** (`worker/engine/worker.go`, `watcher.go:65`), lote com debounce de 2 s → `fs_event`/`mark_deleted`/linha de pasta/plano por arquivo (`step_executors.go buildFileProcessingPlan`); varredura ao iniciar (`startup_scan`) e periódica (`reconciliationLoop`, intervalo `scan_interval_hours`); `POST /indexing/reindex` com escopo e `reindexkey`. Preferências `extract_metadata`, `generate_previews`, `index_document_text` com efeito; `scan_on_startup` fora da tela. Pastas monitoradas: `internal/watcher/` com polling de 60 s, filtro `ModTime > last_scan_at`, move para a biblioteca pelo nome base; CRUD em `api/v1/watchfolders/`, **sem tela**. Bibliotecas: `api/v1/libraries/`, só subpasta do `ENTRY_POINT`. Web: `IndexingSettingsSection`, `LibrarySettingsSection`, "Reindexar esta pasta" na barra de ações.

**Atendido:** RN-04, RN-05 (mark_deleted pula raiz indisponível), RN-06, RN-08, RN-09, RN-11, RN-14 (exceto o intervalo aplicado só após o sono corrente), RN-20, RN-22; RF-02, RF-03; contrato de `/indexing/reindex` e `/files/update`.

### Escolhas técnicas (provisórias, revisáveis pelo dono)
- E5. Bibliotecas em qualquer raiz habilitada (provisório da spec D-01); o caminho igual à raiz é aceito.
- E6. Pasta monitorada **move** (provisório da spec D-02), com a explicação de RF-06.
- E7. "Arquivo oculto de sistema" = lista fixa: `desktop.ini`, `Thumbs.db`, `.DS_Store`, `$RECYCLE.BIN`, `System Volume Information` (nomes com ponto não são excluídos — podem ser arquivos do dono).
- E8. Na pasta monitorada, `.part`, `.crdownload` e `.tmp` nunca são importados, mesmo estáveis.
- E9. Situação da pasta monitorada: pausada = desligada; indisponível = caminho ausente; volta a ativa sozinha quando o caminho reaparece.
- E10. "Última varredura completa" = último `startup_scan`/`fs_event` de raiz/`reindex_folder` de tudo concluído; "próxima" = última + intervalo (derivada, sem tabela nova).
- E11. Teste de caminho da pasta monitorada usa o `POST /storage-paths/check` (já acessível da LAN) com `kind: "watch_folder"`.

## B. Indexação — lacunas

### Backend — risco de dados
- [x] 29. Pasta monitorada só importa arquivo estável (tamanho e data inalterados há 10 s, estado por arquivo entre passagens); E8 — `RN-19`, `CA-14`.
- [x] 30. Sai o filtro `ModTime > last_scan_at`: todo arquivo presente é candidato (cópia com data antiga e importação que falhou voltam a ser tentadas) — `RN-19`, `RN-08`, `CA-13`.
- [x] 31. Mover para a biblioteca não cria o destino em volume desconectado (raiz da biblioteca indisponível → arquivo fica na pasta monitorada) — `RN-05`, `CA-07`.
- [x] 32. Mover entre volumes copia para nome temporário, confere o tamanho e só então renomeia e apaga a origem; erro apaga o parcial — `RN-08`, `RN-20`.
- [x] 33. Subpastas da pasta monitorada preservadas no destino — `RN-21`.
- [x] 34. Watcher de raiz criado/fechado ao cadastrar, habilitar, desabilitar, remover e quando o volume volta — `RN-01`, `RN-03`, `CA-07`.
- [x] 35. Falha ao criar o watcher enfileira varredura da raiz e nova tentativa — `RN-03`.
- [x] 36. `GET /libraries` não grava: caminho salvo ausente (volume offline) não re-aponta a biblioteca — `RN-17`, `20/RN-07`.
- [x] 37. Arquivos ocultos de sistema (E7) fora do diff, do watcher e da pasta monitorada — `RN-07`, `CA-15`.
- [x] 37.1. Linhas já indexadas de arquivos ocultos de sistema (E7) antes da 37 saem do índice (varredura ou migração) — `RN-07`, `CA-15`.
- [x] 38. Mudança de `scan_interval_hours` vale na hora (o loop reage ao salvar) — `RN-14`, `RN-03`.

### Backend — contrato e qualidade
- [x] 39. Pasta monitorada: validação completa (fora de todas as raízes e de frio/backup nos dois sentidos, sem conter nem repetir outra pasta monitorada, sem diferenciar maiúsculas no Windows), conflito `409`, chaves i18n próprias; `kind: "watch_folder"` no `/storage-paths/check` (E11) — `RN-18`, `00/RN-40`.
- [x] 39.1. `kind: "watch_folder"` no `POST /storage-paths/check` (E11), para o "testar caminho" da tela — `RF-06`, `00/RN-40`.
- [x] 40. `WatchFolderDto` com situação (E9), última verificação e arquivos importados (contador persistido) — `RF-05`.
- [x] 41. Bibliotecas em qualquer raiz habilitada (E5) — `RN-16`.
- [x] 42. Situação da indexação: última varredura completa e próxima (E10); pendências por etapa incluindo checksum e texto de documento — `RF-01`.
- [x] 43. Mutações de bibliotecas, pastas monitoradas e `PUT /configuration/settings` com `applog.ErrorWithStack`; o 500 de `indexing/handler.go` com stack; `log.Print*` → `applog` em `libraries`, `watchfolders`, `internal/watcher` — `00/RN-42`.
- [x] 44. Chaves de erro de carga próprias em `GET /watch-folders` e `GET /libraries` — `00/RN-40`.
- [x] 45. Comentários de corpo fora de `worker/engine/` (`watcher.go`, `recursive_watcher.go`, `directory_index.go`, `worker.go`, `step_executors.go`, `job_scheduler.go`) e `internal/watcher/scanner.go`.

### Frontend
- [x] 46. Situação da indexação em Configurações → Indexação (em dia / indexando / com erro, última e próxima varredura, pendências por etapa), cada bloco com estado próprio — `RF-01`, `00/RN-30`, `RN-32`. Depende da 42.
- [x] 47. Tela de pastas monitoradas: lista (caminho, situação, última verificação, importados), adicionar com testar caminho, pausar/retomar, remover com confirmação, explicação de que os arquivos são movidos — `RF-05`, `RF-06`. Depende de 39 e 40.
- [x] 48. Bibliotecas: erro de carga com "Tentar de novo" (não lista vazia editável), erro do servidor no campo, testar caminho, trava só a linha — `RF-04`, `00/RN-10`, `RN-34`, `RN-41`.
  - [x] 48.1. `POST /libraries/:category/check` (`{"ok", "message"}`) com a mesma validação do `PUT` (dentro de raiz habilitada, existe, é pasta), para o "testar caminho" da tela — `RF-04`.
- [x] 49. "Reindexar esta pasta" só com pasta aberta (nunca cai em `scope: all`), progresso em %, e ao concluir invalida as telas dependentes — `RN-15`, `RF-07`, `CA-11`, `00/RN-35`.
- [x] 50. Render sem mock de `IndexingSettingsSection` e `LibrarySettingsSection` — `00/RN-30`.

Ordem: 29–38 → 39–45 → 46–50.

### Decisões do dono (indexação)
- 🚫 D8. Pastas monitoradas por eventos (fsnotify + estabilidade) em vez de polling de 60 s — o polling contraria RN-02/CA-06 para essas pastas. A lacuna 29 vale nos dois modos.
- 🚫 D9. Prioridade entre etapas (RN-10) e contra reprodução (RN-12/CA-10): basta limitar concorrência ou precisa de prioridade real de I/O? Só se mede no hardware.
- 🚫 D10. Varredura periódica: o primeiro ciclo espera o intervalo inteiro após o boot (coincide com o `startup_scan`). Aceitável?
- 🚫 D11. Eventos do watcher criam um job por arquivo (polui `/jobs`): agrupar por rajada ou esconder?
- 🚫 D12. `last_error` de jobs/etapas guarda erro cru de Go com caminho: sanitizar na origem (spec 15) ou mapear no cliente?
- CA-16 (watcher no Windows de produção) só se verifica no servidor real.
## C. Acesso pela rede (spec 22) — diagnóstico (2026-12-05)

**Como funciona hoje.** Whitelist em `accesscontrol/middleware.go` com `c.RemoteIP()` + `SetTrustedProxies(nil)` (`app.go:124`), `Unmap()`, loopback sempre liberado, `403 {"error", "ip"}`; é o primeiro `router.Use` (`routes.go:22`), antes de CORS, WebDAV, Swagger, `/api/v1`, `/assets` e a SPA. Cache `atomic.Value` de prefixos recarregado após cada mutação. CRUD em `/access-control/ips`, `GET /access-control/client-ip` devolve só `{"ip"}`. Descoberta UDP/mDNS fora do Gin. WebDAV (`internal/dav`) só com `WEBDAV_ENABLED`, raízes habilitadas pelo rótulo, lixeira e marcadores ocultos, frio só leitura; `RemoveAll` apaga direto do disco. Web: `AccessControlSettingsSection` (IP atual + "Adicionar este dispositivo", formulário, lista com switch e remover); sem seção WebDAV. Android: interceptor + `AccessDeniedScreen` com a mensagem do servidor. Mobile: 401/403 → literal "Unauthorized". Plugin: 403 vira `Init upload failed (403): <json>`.

**Atendido:** RN-01 (todas as rotas atrás do middleware), RN-02, RN-04, RN-05, RN-06, RN-08, RN-09 (404 sem a flag), RN-11; contrato de rotas; Android em CA-08.

### Escolhas técnicas (provisórias, revisáveis pelo dono)
- E12. Exclusão por WebDAV vai para a lixeira (provisório da spec D-01).
- E13. WebDAV continua ligado só por variável de ambiente (exige reinício); a tela de Configurações → WebDAV mostra a situação, o endereço e diz isso claramente (RF-05 permite).
- E14. Tela de bloqueio em HTML gerado no backend quando o `Accept` pede `text/html` e o caminho não é `/api/` nem `/dav/`; API segue com o JSON.
- E15. `GET /access-control/client-ip` cresce com `allowed` e a entrada que casa (`entry_id`, `entry_label`, `cidr`; loopback marcado à parte), sem endpoint novo.
- E16. Toda remoção de entrada confirma (00/RN-37); a da entrada do dispositivo em uso, e o desabilitar dela, avisam da perda de acesso (RN-07).

## C. Acesso pela rede — lacunas

### Backend — risco
- [x] 51. Sem service de acesso o middleware não é instalado e a API fica aberta (`routes.go:245-248`): falhar fechado, só loopback — `RN-01`.
- [x] 52. Exclusão por WebDAV vai para a lixeira em vez de apagar do disco (E12) — `RN-10`, `CA-11`.
- [x] 53. Reload do cache que falha depois de gravar deixa a lista defasada e responde 500 com a linha gravada — `RN-04`.
- [x] 54. Duplicata simultânea bate na `UNIQUE` e vira 500: violação de unicidade (`23505`) mapeada para duplicata — `RN-03`.

### Backend — contrato e qualidade
- [x] 55. Duplicata responde `409` (hoje `400`) — §8, `00/RN-40`.
- [x] 56. Tela de bloqueio HTML traduzida com o IP do dispositivo (E14) — `RF-06`, `CA-01`.
- [x] 57. `client-ip` informa se o IP está liberado e por qual entrada (E15), com a mesma normalização do middleware — `RF-01`.
- [x] 58. Endpoint pequeno de situação do WebDAV (`enabled`, caminho `/dav/`) — `RF-05`.
- [x] 59. Carga da whitelist no boot e reload com `applog.ErrorWithStack` (hoje `fmt.Printf`); mutações e `GET /access-control/ips` com stack no log de arquivo — `00/RN-42`.
- [x] 60. Comentários de corpo fora de `accesscontrol/` (middleware, service, repository) e dos trechos de `routes.go`/`app.go` desse domínio.
- [x] 61. Verificar no sistema rodando que arquivo criado por WebDAV entra no índice sem ação manual; corrigir se não entrar — `RN-10`, `CA-10`. Verificado em 2026-12-07 (MKCOL + PUT por `/dav/`): pasta e arquivo entram no índice sozinhos via watcher → `fs_event`, mas o arquivo entrou **duas vezes** — o scheduler executa o mesmo job duas vezes (o poll de `queued` reenfileira um job que saiu da fila em memória e espera vaga antes de virar `running`) e o `persist` é check-then-insert sem trava; 176 execuções dobradas nos logs de dev.
  - [x] 61.1. Claim atômico de job e de step (`queued → running` só se ainda `queued`); execução perdida no claim sai sem rodar — `21/RN-08`.
  - [x] 61.2. Índice único parcial em `home_file(path) WHERE deleted_at IS NULL` + insert que trata conflito; migration limpa duplicatas existentes religando as referências à linha mantida — `21/RN-08`.

### Frontend
- [x] 62. Estados da lista: carregando com rótulo, erro com a mensagem do servidor e "Tentar de novo" (sem formulário nem vazio por cima), vazio; erro do `client-ip` visível com nova tentativa — `00/RN-10`, `RN-30`, `RN-32`.
- [x] 63. Erro do servidor no campo do IP/faixa, valor mantido — `RF-03`, `CA-06`, `00/RN-41`.
- [x] 64. Situação do dispositivo atual: liberado ou não e por qual entrada; entrada marcada como "este dispositivo" — `RF-01`. Depende da 57.
- [x] 65. Remover com confirmação; remover ou desabilitar a entrada do dispositivo em uso avisa da perda de acesso (E16) — `RN-07`, `CA-07`, `00/RN-37`. Depende da 57.
- [x] 66. Editar entrada (nome e IP/faixa) — `RF-02`.
- [x] 67. Data de cadastro pelo formatador comum — `RF-02`, `00/RN-44`.
- [x] 68. Texto explicativo: sem senha e quem está na lista tem acesso total; mensagens de sucesso próprias por ação — `RF-04`, `00/RN-35`.
- [x] 69. Seção Configurações → WebDAV: situação, endereço para montar, instruções para Windows, Linux e Android, aviso de que ligar/desligar é por variável de ambiente com reinício (E13) — `RF-05`. Depende da 58.
- [x] 70. Render sem mock da seção de acesso (backend ausente, payload parcial); sai o comentário de `useAccessControlSettings.ts` — `00/RN-30`. O comentário já tinha saído na lacuna 62.

### Mobile e plugin
- [x] 71. Mobile (`AppError.java`): 403 mostra o `error` traduzido do servidor e o IP, não o literal "Unauthorized" — `CA-08`. O painel troca o "Offline" pela mensagem do servidor (que já traz o IP); 401/403 sem corpo mostra um texto próprio de acesso negado.
  - [x] 71.1. Painel bloqueado não passa da tela de conexão: o `ServerValidator` só aceita `200` em `/health`, e o servidor responde `403` ao IP fora da lista (verificado em 2026-12-07), então a descoberta acaba em "Servidor não encontrado". A validação reconhece o `403` da whitelist como servidor KuraNAS encontrado-mas-bloqueado e a tela de conexão mostra a mensagem do servidor com o IP — `CA-08`. Feito: o `403` com corpo `{error, ip}` conta como KuraNAS encontrado, o painel entra e mostra a mensagem do servidor (lacuna 71) até o IP ser liberado.
- [x] 72. Plugin: 403 da whitelist mostra a mensagem do servidor em vez do JSON cru — `CA-08`. Vale para init/chunk/complete do upload, reabertura da sessão híbrida e as leituras do `fetcher`; sem `error` no corpo, mantém status e corpo.

### Decisões do dono (acesso)
- 🚫 D9. Dispositivos atrás de NAT/bridge chegam com o IP do gateway; como `X-Forwarded-For` é ignorado (RN-05), liberar o gateway libera todos. Aceitar e documentar?
- 🚫 D10. "Liberar este dispositivo" por IPv6 cadastra o `/128`, que muda com a extensão de privacidade. Cadastrar o `/64`?

## D. Configurações e sistema (spec 23) — diagnóstico (2026-12-07)

**Como funciona hoje.** `/settings` é uma grade de painéis com âncora por seção, sem índice lateral, grupos nem busca. Aparência, idioma, players, indexação, capturas e IA dependem de um rascunho e do "Salvar" do rodapé (`useSettingsScreen.ts`); Backup, Tiering, Desligamento, provedores de IA e Vacuum têm "Salvar" próprio; acesso, bibliotecas e pastas salvam linha a linha. A falha de carga das seis seções do rascunho é um alerta único, sem "Tentar de novo", com os controles editáveis sobre os valores padrão. A web aplica tema, cor e movimento só depois do PUT; os players leem `settings.players.*`. Idioma é um só (servidor = interface). Desligamento: o `Scheduler` compara o minuto exato (`DueNow`), abre a contagem contada pelo servidor, `status`/`cancel` existem e a faixa está no shell; nenhuma atividade adia. Atualização: confere SHA-256 contra o `SHA256SUMS` (409 nas recusas), notifica uma vez por versão; a UI fica em `/about` e dispara sem confirmação; `SetShutdownFn` só é ligado no Windows, então no Linux troca o binário e não reinicia; aplicar troca o binário antes dos assets, sem rollback. `/about` devolve `statup_time` sem fuso e não tem dependências externas. `/downloads` lista nome, versão, requisito e tamanho. O assistente é loopback-only, nunca devolve segredos e faz cópia do `.env`, mas não valida `LANGUAGE`/`ENTRY_POINT`/`DB_PORT` e não distingue o 403 de loopback. Android: lê as preferências e não aplica nenhuma (`Theme.kt` fixa o escuro).

**Atendido:** RN-10, RN-11 (backend e web), RN-13 (mínimo de 3), RN-14, RN-15 e D-03, RN-18 (backend), RN-19, RN-21 (parcial), RN-22 (backend), RF-07; contrato §7 exceto `/configuration/dependencies` e `startup_time`.

### Escolhas técnicas (provisórias, revisáveis pelo dono)
- E17. Adiar o desligamento (RN-12) por fontes injetáveis: envios em partes abertos, jobs de backup/tiering em execução, reprodução recente de vídeo/música; estado `postponed` com motivo traduzido, reavaliado a cada tick, sem limite de adiamento.
- E18. Disparo do desligamento quando `agora ≥ horário` e ainda não disparou hoje, com o último disparo persistido e janela de tolerância curta para não desligar horas depois de um boot tardio.
- E19. Salvar ao alterar (RN-02) com atualização parcial por grupo; switch/select imediato, texto com debounce; "salvo" visível; recusa volta ao valor anterior com a mensagem no campo.
- E20. Atualização aplica os assets numa pasta temporária e troca por rename; qualquer falha restaura o binário anterior. Depois do 200 o cliente consulta `/update/status` até a versão mudar.
- E21. Dependências por `LookPath` + `-version` com timeout curto e cache; Ollama pelo daemon já existente.
- E22. Idioma: mantém um só (servidor = interface) até decisão do dono em D-01; RF-04 não se aplica enquanto for um só.
- E23. Android não edita configuração (spec §4): a chamada `updateSettings` morta sai.

## D. Configurações e sistema — lacunas

### Backend — risco
- [x] 73. Desligamento não considera atividade (E17): estado `postponed` com motivo traduzido, reavaliado a cada tick e de novo ao fim do aviso, notificação ao adiar, faixa web mostra o adiamento; primeira fonte: backup e migração de tier em execução — `RN-12`, `CA-09`. Verificado no backend local (2026-12-07): job `backup_run` em execução no minuto programado → `postponed` com o motivo e notificação; job concluído → aviso novo no tick seguinte; cancelar volta a `idle`.
  - [x] 73.1. Fonte: envio em andamento (envio em partes de Arquivos e de Capturas com atividade recente) — `RN-12`, `CA-09`. Também Takeout; atividade nos últimos 2 min. Verificado no backend local: sessão aberta em `/files/upload/init` no minuto programado → `postponed` ("há um envio de arquivos em andamento"); sessão cancelada → aviso no tick seguinte.
  - [x] 73.2. Fonte: reprodução de vídeo ativa — estado de reprodução não pausado, não concluído e atualizado nos últimos 2 min (web e Android sincronizam a cada poucos segundos) — `RN-12`. Verificado no backend local: cliente sincronizando `is_paused=false` no minuto programado → `postponed` ("há um vídeo sendo reproduzido"); pausado → aviso no tick seguinte.
  - [x] 73.3. Fonte: música tocando. Hoje o estado do player só é gravado em eventos (troca de faixa, pausa), sem indicar se está tocando: o estado ganha `is_playing` (campo novo, contrato só cresce; ausente = não tocando) e a web sincroniza a cada 30 s enquanto toca e `is_playing=false` ao sair da página; a fonte usa tocando + atualizado nos últimos 2 min — `RN-12`. Verificado no backend local: migration aplicada, `is_playing` vai e volta no PUT/GET; heartbeat tocando → `postponed` ("há uma música tocando"); PUT sem `is_playing` (cliente antigo) → aviso no tick seguinte.
  - [x] 73.4. Android: a música não sincroniza o estado do player com o servidor (`MusicApi.updatePlayerState` existe e nunca é chamado); sincronizar `is_playing` periodicamente enquanto toca — `RN-12`. O `PlayerConnection` cria o reporter (só existe quando há player); validado por testes unitários e pelo contrato verificado no backend local na 73.3, sem aparelho.
- [x] 74. Atualização no Linux troca o binário e responde "reiniciando" sem reiniciar (`SetShutdownFn` só no Windows) — `RN-16`, `CA-10`. Sem reinício próprio a resposta diz para reiniciar o serviço (`restart_required: true`) e o Sobre mantém o aviso fixo; reinício automático no Linux segue em D12. Validado por testes do handler (os dois casos) e seam test; aplicar uma versão real no ambiente local não foi feito (baixa do GitHub e troca o binário).
- [x] 75. Falha no meio da aplicação deixa a instalação quebrada (binário novo, `dist` apagado, sem rollback) e responde erro genérico (E20) — `RN-17`. Aplicação em duas fases (prepara `<dir>.new`, troca com `<dir>.previous`, binário por último) com rollback em qualquer falha; disco cheio, permissão e pacote ilegível com mensagem própria. Validado por testes com diretórios temporários (falha na preparação, na troca, no binário, sucesso com `.venv`); aplicar uma versão real localmente não foi feito.
- [x] 76. Assistente grava `LANGUAGE` fora dos idiomas, `ENTRY_POINT` inexistente e `DB_PORT` inválida, que impedem o boot: validar e recusar com 400 no campo — `RN-20`, `RN-21`. Resposta `{error, field}`; segredo nunca ecoado; `LANGUAGE`/`YTDLP_PATH` vazios aceitos (têm fallback), `ENTRY_POINT`/`DB_PORT` vazios recusados. Verificado no backend local: os cinco casos inválidos voltam 400 com o campo e o `.env` não muda.
- [x] 77. Gravação do `.env` não atômica e a resposta não diz onde ficou a cópia de segurança — `RN-20`. Grava em arquivo temporário na mesma pasta, `fsync` e `rename` (falha não toca o `.env`, sem temporário sobrando, `0600`); cópia com milissegundos e criação exclusiva (dois salvamentos no mesmo segundo não sobrescrevem o original); `PUT /configuration/env` devolve `backup_path` (campo novo, só quando havia `.env`). Verificado no backend local: dois PUT seguidos → duas cópias distintas, a primeira igual ao `.env` original; a tela mostra o caminho na 105.
- [x] 78. Agendamento pelo minuto exato pula o dia com um tick perdido e pode disparar duas vezes após reinício no mesmo minuto (E18). Dispara quando o horário já passou há menos de 10 min (inclui a ocorrência de ontem, para horários perto da meia-noite); o dia da ocorrência que abriu o aviso fica em `app_settings` (`auto_shutdown_last_fired_day`), lido no primeiro tick — reinício ou cancelamento não disparam de novo. Verificado no backend local: horário 4 min no passado → aviso aberto no tick seguinte e dia gravado; cancelar e reiniciar o backend dentro da janela → continua `idle`.
- [x] 79. "Sugerir horário" mistura reinícios (atualização, parada do serviço) com desligamentos reais — `RN-13`. Evento novo `MACHINE_SHUTDOWN` (migração 0090) gravado só quando o sistema operacional desliga: no Windows pelo `Shutdown` do serviço (kardianos chama no `SERVICE_CONTROL_SHUTDOWN`, distinto do `Stop`), no Linux quando `systemctl is-system-running` diz `stopping`; a mediana usa só esse evento. O histórico antigo de `SHUTDOWN` (paradas de processo) deixa de contar: a sugestão volta a aparecer depois de 3 desligamentos reais. Verificado no backend local: 0090 aplicada, constraint aceita o tipo novo, os 145 `SHUTDOWN` de dev não entram (`available: false`). Desligamento real da máquina não foi exercitado.
- [x] 80. 500 de atualizador e assistente sem stack no log de arquivo — `00/RN-42`. Todo 500 de `/update/*` e `/configuration/env*` passa por `respondServerError`/`respondEnvServerError`: log de arquivo com método, rota, status, erro original e stack (antes o assistente sem `logService` não registrava nada e o resto só tinha operação + stack). Verificado no backend local: `.env` sem permissão de leitura → `GET /configuration/env` 500 e a linha `method=GET path=/api/v1/configuration/env status=500` com o erro e o stack no log.

### Backend — contrato e qualidade
- [x] 81. `/configuration/about` ganha `startup_time` (RFC3339 com fuso), `build_date` e `server_language`, mantendo `statup_time` — `RF-08`, §7, `00/RN-44`. `build_date` vem de `api.BuildDate` (ldflags; o job `version` do release calcula um instante UTC único para as duas compilações; vazio em dev); `server_language` é o idioma em que o servidor responde (`LANGUAGE` válido ou `en-US`), separado do `lang` das preferências. Verificado no backend local com `BuildDate` injetado: os quatro campos na resposta. A tela usa na 97.
- [x] 82. `GET /configuration/dependencies` (ffmpeg, yt-dlp, Ollama) com `installed`, `version` e `enables` traduzido (E21) — `RF-10`, `CA-14`. Domínio novo `dependencies` com sondas injetadas pela borda (`internal/app`): ffmpeg por `LookPath` + `-version` (3 s), yt-dlp pela detecção do `ingest` (sem GitHub), Ollama pelo `GetStatus` do daemon (parado conta como não instalado); cache de 30 s; campo extra `unavailable_without` traduzido. Verificado no backend local: ffmpeg 8.0.1 instalado, yt-dlp e Ollama ausentes, como na máquina; segunda chamada sai do cache (11 ms). A tela usa na 98.
- 🚫 83. Situação dos processos de fundo para o Sobre — `RF-08`. Depende de D14 (quais processos contam); segue para a 84.
- [x] 84. `PUT /configuration/settings` zera grupos omitidos (bools não-ponteiro): atualização parcial por grupo, pré-requisito do salvar ao alterar — `RN-02`. Grupos do pedido viram ponteiros: ausente mantém o salvo e não é validado, presente substitui o grupo inteiro (dentro de `indexing` as chaves ausentes seguem mantidas); `{}` não muda nada; quem manda tudo (web) não muda de comportamento. Verificado no backend local: PUT só com `appearance` muda só aparência (players, indexação, idioma, capturas, IA iguais); `{}` → 200 sem mudança.
- [x] 85. Valor inválido em `accent_color`, `image_slideshow_seconds` e idioma vira erro genérico: mensagem própria por campo com `field` no corpo — `RN-03`, `CA-03`. `SettingsFieldError` (mantém as sentinelas para `errors.Is`) cobre também tema, intervalo da varredura e caminho das capturas; 400 `{error, field}` com `field` = `<grupo>.<chave>`. Verificado no backend local: cor, apresentação, idioma, caminho relativo e intervalo 0 voltam 400 com a mensagem do campo.
- [x] 86. Chaves `ERROR_UPDATE_CHECKSUM_*`/`ERROR_UPDATE_PACKAGE_TOO_LARGE` sem acento — i18n. Também `ERROR_UPDATE_STATUS`; os textos (pt-BR e en-US) passam a dizer, como os outros erros de atualização, que a versão atual continua funcionando. Verificado no backend local pelo catálogo servido em `/configuration/translation`.
- [x] 87. "Próxima execução" do desligamento calculada no fuso do navegador: o servidor informa o próximo instante (`next_run_at`) — `RF-06`, `00/RN-44`. GET/PUT `/auto-shutdown/settings` devolvem `next_run_at` (ISO com offset; `null` desligado; pula o dia já disparado ou cancelado; dentro da janela de 10 min ainda é hoje); a web mostra esse instante das configurações salvas com o formatador do app e não manda o campo no PUT; sai o cálculo local (`nextShutdownExecution`). Verificado no backend local: às 00:53 com 03:00 → `2026-12-08T03:00:00-03:00`; desligado → `null`.
- [x] 88. Comentários de corpo em `updater`, `configuration` (env/wizard), `autoshutdown`, `distribution` e nos hooks web de configurações/desligamento/assistente/downloads; `extractBackendError` duplicado sai para `extractBackendErrorMessage`. Varredura por AST: `updater`, `configuration`, `autoshutdown` e `distribution` já não tinham comentário de corpo; saiu o do grupo `/env` em `routes.go`. Web: comentários de corpo fora dos hooks de configurações, e-mail, IA, assistente e lixeira; as cinco cópias locais de `extractBackendError` e o `resolveBackendError` do assistente passam a usar `extractBackendErrorMessage` (mensagem vazia do servidor cai no texto genérico em vez de toast vazio). Refatoração sem mudança de comportamento; testes dos hooks verdes.

### Frontend
- [x] 89. Falha de carga das seções do rascunho e do desligamento: erro com "Tentar de novo" por seção, sem formulário sobre valores padrão (que salvaria por cima da configuração real) — `RN-05`, `CA-04`, `00/RN-30`. `SettingsSectionLoadError` (mensagem do servidor ou genérica + `SETTINGS_SECTION_RETRY`) em indexação, capturas, IA, players, aparência e idioma via `SettingsDraftSection`, e no desligamento; sem documento carregado não há controles, chips nem rodapé de salvar; refetch que falha com dados já carregados não bloqueia; em indexação, situação da varredura e etapas pendentes (consultas próprias) continuam visíveis. Validado por testes de integração (primeira carga falha, "Tentar de novo" traz o formulário com os valores reais); não exercitado em navegador.
- [x] 90. Salvar ao alterar em aparência, idioma, players, indexação, capturas e IA (E19); sai o rodapé e o rascunho — `RN-02`, `CA-02`, `RF-03`, `CA-05`. Depende da 84. `useSettingsAutoSave`: switch/select salva na hora, texto (caminho das capturas, intervalo da varredura) 800 ms após a última tecla ou ao sair do campo; o PUT leva só o grupo alterado; "Salvando…"/"Salvo" por seção; recusa volta ao valor salvo com a mensagem do servidor no campo (`field`) ou na seção; intervalo inválido não é enviado. Saem rascunho, `buildSettingsDraft`, Salvar/Reset e as chaves órfãs. Validado por testes de hook, seam e integração (PUT só com o grupo, 400 revertendo); não exercitado em navegador. Conhecido: duas gravações do mesmo grupo cujas respostas cheguem fora de ordem podem deixar o cache com a resposta mais antiga até o próximo carregamento.
- [x] 91. Seções com "Salvar" próprio (Backup, Tiering, Desligamento, provedores de IA, Vacuum) migram para salvar ao alterar, uma por commit — `RN-02`. Validado por testes de hook, seam e integração por seção; não exercitado em navegador.
  - [x] 91.1. Backup: salva ao alterar com `useSectionAutoSave` (genérico para um objeto de configurações, reaproveitado nas próximas); sai o Salvar e o snackbar; recusa volta ao salvo com a mensagem no campo ou na seção.
  - [x] 91.2. Tiering: salva ao alterar com `useSectionAutoSave` (agora com teste próprio); tela em MiB, grava bytes; sai o Salvar. Saem também as validações de objeto inteiro que ficaram sem uso (`isTieringNumbersValid`, `isBackupNumbersValid`, `withoutFieldError`).
  - [x] 91.3. Desligamento: salva ao alterar (switch na hora; horário e período de aviso com debounce e ao sair do campo; "Sugerir horário" salva pelo mesmo caminho); a próxima execução vem da resposta do PUT; recusa do servidor (sem `field`) aparece na seção e volta ao valor salvo; payload malformado vira erro de carga com "Tentar de novo".
  - [x] 91.4. Provedores de IA: um cartão por provedor (`AIProviderSettingsCard` + `useAIProviderAutoSave`), cada um salva ao alterar com um PUT só do provedor; `params` remontado preservando chaves não editáveis; prioridade e tempo-limite inválidos não são enviados; saem o Salvar por provedor e os snackbars.
  - [x] 91.5. Vacuum (robô local e nuvem): texto com debounce e ao sair do campo, região na hora; segredos (`local_key`, `access_secret`) só ao sair do próprio campo e se não vazios (`blurOnlyFields` no `useSectionAutoSave`), nunca no debounce nem ao desmontar; teste de conexão bloqueado enquanto há valor pendente ou gravação em curso; saem os Salvar e as notificações.
- [x] 92. Autoplay do próximo vídeo lê o padrão do cliente enquanto as configurações carregam: verificar e corrigir em dispositivo novo — `RN-09`, `CA-07`. Confirmado: o `useState` congelava no mount o padrão do cliente (`true`) e ignorava o valor do servidor que chegava depois. Agora o valor é derivado: preferência do dispositivo (se houver) ou o `players.autoplay_next_video` atual; a escolha local continua valendo sobre o servidor (58.1 segue 🚫). Teste de regressão: servidor `false` chegando após o mount não deixa a contagem rodar.
- [x] 93. Índice lateral agrupado (Geral, Arquivos, Rede, Mídia e IA, Sistema; lista em tela estreita) e seções faltantes `update`, `about`, `trash` — `RN-06`, `RF-01`. Catálogo com `group` na ordem do RF-01 (Vacuum provisoriamente em Sistema, D16); `SettingsIndex` fixo em tela larga e `select` com grupos abaixo de 900 px; seções novas `trash` (retenção + link para a Lixeira) e `about` (versão + link para o Sobre); `update` entra na 96. Pendências menores: sem destaque da seção visível; títulos de grupo e de seção são ambos `h2`.
- [x] 94. Busca dentro das configurações — `RF-02`. Depende da 93. Campo no índice (largo e estreito) que filtra por rótulo, descrição e palavras-chave traduzidas (`SETTINGS_SEARCH_KEYWORDS_*`), sem diferenciar acento e caixa; seções e grupos sem resultado ficam ocultos (`hidden`, sem desmontar, para não perder edição); "sem resultados" no índice; Esc e botão limpam; Enter vai e rola até a primeira seção.
- [x] 95. Atualizar pede confirmação com o aviso de até 1 minuto fora e reprodução interrompida; progresso, resultado, link das novidades; erro de verificação com a mensagem do servidor e "Tentar de novo" — `RN-16`, `RF-09`, `CA-10`. `UpdatePanel` (`components/update`), reaproveitável na 96: status com link das novidades, erro de verificação com "Tentar de novo", diálogo de confirmação, progresso durante o POST, resultado no painel (aviso fixo de reinício quando `restart_required`), recusa/falha com o texto do servidor e nova tentativa. Validado por testes de integração com `apiBase`; aplicar uma versão real não foi feito. Sem acompanhamento automático da troca de versão após o reinício.
- [x] 96. Seção "Atualização" em Configurações com âncora `update`; a notificação de versão nova aponta para ela — `RF-01`, `RN-06`. Depende da 93. `UpdateSettingsSection` com o `UpdatePanel` em Sistema (entre Desligamento e Sobre, com palavras-chave de busca); a notificação (`target screen update`) abre `/settings#update` e a de lixeira `/settings#trash` (antes só `/settings`).
- [x] 97. Sobre: data de início e tempo ligado por `startup_time`, data da versão instalada, idioma do servidor rotulado, processos de fundo — `RF-08`. Depende da 81 (e 83). "Ligado desde" e tempo ligado pelo `startup_time` (com fuso; `statup_time` como reserva para servidor antigo), "Data da versão" pelo `build_date` ("Não informada" em compilação de dev), "Idioma do servidor" rotulado; processos de fundo ficam com a 83 (🚫 D14).
- [x] 98. Sobre mostra as dependências externas, o que habilitam e o que fica indisponível — `RF-10`, `CA-14`. Depende da 82. `ExternalDependenciesPanel` no Sobre (serviço `dependencies.ts`): um cartão por dependência com nome legível, instalada/não instalada, versão e o texto do servidor do que habilita; ausente destaca o que fica indisponível e leva às configurações (yt-dlp, provedores de IA); erro com "Tentar de novo".
- [x] 99. Atalhos do Sobre: tarefas e onde ficam os logs no servidor — `RF-11`. Backend: `/configuration/about` devolve `log_dir` (pasta absoluta do log de arquivo; vazio sem log em arquivo), verificado no backend local. Web: ferramentas Tarefas e Assistente de configuração (avisando que só abre no próprio servidor) e o cartão Logs com o caminho copiável e a dica `kuranas-*.log`; sem `log_dir`, "indisponível neste servidor".
- [x] 100. Aplicativos: plataforma, checksum copiável, instruções do APK, erro com mensagem do servidor e "Tentar de novo", carregando — `RN-22`, `RF-12`, `00/RN-10`. `DownloadCard` por item: plataforma, versão, requisito, tamanho, SHA-256 truncado com copiar (valor completo no título), "Como instalar" recolhível por plataforma (Android, app legado pelo `id`, extensão do navegador sem loja); erro com a mensagem do servidor e "Tentar de novo"; resposta que não é lista vira erro.
- [x] 101. Aplicativos: no celular Android o app Android vem em destaque — `RF-13`. Aparelho Android detectado pelo `userAgent`: o app Android atual (não o legado) vai para o topo com o selo "Recomendado para este aparelho" e borda de destaque; fora do Android a ordem do servidor não muda. Validado por testes; não exercitado em aparelho.
- [x] 102. Aplicativos: vazio explica que o servidor não tem pacotes publicados — `RF-14`. O vazio ganha a explicação: os pacotes acompanham cada versão do KuraNAS e voltam ao atualizar o servidor (Configurações → Atualização).
- [x] 103. Assistente fora do servidor explica que só funciona no próprio servidor (403 distinto de falha de rede/500) — `RN-18`, `CA-13`. Backend: a recusa traz `reason: "loopback_only"` (o 403 da lista de acesso tem `ip`, sem `reason`); verificado no backend local com um IP de rede liberado temporariamente na lista → 403 com o motivo. Web: `classifyEnvLoadFailure` separa loopback (explicação + link para Configurações, sem nova tentativa), servidor inacessível e outros erros (mensagem do servidor + "Tentar de novo").
- [x] 104. Assistente valida cada passo antes de avançar; teste de banco/caminho com erro visível — `RF-15`, `RN-21`, `00/RN-33`. `validateEnvField` espelha as regras do servidor (inteiro positivo, booleano, porta 1–65535, origens, chave de token de 32 bytes, obrigatórios); "Avançar" bloqueado com a mensagem no campo; "Testar conexão" e "Testar caminho" com resultado visível (falha no banco avisa, não bloqueia); recusa do PUT com `field` volta ao passo do campo e mostra a mensagem do servidor nele.
- [x] 105. Revisão do assistente mostra valor anterior → novo, onde fica a cópia de segurança e como reiniciar; "vale após reiniciar" junto de cada campo — `RF-16`, `RN-20`, `RN-04`. Revisão lista só o que mudou como "anterior → novo" (segredos só "não configurado → configurado"/"configurado → alterado"); depois de salvar, o painel mostra o `backup_path` copiável (ou que não havia arquivo anterior) e como reiniciar no Windows (`services.msc` ou `kuranas.exe stop/start`) e no Linux (genérico, D12); aviso único de "vale após reiniciar" em cada passo.
- [x] 106. Render sem mock e seam tests: aparência/idioma/players, desligamento (incl. cancelar), Sobre, Aplicativos, assistente — `00/RN-30`. Auditoria por área: faltavam render sem mock de Configurações, payload parcial em Sobre/atualização/dependências/Aplicativos/assistente e seam tests com `apiBase` do assistente (GET/PUT env, test-db, test-path) e de players/idioma; acrescentados.
  - [x] 106.1. Aplicativo sem `size_bytes` mostrava "NaN KB": o tamanho só aparece quando o servidor o envia.
  - [x] 106.2. Configurações caíam inteiras quando uma lista vinha em outro formato (`loadedLibraries is not iterable`, `entries.map`, `accounts.map`): `getLibraries`, `getAllowedIPs`, `getEmailAccounts`, `getAIProviders`, `listOllamaModels` e `getStorageRoots` tratam `null` como lista vazia (o Go serializa lista vazia assim) e outro formato como erro da seção; teste com todos os endpoints respondendo `{}`. Fora das Configurações, outros 17 serviços de lista seguem sem essa checagem (analytics, vídeos, assistente, arquivos, diário, ingestão) — fica para a revisão de cada funcionalidade.

### Android
- [x] 107. Aplicar tema (claro/escuro/sistema), cor de destaque e redução de movimento do servidor, com cache local para não piscar — `RN-07`, `CA-05`. Android: `AppearanceRepository` busca `appearance` ao iniciar/retomar (com servidor configurado), guarda em DataStore e o `MainActivity` aplica o valor em cache antes do primeiro quadro (leitura bloqueante curta); `KuranasTheme` escolhe claro/escuro/sistema e o esquema por cor de destaque (tons da web); `LocalReduceMotion` desliga as transições do `NavHost`. Mudança no servidor chega no próximo retorno ao app (sem push). Validado por testes unitários e build; não exercitado em aparelho.
- [x] 108. Players e galeria usam as preferências do servidor (próximo vídeo, progresso, fila, apresentação) — `RN-09`, `CA-07`. Android: a mesma busca da 107 grava `players` em `PlayerPreferencesCache`; o vídeo passa a avançar sozinho ao terminar quando `autoplay_next_video` (antes não avançava) e só retoma a posição salva quando `remember_video_progress`; o estado de reprodução (vídeo e música) continua sendo enviado sempre, porque é o que o desligamento automático usa para esperar (73.2, 73.4). O Android não restaura fila de música nem tem apresentação de fotos: `remember_music_queue` e `image_slideshow_seconds` ficam em cache sem consumidor. Validado por testes unitários; não exercitado em aparelho.
- [x] 109. Sai `ConfigApi.updateSettings` (DTO incompleto apagaria valores num PUT) (E23). Não tinha chamador; o Android só lê as configurações. Validado por build e testes unitários.
- [x] 110. Configurações do Android: situação real do servidor, tempo ligado como duração, versão do app, link da atualização — `RF-17`. O cartão do servidor mostra "Conectado" ou "Sem conexão" pelo resultado de `/configuration/about`, com a mensagem e "Tentar de novo"; tempo ligado como duração ("Ligado há 3 d 4 h 12 min") pelo `startup_time` (legado `statup_time` no fuso do aparelho como reserva); versão do app (`BuildConfig.VERSION_NAME`); "Ver novidades" abre o `release_url` da atualização. Contrato conferido no backend local (`startup_time` com offset, `release_url` em `/update/status`); validado por testes unitários e build, não exercitado em aparelho.

### Decisões do dono (sistema)
- 🚫 D11. Idioma (spec D-01): um só para servidor e interface (como hoje) ou dois com aviso quando diferem? Dois exige preferência por dispositivo no cliente. Provisório: um só (E22); RF-04 fica parado.
- 🚫 D12. Linux de produção: como o processo é supervisionado (systemd, Docker)? A 74 assume que sair basta para o supervisor reiniciar.
- 🚫 D13. Porta do servidor configurável no assistente (`RF-15`)? Hoje `:8000` é fixa e muda descoberta, OAuth e apps; provisório: o passo Geral não oferece porta.
- 🚫 D14. O que conta como "processos de fundo" no Sobre (workers de indexação, agendador de desligamento, verificador de atualização, backup/tiering)?
- 🚫 D15. Faixa de contagem do desligamento também no app Android, ou a notificação basta?
- 🚫 D16. Grupo das seções Vacuum no índice (a spec não as lista).
