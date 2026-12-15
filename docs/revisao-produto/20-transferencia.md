# 20 — Transferência entre dispositivos

Spec: [`docs/especificacao/03-transferencia-entre-dispositivos.md`](../especificacao/03-transferencia-entre-dispositivos.md) + [`00`](../especificacao/00-padroes-transversais.md). Entregue antes pelas tasks [24](../melhorias/24-android-enviar-arquivos.md), [34](../melhorias/34-envio-em-partes-backend.md), [35](../melhorias/35-envio-em-partes-web.md), [36](../melhorias/36-android-download-em-fluxo.md), [37](../melhorias/37-android-transferencias-em-segundo-plano.md) e [38](../melhorias/38-android-envio-automatico-da-camera.md).

## Diagnóstico (2026-12-15)

**Backend** (`internal/api/v1/files/`, rotas `app/routes.go:309-316`). Envio em partes completo: `init`/`chunk`/`GET :upload_id`/`complete`/`DELETE`, retomada de sessão equivalente, `already_exists` por SHA-256, `507` por espaço, `409` com `received_size`, sessão fora das raízes publicada por `os.Rename`, `Chtimes` com `modified_at`, expiração de 24 h. Download por `http.ServeContent` (Range, 206, `Last-Modified`, `filename*=`), pasta e seleção em zip em fluxo. Faltam: logs de erro sem método/rota/status e 4xx esperados logados como falha com stack, mais duas escritas no banco por parte (00/RN-42); o gzip global comprime `/files/download*` — **verificado no backend local**: com `Accept-Encoding: gzip`, 200 sai `Content-Encoding: gzip` e o 206 de um `Range` devolve corpo comprimido com `Content-Range` dos bytes originais (RN-19, CA-10, CA-12); zip com segundos no nome, falha no meio entregue como zip íntegro, pasta vazia omitida (RN-20, CA-11); sem resumo de quantidade/tamanho antes do zip (RF-10); `POST /files/upload` grava direto no destino com `O_TRUNC` (parcial visível; `replace` destrói o original), sem espaço livre, checksum nem `modified_at` (RN-02, RN-05, RN-07, RN-10); nome inválido recusado em vez de ajustado, e `..` dentro do nome recusado (RN-11, CA-07); `complete` relê o arquivo inteiro para o SHA-256 dentro da requisição (RN-39).

**Web** (`features/files/upload/`, `service/fileUpload.ts`). Fila no shell com 3 envios simultâneos, conflito "Perguntar" com aplicar a todos, arrastar-e-soltar, pasta, velocidade e tempo restante, cancelar/tentar de novo, aviso ao sair; acima de 64 MB envio em partes com checksum, realinhamento no 409 e "aguardando conexão". Download por `<a download>`. Faltam: caminho ≤64 MB sem checksum, data original nem "aguardando conexão" (RN-05, RN-06, RN-10, CA-04); envio nas telas de Imagens, Música e Vídeos (RF-02); colar imagem (RF-01); resumo do lote, progresso geral e item concluído levando ao arquivo (RF-04, RF-05, RN-08); listas de imagens/música/vídeos não atualizam ao fim do envio (RF-08, 00/RN-35); zip grande sem confirmação e "Baixar" ausente no visualizador e nos detalhes (RF-09, RF-10); falha de download sem a mensagem do servidor (00/RN-33).

**Android** (`feature/transfers`, `feature/files`, `feature/cameraupload`). Transferências em Room + WorkManager em primeiro plano com notificação por lote; `ChunkedUploader` com retomada, 409, 404 reabre sessão, 507 e rede; Compartilhar com destino lembrado; envio da câmera com permissões e destino `AAAA/MM`; `StreamingDownloader` para o MediaStore com `Range` e sem parcial; visualizador com Baixar/Abrir com/Compartilhar. Faltam: data original perdida em Compartilhar (cópia para `outbox` sem `setLastModified`, MediaStore sem `COLUMN_LAST_MODIFIED`) e na câmera (RN-10, CA-08); pastas descartadas em silêncio no baixar seleção; "Baixar" no menu do item (RF-17); testes do uploader com JSON escrito à mão; cópia para `outbox` sem conferir espaço no aparelho.

