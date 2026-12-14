# pixdecode

CLI em Go que decodifica um código PIX copia-e-cola (BR Code) direto no terminal.
Sem dependências — só a stdlib.

## Uso

```bash
pixdecode "00020101021126..."
echo "00020101021126..." | pixdecode
pixdecode -json "00020101021126..."
```

Saída:

```
$ pixdecode — BR Code estático

  Recebedor    WELLINGTON GADELHA
  Cidade       MOSSORO
  Chave        contato.informeai@gmail.com
  Valor        R$ 10,50
  Descrição    teste pixdecode
  TxID         TX12345
  Moeda        BRL (986)
  País         BR
  CRC16        BC35 (válido ✓)
```

## O que ele lê

Payload estático e dinâmico (EMV QRCPS-MPM): chave, descrição, URL de
cobrança, valor, recebedor, cidade, TxID e validação do CRC16
(CRC-16/CCITT-FALSE, campo 63).

## Build

```bash
go build -o pixdecode ./cmd/pixdecode
go test ./...
```

## PIX dinâmico

No dinâmico, o BR Code traz só uma URL de cobrança. A CLI busca os dados:

```bash
pixdecode -dinamico "<copia e cola dinâmico>"
```

## API (back-end)

`cmd/pixdecode-api` expõe a busca do dinâmico para a ferramenta web:

```
GET /healthz
GET /api/pix/dinamico?url=<url-da-cobranca>
GET /api/pix/dinamico?brcode=<copia-e-cola>
```

Deploy na VPS: `deploy/deploy.sh` (systemd, porta 8081).
