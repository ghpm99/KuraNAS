# 27 — Cofre de senhas

Prioridade **P2** · Plataformas: **web** · Pedido do dono em 2026-12-16.

## 1. Objetivo

Guardar as senhas do dono no próprio NAS, cifradas, e abri-las só depois de confirmar um código do Google Authenticator.

## 2. Cenários de uso

- O dono cadastra a senha de um site (título, usuário, senha, endereço, observações) e, semanas depois, abre o cofre no PC, digita o código de 6 dígitos do celular e copia a senha.
- O dono gera uma senha forte ao criar uma conta nova e a guarda no mesmo passo.
- O dono troca de celular ou perde o aparelho: usa um código de recuperação, entra no cofre e configura o autenticador de novo.
- O dono sai de perto do PC: o cofre se tranca sozinho depois de alguns minutos sem uso.

## 3. Escopo

- Configuração do segundo fator: segredo TOTP com QR code para o Google Authenticator, confirmação com um código válido e códigos de recuperação.
- Desbloqueio por código TOTP (ou código de recuperação), sessão do cofre com expiração por inatividade e trancamento manual.
- Itens do cofre: listar, buscar, criar, editar, excluir, revelar e copiar a senha, gerar senha forte.
- Cifragem de todo o conteúdo dos itens e do segredo TOTP no banco.
- Reconfigurar o autenticador (exige o cofre desbloqueado).

## 4. Fora de escopo

- Login do sistema ou de qualquer outra feature: a exceção à regra "sem login" vale **só** para o cofre; o resto continua protegido apenas pela whitelist de IPs ([22](22-acesso-pela-rede.md)).
- Multiusuário, compartilhamento de itens, importação/exportação de outros gerenciadores, preenchimento automático em navegador, app Android (decisão 27-D2).
- Senha-mestra ou chave derivada de algo que o dono digita (decisão 27-D1).

## 5. Regras de negócio

- **RN-01** — Todo o conteúdo de um item (título, usuário, senha, endereço, observações) é gravado cifrado com AES-256-GCM, num único blob por item com nonce próprio. Em claro ficam só o id e as datas de criação e alteração.
- **RN-02** — A chave de cifragem vem da variável de ambiente `VAULT_KEY` (32 bytes em base64), nunca do banco nem de arquivo do servidor. Sem `VAULT_KEY` válida a feature não inicia e toda rota do cofre responde `503` com mensagem traduzida; o resto do sistema segue normal.
- **RN-03** — O segredo TOTP é gravado cifrado com a mesma chave. Os códigos de recuperação são gravados só como hash (SHA-256 com sal por código); o texto deles aparece uma única vez, na configuração.
- **RN-04** — TOTP conforme RFC 6238: SHA-1, 6 dígitos, passo de 30 s, compatível com o Google Authenticator. Aceita o passo atual e um passo de tolerância para cada lado. O mesmo passo não é aceito duas vezes (anti-repetição).
- **RN-05** — Enquanto o segundo fator não estiver configurado e confirmado, nenhum item pode ser criado nem lido; a tela leva à configuração. A confirmação exige um código válido do segredo recém-gerado; segredo não confirmado é descartado depois de 10 minutos.
- **RN-06** — São gerados 10 códigos de recuperação de uso único. Usar um desbloqueia o cofre e o invalida. Reconfigurar o autenticador gera um conjunto novo e invalida o anterior.
- **RN-07** — Um código válido abre uma sessão do cofre: token aleatório de 256 bits, guardado só como hash, enviado no cabeçalho `X-KuraNAS-Vault-Session`. A sessão expira após 5 minutos sem requisição ao cofre e após 30 minutos no total; "Trancar" a encerra na hora; reiniciar o servidor encerra todas.
- **RN-08** — Depois de 5 códigos inválidos seguidos (TOTP ou recuperação), o desbloqueio fica bloqueado por 5 minutos para todos os clientes, e o dono recebe uma notificação "Tentativas inválidas de abrir o cofre" com o IP de origem.
- **RN-09** — A senha de um item só sai do servidor quando pedida explicitamente (revelar ou copiar); a listagem e o detalhe trazem título, usuário, endereço e observações, nunca a senha.
- **RN-10** — Nenhum segredo vai para log, nem no arquivo de log, nem na tabela de log, nem em notificação, nem em mensagem de erro: senha, segredo TOTP, código TOTP, código de recuperação, token de sessão e `VAULT_KEY`. Os corpos das requisições do cofre nunca são registrados.
- **RN-11** — Excluir um item pede confirmação e é definitivo (itens do cofre não vão para a lixeira de arquivos).
- **RN-12** — O gerador de senha usa a fonte criptográfica do navegador; padrão de 20 caracteres com letras maiúsculas, minúsculas, dígitos e símbolos, ajustável de 8 a 64, com opção de retirar símbolos.
- **RN-13** — A busca procura em título, usuário e endereço, sem diferenciar maiúsculas nem acentos, feita sobre os itens já decifrados na sessão.
- **RN-14** — Perder `VAULT_KEY` torna o conteúdo irrecuperável. A tela de configuração avisa que a chave precisa de cópia de segurança fora do servidor.

