# Melhorias do sistema — backlog

As tasks 01–47 estão concluídas (histórico no git). O backlog único de trabalho e o que falta decidir estão em [`docs/revisao-produto/README.md`](../revisao-produto/README.md) e [`decisoes-pendentes.md`](../revisao-produto/decisoes-pendentes.md). Este arquivo guarda só a task ainda aberta e as decisões que valem para todo o sistema.

**O comportamento esperado de cada feature está em [`docs/especificacao/`](../especificacao/README.md).** Toda task nova cita a regra (`RN`/`RF`/`CA`) que satisfaz, e só é fechada com o critério verificado no sistema rodando **localmente** (backend local, API, banco de dev). Nunca bloqueie por "falta validação do dono" (decisão de 2026-11-17).

## Task aberta

| # | Task | Tipo | Prioridade | Status | Notas |
|---|---|---|---|---|---|
| 14 | [Contas de e-mail + OAuth2](14-email-contas-oauth.md) | feature | P2 | 🚫 bloqueada | código pronto e CI verde; falta o dono registrar os apps OAuth (Google Cloud + Entra), configurar `EMAIL_TOKEN_KEY`/`EMAIL_*` e vincular as contas reais pela UI (`17-D1` em [`decisoes-pendentes.md`](../revisao-produto/decisoes-pendentes.md)) |

Regras ao trabalhar numa task: commits lógicos em `develop`, sem `Co-Authored-By`; `make ci` verde; contrato HTTP só cresce; i18n obrigatório; marque `[x]` no arquivo da task no mesmo commit do código. Task concluída é removida do backlog (o git guarda o histórico).

## Decisões registradas (valem para todas as tasks)

- **Sem autenticação** (2026-06-11): nada de login/senha/token. Controle de acesso é whitelist de IPs (task 04). TLS fora de escopo enquanto o produto for de rede interna.
- **Redundância de disco é do SO, não do app** (2026-06-11): HDs avulsos em pool espelhado via Windows Storage Spaces; o KuraNAS enxerga um volume comum. Detalhe na task 10.
- **Visão de armazenamento** (2026-06-11): SSD = tier quente; pool de HDs = tier frio + backup com retenção; HD externo 2 TB = segunda cópia desconectável (gerida pelo SO). Tasks 10 → 12/13.
- **Backup ≠ espelho**: backup tem retenção de versões; espelho propaga ransomware/exclusão acidental (task 12).
- **Tiering é transparente**: arquivo migrado não muda de lugar na árvore lógica — separação path lógico × localização física (task 13).
- **Regras duras de e-mail** (2026-06-12, valem para as tasks 14–18 e qualquer evolução futura — viabilidade da feature depende delas): (1) escopos OAuth somente leitura (`gmail.readonly`, `Mail.Read` + `offline_access`), nenhuma capacidade de envio jamais; (2) nunca buscar URL contida em e-mail, nunca baixar/armazenar/executar anexo (metadados apenas); (3) HTML → texto puro no backend antes de qualquer LLM, remoção de Unicode invisível, corpo ≤ 16 KB; (4) o LLM do pipeline de e-mail não tem ferramentas — entrada texto, saída JSON com schema validado; parse inválido = `suspicious` (fail-closed); (5) tokens cifrados em repouso (AES-GCM, chave `EMAIL_TOKEN_KEY` em env; sem a chave a feature não liga); (6) clients HTTP de e-mail com allowlist fixa de hosts; (7) spam barrado no pré-filtro determinístico não chega ao LLM. Reputação externa de URLs ficou fora do v1 (cria superfície e vaza dados). Pior caso aceito: e-mail mal classificado/resumo errado no painel — nunca execução, download ou exfiltração.
- **OAuth dos e-mails** (2026-06-12): Microsoft pessoal via Device Code Flow (public client, audience consumers, só `EMAIL_MS_CLIENT_ID`); Google via Authorization Code + PKCE com loopback `localhost:8000` (Device Flow do Google não aceita escopos Gmail) — vínculo feito em navegador na máquina do NAS ou via túnel SSH; consent screen publicada In production para o refresh token não expirar em 7 dias. Detalhe na task 14.
- **Privacidade da análise de e-mail** (2026-06-12): provedor de IA escolhível na UI (chave `email_ai_provider` na `configuration`), default Ollama local; nuvem só por escolha explícita com aviso de privacidade (task 16).
- **App legado é painel de parede** (2026-06-12): o `mobile/` perde todas as telas de navegação de mídia (removidas de vez, task 17) e vira discovery + kiosk (task 18); navegação fica com o app `android/` novo.
- **Ingestão de mídia: slots verdes apenas, sem quebra de DRM** (2026-06-15, vale para as tasks de ingestão — Fase 1 já em `develop`, Fase 2 na task 19): o produto puxa por URL fontes sem DRM (`yt-dlp` no servidor, domínio `ingest`, montado em `/ingest` porque `/downloads` é da `distribution`) e, para conteúdo com DRM, **só captura a saída renderizada** (analog hole — grava o frame já decodificado), nunca decripta o stream. **Nenhum** código de decriptação de DRM (extração de chave Widevine/CDM, `mp4decrypt` com chave) entra no repositório — **nem um ponto de extensão** para recebê-lo. Razão: o repo é público; distribuir tecnologia de circumvenção é o ato de tráfico da DMCA §1201(a)(2) e da Lei 9.610/98 Art. 107, independente do uso pessoal ser arquivar obras que o dono paga e não compartilha. Atualização do `yt-dlp` é manual e verificada por checksum (sem auto-update — cautela de supply-chain).
