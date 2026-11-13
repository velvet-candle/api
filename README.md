# api

Contract giữa các service của top1logic và code Go sinh ra từ đó. Không chứa code nghiệp vụ.

```
market/
  openapi.yaml          contract REST của market (nguồn sự thật)
  gen.go                lệnh go:generate
  oapigen/client/       types + client  → service khác (chat) dùng để gọi market
  oapigen/server/       types + strict server Gin + spec nhúng → market dùng
chat/                   (sau) openapi.yaml + oapigen/server
market/proto, pb/       (sau, khi thêm gRPC)
```

Client và server tách hai package để bên gọi không phải kéo theo code server.

## Sinh code

```bash
go install github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.4.1
PATH=$HOME/go/bin:$PATH go generate ./...      # hoặc make gen ở workspace
```

Không sửa tay file `*.gen.go`. Sửa `openapi.yaml` rồi sinh lại, sau đó build lại service dùng nó.

## Dùng từ service khác

Module path là `top1logic/api` (local, không publish). Service dùng thì thêm vào `go.mod`:

```
require top1logic/api v0.0.0
replace top1logic/api => ../api
```

`go.work` ở workspace nối các repo khi build trên máy. Trong Docker, build context là workspace nên `../api` vẫn thấy.

## Quy ước

- Text trong spec (summary, description) bằng tiếng Anh.
- Thay đổi phá vỡ tương thích thì thêm version path mới (`/v2/...`) thay vì sửa `/v1`.
