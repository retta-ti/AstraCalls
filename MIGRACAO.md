# Migração fluxachat-wacalls → fluxachat-astracalls

Checklist para concluir o cutover de produção.

## 1. Variável CI (manual no GitLab)

No projeto **fluxachat-wacalls** (antigo):

1. Settings → CI/CD → Variables
2. Copie o conteúdo de `ENV_FILE_CONTENT`

No projeto **fluxachat-astracalls** (novo):

1. Settings → CI/CD → Variables → Add variable
2. Key: `ENV_FILE_CONTENT`
3. Type: **File**, Protected, Masked
4. Cole o mesmo conteúdo do `.env` de produção

## 2. Deploy em produção

1. Abra: https://gitlab.retta.com.br/infra/fluxachat/fluxachat-astracalls/-/pipelines
2. Run pipeline (branch `main`)
3. Dispare o job manual **`deploy_full`**

O job vai:

- buildar a imagem `fluxachat-astracalls:local` no VPS
- recriar os containers (`fluxachat_wacalls`, postgres, proxy)
- manter volumes e nomes de container (Cloudflare Tunnel não muda)

## 3. Validar

```bash
curl -I https://wa-call.fluxachat.com.br
docker ps | grep fluxachat_wacalls
docker images | grep fluxachat-astracalls
```

## 4. Repositório antigo

O `fluxachat-wacalls` foi marcado como arquivado (README + CI bloqueado).
Não rode mais `deploy_full` nele.

## Fluxo de desenvolvimento

```bash
git push gitlab main              # publicar
git fetch github && git merge github/main   # sync upstream AstraCalls
```