## 6. Requisitos por tela

### Cofre (`/vault`) — web, entrada "Cofre" na navegação

- **RF-01** — Estado "não configurado": explica o cofre, avisa sobre o celular e a cópia da `VAULT_KEY` (RN-14) e oferece "Configurar autenticador".
- **RF-02** — Configuração: QR code e o segredo em texto (para digitar no app), campo para o primeiro código e "Confirmar". Confirmado, mostra os 10 códigos de recuperação com "Copiar" e "Baixar .txt" e exige marcar "Guardei os códigos" antes de seguir.
- **RF-03** — Estado "trancado": campo de 6 dígitos com foco automático, enviando ao completar; link "Usar código de recuperação". Erro mostra a mensagem do servidor e quantas tentativas restam; bloqueio mostra o tempo restante.
- **RF-04** — Estado "aberto": lista de itens (título, usuário, endereço com ícone do domínio em texto, data de alteração), busca, "Novo item", "Trancar" e um indicador do tempo até trancar por inatividade.
- **RF-05** — Item: ver detalhes; "Revelar" mostra a senha por 15 s; "Copiar senha" copia e avisa; "Copiar usuário"; "Editar"; "Excluir" com confirmação.
- **RF-06** — Formulário de item: título (obrigatório), usuário, senha (com mostrar/ocultar e "Gerar"), endereço, observações. Salvar mostra aviso curto; erro mostra a mensagem do servidor.
- **RF-07** — Gerador (RN-12) dentro do formulário, com comprimento e opção de símbolos, e "Usar esta senha".
- **RF-08** — Sessão expirada no meio do uso volta para o estado "trancado" sem perder o formulário que estava sendo editado no navegador; ao desbloquear, o formulário continua.
- **RF-09** — Configurações do cofre (dentro de `/vault`, aberto): "Reconfigurar autenticador" (novo QR, confirmação, novos códigos de recuperação) e "Gerar novos códigos de recuperação".

## 7. Contrato HTTP

Todas sob `/api/v1/vault`, atrás da whitelist de IPs. Sem `VAULT_KEY` válida: `503 {"error": "..."}`. Rotas marcadas com 🔒 exigem `X-KuraNAS-Vault-Session` válido; sessão ausente, inválida ou expirada: `401 {"error": "...", "reason": "locked"}`.

