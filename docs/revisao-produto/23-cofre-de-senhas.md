# 23 — Cofre de senhas

Spec: [`docs/especificacao/27-cofre-de-senhas.md`](../especificacao/27-cofre-de-senhas.md) + [`00`](../especificacao/00-padroes-transversais.md). Pedido do dono em 2026-12-16 (desbloqueio por OTP do Google Authenticator, conteúdo cifrado); autorizado a implementar logo após a spec.

## Escolhas técnicas (provisórias, revisáveis pelo dono)
- E1. Pacote de domínio `backend/internal/api/v1/vault/` (handler → service → repository), queries em `pkg/database/queries/vault/`, migração numerada nova; cifragem com `pkg/crypto` (AES-256-GCM) e chave de `VAULT_KEY`, no mesmo padrão de `EMAIL_TOKEN_KEY`.
- E2. TOTP com uma biblioteca Go mantida (geração do segredo, `otpauth://` e QR em PNG) ou implementação própria da RFC 6238 com testes contra os vetores da RFC; validação com tolerância de ±1 passo e último passo aceito guardado (RN-04).
- E3. Sessões do cofre em memória do processo (hash do token → expiração), o que já cumpre "reiniciar encerra todas" (RN-07); contador de falhas e bloqueio também em memória.
- E4. Web: feature `frontend/src/features/vault/`, rota `/vault` e entrada na navegação; token de sessão só em memória do navegador (nunca `localStorage`), enviado no cabeçalho `X-KuraNAS-Vault-Session` por um cliente próprio do cofre.

## Lacunas

### Backend
- [x] 01. Migração (tabelas de configuração TOTP, códigos de recuperação e itens), repositório e `VAULT_KEY` (feature desligada com `503` sem a chave) — `RN-01`, `RN-02`, `RN-03`, `CA-01`. Migração `0092_create_vault_tables.sql` (`vault_config` linha única, `vault_recovery_code`, `vault_item`), 13 queries em `pkg/database/queries/vault/`, `VAULT_KEY` lida só do ambiente; sem ela toda rota responde 503 traduzido (teste pela cadeia real de rotas).
- [x] 02. Configuração do segundo fator: `POST /vault/setup`, `POST /vault/setup/confirm`, códigos de recuperação, expiração do segredo não confirmado — `RN-03` a `RN-06`, `CA-02`. `github.com/pquerna/otp` (RFC 6238, SHA-1, 6 dígitos, 30 s, QR em PNG); segredo pendente cifrado expira em 10 min; 10 códigos `xxxx-xxxx` com hash SHA-256 salgado. Verificado no backend local com `VAULT_KEY` de teste e códigos calculados a partir do segredo devolvido: setup 200 com QR e `otpauth://`, confirmação 201 com 10 códigos e sessão (CA-02).
- [x] 03. Desbloqueio, sessão e trancamento: `POST /vault/unlock`, `POST /vault/lock`, `GET /vault/status`, anti-repetição, bloqueio após 5 falhas com notificação, `POST /vault/recovery-codes` — `RN-04`, `RN-06` a `RN-08`, `CA-05` a `CA-08`. Sessão de 256 bits só como hash em memória, 5 min de inatividade / 30 min no total, cabeçalhos na CORS; anti-repetição pelo último passo gravado; 5 falhas seguidas → 429 por 5 min + notificação com IP; a confirmação do setup também conta falhas (desvio: o setup é aberto à rede). Verificado no backend local com `VAULT_KEY` de teste e códigos calculados a partir do segredo devolvido: código TOTP repetido 401 (CA-05), recuperação vale uma vez (CA-07), `lock` 204 e depois 401 (CA-08), 5 falhas → 429 com `locked_until` e notificação "Tentativas inválidas de abrir o cofre… IP 127.0.0.1" (CA-06). Bloqueio e contador ficam em memória (reiniciar zera).
- [x] 04. Itens: listar com busca e paginação, detalhe sem senha, senha sob pedido, criar, editar, excluir — `RN-01`, `RN-09`, `RN-11`, `RN-13`, `CA-03`, `CA-04`. Item inteiro num blob AES-256-GCM com nonce próprio; busca sem caixa nem acento sobre os itens decifrados, paginada em memória. Verificado no backend local com `VAULT_KEY` de teste e códigos calculados a partir do segredo devolvido: criar 201 sem senha, listagem sem senha, busca `BANCÓ` acha "Banco", senha só em `/password`, editar sem senha mantém a atual, excluir 204 (CA-04).
- [x] 05. Nenhum segredo em log: teste que percorre o fluxo inteiro e varre o log de arquivo e a tabela de log — `RN-10`, `CA-09`. Teste pela cadeia real (applog em arquivo, saída do gin, tabela `log`, notificações) com marcadores; teste Postgres das colunas (CA-03). Verificado no backend local com `VAULT_KEY` de teste e códigos calculados a partir do segredo devolvido: 197 arquivos de log, tabela `log`, notificações e colunas do cofre sem nenhum dos 16 segredos do fluxo (CA-09).

### Web
- [ ] 06. Rota `/vault`, entrada na navegação, estados não configurado / configuração com QR e códigos de recuperação / trancado / aberto — `RF-01` a `RF-03`.
- [ ] 07. Lista, busca, detalhe, revelar por 15 s, copiar, criar, editar, excluir com confirmação, gerador de senha — `RF-04` a `RF-07`, `RN-12`, `CA-10`.
- [ ] 08. Sessão expirada no meio do uso volta ao trancado sem perder o formulário; indicador de tempo até trancar; reconfigurar autenticador e novos códigos — `RF-08`, `RF-09`.

### Verificação
- [ ] 09. Fluxo completo no backend local com `VAULT_KEY` de teste e códigos calculados a partir do segredo devolvido (CA-01 a CA-09), e no navegador headless (CA-10).

## Decisões do dono
- 🚫 27-D1, 27-D2, 27-D3 — na spec.