### Escolhas técnicas (provisórias, revisáveis pelo dono)
- E1. Helper único de 5xx do pacote `files` (método, `FullPath`, status, IP, erro, stack em `applog`); 4xx esperados (conflito, offset, sessão expirada) sem stack; sai o log de banco por parte, fica no `init` e no `complete`.
- E2. O gzip exclui `/files/download`, `/files/download-zip`, `/files/blob` e `/files/upload*`; teste pela cadeia real de `RegisterRoutes`.
- E3. Zip `kuranas-AAAAMMDD-HHMM.zip`; arquivo que não abre antes de começar a entrada é pulado e listado num `.txt` traduzido dentro do zip (o resto chega e o usuário sabe o que faltou); falha no meio de uma entrada ou na listagem da pasta aborta a conexão sem escrever o diretório central (nunca um zip truncado que parece íntegro); pastas, inclusive vazias, entram como entradas de diretório.
- E4. `GET /files/download-zip/summary?ids=` → `{file_count, total_size_bytes}`; a web confirma acima de 1 GB ou 1000 arquivos.
- E5. `POST /files/upload` grava em arquivo temporário oculto no destino e renomeia no fim (falha descarta; `replace` só troca depois de completo) e confere espaço livre pelo tamanho de cada parte (`507`) — sem mudar o contrato.
- E6. O servidor troca caracteres proibidos por `_` e informa o nome ajustado (campo novo opcional no `init` e no resultado do `/files/upload`); `..` só é recusado como nome exato.
- E7. SHA-256 incremental a cada `chunk`, guardado na sessão; `complete` só compara e renomeia.
- E8. Web: envio nas bibliotecas pelo mesmo padrão de Documentos (pasta padrão de `/libraries`); invalidação ao fim do envio inclui imagens, música e vídeos.
- E9. Painel: "N de M arquivos · X de Y" no cabeçalho, resumo final (enviados, já existiam, falharam) e item concluído como link para o arquivo.
- E10. Android: `UploadRequestItem` ganha a data de modificação (MediaStore `DATE_MODIFIED`/`DATE_TAKEN`); Compartilhar preserva a data na cópia; a câmera repassa a data da mídia.
- E11. Android: menu "⋯" por item no explorer com "Baixar"; pasta no baixar seleção avisa em vez de sumir, até D3.

## Lacunas

### Backend
- [x] 01. Logs de erro de `files` com método, rota e status; 4xx esperados sem stack; sem log de banco por parte — E1, `00/RN-42`. Rotas de transferência (`POST /files/upload`, `init`, `chunk`, `GET :upload_id`, `complete`, `DELETE`, download/blob, zip): `handler_transfer_error.go` loga 5xx com método, rota (`FullPath`), status, IP e stack e recusas esperadas (`FileOperationError` < 500, validação 400, offset 409) como `WARN` sem stack; o registro de banco é finalizado por `logger.FailedLog` + `UpdateLog`, sem passar por `CompleteWithErrorLog` (que duplicaria no arquivo). O chunk não grava mais no banco. Contrato HTTP igual. Os demais handlers do pacote seguem com `respondFileOperationError`. Testes capturam o log: 500 nas seis rotas com campos e stack e sem erro cru na resposta; recusas sem stack com o corpo de antes (inclusive `received_size`); chunk sem nenhuma chamada ao logger; lookup/abertura com erro genérico logam e 404 não. Verificado no backend local: chunk com sessão inválida e com offset -1 → 400 e `WARN transfer request refused method=POST path=/api/v1/files/upload/chunk status=400` sem stack; envio em partes completo (`init` → `chunk` → `complete`) sem nenhuma linha `UploadChunk` nova na tabela `log`; arquivo de teste removido.
- [x] 02. Download fora do gzip global — E2, `RN-19`, `CA-10`, `CA-12`. `newResponseCompressionMiddleware` (`internal/app/response_compression.go`) exclui do gzip as rotas de bytes: download, download-zip, blob, upload, `/files/stream`, `/files/video-stream`, `/video/stream/...` e o stream transcodificado de faixa (`^/api/v1/music/tracks/[^/]+/stream$`); o restante (JSON) segue comprimido. O mesmo defeito atingia áudio e vídeo com `Range`, por isso entram juntos. Testes: com o middleware de produção e handlers por `http.ServeContent`, cada rota responde sem `Content-Encoding`, com o `Content-Length` real e o 206 com o recorte exato (falha sem as exclusões); JSON continua gzip; o padrão da música não pega capa nem a lista; as rotas excluídas continuam registradas em `RegisterRoutes`. Verificado no backend local com `Accept-Encoding: gzip`: download e blob 200 com `Content-Length: 2939` e 206 `bytes 100-2938/2939` sem gzip; stream de áudio 206 `bytes 0-1023/16635` sem gzip; `/documents` segue gzip.
- [x] 03. Zip: nome com minuto, falha no meio abortada, pasta vazia incluída — E3, `RN-20`, `CA-11`, `00/RN-27`. Nome `kuranas-AAAAMMDD-HHMM.zip`. Arquivo ilegível antes da entrada é pulado e listado em `ZIP_SKIPPED_ENTRIES_FILE_NAME` ("ARQUIVOS-NAO-INCLUIDOS.txt") com o cabeçalho traduzido e os caminhos. Falha de listagem, de cabeçalho ou de cópia aborta: o diretório central não é escrito e a conexão é sequestrada pelo writer de baixo (`Unwrap` → `http.Hijacker`; o `Hijack` do gin recusa depois do corpo e o `Recovery` engole `ErrAbortHandler`) e fechada, então o cliente vê o download falhar; log com rota e stack. Pastas selecionadas e subpastas, vazias ou não, viram entradas de diretório. Testes: nome por regex; pastas vazia e aninhada como entradas; arquivo sumido listado no relatório sem entrada vazia e o resto entregue; sem falha não há relatório; falha de listagem gera corpo que não abre como zip e log com rota/status/stack; com servidor HTTP real o cliente recebe erro de leitura (o teste falha sem o hijack). Verificado no backend local: `download-zip?ids=970,872` → `kuranas-20261215-1859.zip`, zip íntegro com `teste-task44/`, os seis documentos e `faixa1.mp3`.
- [ ] 04. Resumo de quantidade e tamanho antes do zip — E4, `RF-10`.
- [ ] 05. `POST /files/upload` em arquivo temporário com renomeação no fim e espaço livre conferido — E5, `RN-02`, `RN-07`.
- [ ] 06. Nome inválido ajustado e informado em vez de recusado — E6, `RN-11`, `CA-07`.
- [ ] 07. `complete` sem reler o arquivo (SHA-256 incremental) — E7, `RN-39`.
- [ ] 08. Testes de upload e download pela cadeia real de middlewares.

