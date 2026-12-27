# tsubasa（Linux amd64 自用版）

基于上游 [AFK-in-RL/tsubasa](https://github.com/AFK-in-RL/tsubasa) 312.25 及后续修复的自维护版本，只支持 **Linux amd64**。

当前版本：`1.0.0`（`-version` 可查看）。

## 构建

需要 Go 1.27.5 或更高版本：

```sh
# 单个程序
go build -o tsubasa-tun ./cmd/tsubasa-tun

# 全部静态二进制，输出到 dist/amd64/
bash deploy/build-linux.sh

# 发布包：dist/tsubasa-VERSION-linux-amd64.tar.gz 和 SHA256SUMS-VERSION
bash deploy/build-release.sh 1.0.0
```

## 程序

| 程序 | 用途 |
|---|---|
| `tsubasa-tun` | TUN 模式 VPN，可做客户端或服务端 |
| `tsubasa-server` | UDP 隧道服务端，转发到上游服务 |
| `tsubasa-client` | UDP 隧道客户端 |
| `tsubasa-middle` | 多跳中转节点 |

## 快速开始

```sh
# 服务端（需要 root 或 CAP_NET_ADMIN）
TSUBASA_PASSWORD='换成自己的密码' ./tsubasa-tun \
  -mode server -tun-addr 10.9.0.1/24 -gateway -fec -streams -multi

# 客户端
TSUBASA_PASSWORD='换成自己的密码' ./tsubasa-tun \
  -mode client -server server.example:15300 -tun-addr 10.9.0.2/24 -routes 0.0.0.0/0
```

- `-gateway` 需要 `iptables` 或 `nft`；DNS 需要 `resolvectl`（systemd-resolved）。
- `-transport faketcp` 需要 root（`CAP_NET_RAW`）。
- 客户端如果用 yamabiko，服务端请保留 `-streams`。
- 配置示例和 systemd 单元见 [`deploy/`](deploy/)。

## 文档

- [工作原理](docs/how-it-works.md)
- [部署说明](docs/setups.md)
- [协议格式](PROTOCOL.md)
- [威胁模型](THREAT-MODEL.md)
- [更新日志](CHANGELOG.md)

## 许可

沿用上游的 [PolyForm Noncommercial License 1.0.0](LICENSE)，并保留 [NOTICE](NOTICE) 中的 `Required Notice:`。