| Método e rota | Corpo | Resposta |
|---|---|---|
| `GET /vault/status` | — | `{"configured": bool, "unlocked": bool, "locked_until": RFC3339\|null, "session_expires_at": RFC3339\|null}` (`unlocked` e `session_expires_at` refletem a sessão do cabeçalho, se houver) |
| `POST /vault/setup` | — | `{"secret": "BASE32", "otpauth_url": "otpauth://totp/KuraNAS:Cofre?secret=…&issuer=KuraNAS", "qr_png_base64": "..."}` — só quando não configurado, ou com sessão aberta (reconfiguração); senão `409` |
| `POST /vault/setup/confirm` | `{"code": "123456"}` | `201 {"recovery_codes": ["xxxx-xxxx", …10], "session_token": "…", "session_expires_at": "…"}` |
| `POST /vault/unlock` | `{"code": "123456"}` ou `{"recovery_code": "xxxx-xxxx"}` | `200 {"session_token": "…", "session_expires_at": "…"}`; inválido `401 {"error", "remaining_attempts"}`; bloqueado `429 {"error", "locked_until"}` |
| `POST /vault/lock` 🔒 | — | `204` |
| `POST /vault/recovery-codes` 🔒 | — | `201 {"recovery_codes": [...]}` |
| `GET /vault/items?q=&page=&page_size=` 🔒 | — | `{"items": [{"id", "title", "username", "url", "notes", "created_at", "updated_at"}], "pagination": {…}}` |
| `GET /vault/items/:id` 🔒 | — | o item, sem senha |
| `GET /vault/items/:id/password` 🔒 | — | `{"password": "…"}` |
| `POST /vault/items` 🔒 | `{"title", "username", "password", "url", "notes"}` | `201` item sem senha |
| `PUT /vault/items/:id` 🔒 | mesmos campos; `password` ausente mantém a atual | item sem senha |
| `DELETE /vault/items/:id` 🔒 | — | `204` |

Toda requisição 🔒 válida renova o prazo de inatividade (RN-07) e devolve o novo prazo no cabeçalho `X-KuraNAS-Vault-Session-Expires-At`.

## 8. Estados e erros

Além de [00](00-padroes-transversais.md): `503` (cofre indisponível por falta de `VAULT_KEY`) mostra a mensagem do servidor e orienta a configurar a variável; `401 locked` em qualquer tela aberta leva ao estado trancado (RF-08); `429` mostra o tempo até liberar.

## 9. Critérios de aceite

- **CA-01** — Sem `VAULT_KEY`, `GET /vault/status` responde `503` com mensagem traduzida e o resto da API segue respondendo.
- **CA-02** — Configuração completa com um código gerado a partir do segredo devolvido (calculado como o Google Authenticator calcula) devolve 10 códigos de recuperação e uma sessão.
- **CA-03** — No banco, nenhuma coluna da tabela de itens nem do segredo TOTP contém em claro o título, o usuário, a senha, o endereço, as observações ou o segredo de um item de teste.
- **CA-04** — Sem sessão, `GET /vault/items` responde `401 locked`; com código válido, a listagem traz o item sem a senha; `GET /vault/items/:id/password` traz a senha.
- **CA-05** — O mesmo código TOTP usado duas vezes no mesmo passo: a segunda tentativa é recusada.
- **CA-06** — Cinco códigos inválidos seguidos levam a `429` com `locked_until` cerca de 5 minutos à frente e geram uma notificação com o IP.
- **CA-07** — Um código de recuperação desbloqueia uma vez e é recusado na segunda.
- **CA-08** — Sessão sem uso por mais de 5 minutos é recusada com `401 locked`; `POST /vault/lock` encerra a sessão na hora.
- **CA-09** — Depois de um fluxo completo (configurar, desbloquear, criar, revelar, editar, excluir, errar códigos), os arquivos de log e a tabela de log não contêm a senha, o segredo, nenhum código nem o token de sessão.
- **CA-10** — Na web, o cofre trancado não mostra nenhum item; desbloqueado, "Copiar senha" põe a senha na área de transferência e a senha não aparece na tela até "Revelar".

## 10. Decisões em aberto

- **27-D1** — Chave de cifragem guardada no servidor (`VAULT_KEY`) e TOTP como portão de acesso, como pedido. Alternativa mais forte, com chave derivada de uma senha-mestra que o servidor nunca guarda, exige digitar a senha-mestra além do código. Provisório: `VAULT_KEY` + TOTP.
- **27-D2** — Cofre no app Android. Provisório: fora; só web.
- **27-D3** — Excluir item definitivo (RN-11) ou com período de recuperação. Provisório: definitivo com confirmação.

## 11. Rastreabilidade

Backlog: item 23 de [`docs/revisao-produto/README.md`](../revisao-produto/README.md).