### Web
- [ ] 09. Envio nas telas de Imagens, Música e Vídeos — E8, `RF-02`.
- [ ] 10. Listas de imagens, música e vídeos atualizam ao fim do envio — E8, `RF-08`, `00/RN-35`.
- [ ] 11. Painel com progresso geral, resumo do lote e item concluído levando ao arquivo — E9, `RF-04`, `RF-05`, `RN-08`.
- [ ] 12. Colar imagem da área de transferência envia para a pasta atual — `RF-01`.
- [ ] 13. Confirmação de zip grande — depende da 04, `RF-10`.
- [ ] 14. "Baixar" no visualizador de Arquivos e no painel de detalhes — `RF-09`.
- [ ] 15. Falha de download com a mensagem do servidor — `00/RN-33`, `RN-22`.

### Android
- [ ] 16. Data original preservada em Compartilhar e no envio da câmera — E10, `RN-10`, `CA-08`.
- [ ] 17. "Baixar" no menu do item do explorer — E11, `RF-17`.
- [ ] 18. Baixar seleção com pasta avisa em vez de descartar em silêncio — E11, depende de D3.
- [ ] 19. Testes do uploader com a resposta real do backend (golden).
- [ ] 20. Compartilhar confere espaço no aparelho antes de copiar para o `outbox` e avisa quando falta.

### Decisões do dono
- 🚫 D1. Caminho curto da web (≤64 MB) por `/files/upload` ou tudo por envio em partes: hoje a spec congela a rota (§7), e o caminho curto não tem checksum ("já existia"), data original nem "aguardando conexão" (`RN-05`, `RN-06`, `RN-10`, `CA-04`).
- 🚫 D2. Retomar envio da web depois de recarregar ou fechar a aba (`RN-06` diz "reinício do aplicativo"; a task 35 deixou fora).
- 🚫 D3. Zip de pasta no Android: baixar o zip como arquivo ou deixar de fora.
- 🚫 D4. Pedir `ACCESS_MEDIA_LOCATION` para manter o GPS das fotos enviadas pela câmera (permissão extra, privacidade).
- 🚫 D5. Acesso parcial a fotos (`READ_MEDIA_VISUAL_USER_SELECTED`, Android 14+) no envio da câmera.
- 🚫 D6. Limite de 1000 itens do zip: aviso orientando ou teto maior.
- 🚫 D7. Limite de tempo do foreground service `dataSync` no Android 15 para backlog grande da câmera (exige aparelho real).

## Achados fora do escopo
- [x] A1. `mark_deleted` falhava a cada startup desde 2026-12-07 (visto no log local durante a lacuna 03): restaurava uma linha excluída de um caminho que já tinha outra linha ativa (registro velho de `webdav-ca10`), batia em `home_file_active_path_unique` e o passo inteiro falhava — as demais exclusões e restaurações do mesmo passo não aconteciam. Correção: antes de restaurar, `hasActiveTwinAtSamePath` consulta `GetFileByNameAndPath` (que prefere a linha ativa); havendo outra linha ativa no caminho, a excluída fica como está. Teste Postgres com a linha velha + a ativa no mesmo caminho e outro arquivo sumido: o passo não falha, o sumido é marcado e as duas linhas continuam (falha sem a correção com o mesmo erro do log). Verificado no backend local: `startup_scan` passou de `partial_fail` para `completed`.
