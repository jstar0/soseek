# 网页控制台

[English](ADMIN.md)

控制台用来查看查过什么、花了多少、哪个服务出了问题，以及谁可以使用。它随 `soseek` 和 `soseekd` 一起发布，地址是服务的 `/admin/`，不需要另外部署。界面有中英文、深浅两种主题，手机上也能用。

## 打开

```sh
soseek open
```

浏览器会直接登录并打开控制台。链接里是一次性的登录码，一分钟内有效，用过即失效，不包含访问令牌。没有浏览器的环境加 `--print`，把链接复制到别处打开。

本机模式可以直接使用。连接服务器时，你的令牌需要有管理员权限，见下一节。也可以打开 `https://你的服务地址/admin/`，输入管理员的访问令牌登录。

## 在服务器上授予管理员

**管理员可以查看所有人的任务和正文**，只授予负责管理服务的人。

管理权限需要在服务器本地授予。已有访问令牌继续使用，但普通调用者不会因升级自动成为管理员。

```sh
# 找到已有令牌对应的 principal ID；列表不回显令牌明文。
soseekd admin token-list --config /etc/soseek/config.json

# 对选定的有效 principal 授权。此命令在服务器本地执行。
soseekd admin grant --config /etc/soseek/config.json --id PRINCIPAL_ID
```

使用容器时可在命令前加 `docker compose exec soseek`；使用 systemd 时以有权读取私有数据库的 `soseek` 用户执行。

需要新建身份时，先运行下面的命令，保存只显示一次的令牌，再对返回的 principal ID 执行 `grant`。

```sh
soseekd admin token-create --config /etc/soseek/config.json --name owner
```

令牌或登录码只用于建立管理会话，浏览器后续使用 `HttpOnly`、`SameSite=Strict` 会话 Cookie，HTTPS 下启用 `Secure`，有效期为 12 小时。控制台不把令牌存进 localStorage、sessionStorage 或 URL。退出控制台注销本次会话；它与注销 CLI、吊销个人令牌是不同操作。

管理 API 要求同源访问。写操作校验准确的 `Origin` 和管理请求头，不提供跨域 CORS。开发时只允许回环地址的 HTTP；远程访问使用 HTTPS。不要通过另一个域名承载静态页面再跨域调用管理 API。

## 看一笔查询的来龙去脉

下面用[演示数据](images/ui/README.md)展示控制台。费用和成员均为示例。

### 在记录里找到一次搜索

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="images/ui/log-zh-cn-dark.webp">
  <img src="images/ui/log-zh-cn-light.webp" width="100%" alt="按时间查看搜索、阅读和回答记录。">
</picture>

### 从答案回到出处

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="images/console-dark.webp">
  <img src="images/console-light.webp" width="100%" alt="一条回答引用了三个网页，右侧列出对应的原文。">
</picture>

### 按服务查看费用

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="images/ui/spending-zh-cn-dark.webp">
  <img src="images/ui/spending-zh-cn-light.webp" width="100%" alt="查看过去 30 天的费用及各项服务的用量。">
</picture>

### 查看服务和成员设置

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="images/ui/settings-zh-cn-dark.webp">
  <img src="images/ui/settings-zh-cn-light.webp" width="100%" alt="演示环境中的服务和成员列表。">
</picture>

## 能管理什么

| 页面 | 可以做什么 | 说明 |
|---|---|---|
| 首页 | 提问、搜索或读一个网页；粘贴网址会自动改为读网页 | 会按所用服务计费 |
| 记录 | 查看所有人查过什么，按类型、成员或文字查找；点开看答案、来源、每一步用了哪个服务、多久、多少钱；再查一次、取消 | 再查一次会发起新的请求，可能产生费用。取消任务无法撤回已经发给服务商的请求 |
| 花费 | 查看 7、30 或 90 天内每天、每人、每个服务的花费 | 分开显示服务上报的、估算的和尚未确认的金额，按 UTC 日期统计；不等于服务商账户的余额 |
| 设置 → 服务 | 查看每个服务能否使用、最近 24 小时的调用和失败；试一次；更换密钥、停用、恢复原来的密钥 | 添加服务或修改地址、模型，用 `soseek local add` 或服务器配置 |
| 搜索服务（用 `soseek setup` 打开） | 在自己的电脑上：启用或停用服务，领取并填写 key。保存前会试用一次 | 服务器上改配置文件 |
| 设置 → 成员 | 添加成员或 Agent，设置每日限额和可用服务，更换令牌，移除 | 令牌只显示一次；网页不能授予管理员权限 |
| 设置 → 改动记录 | 查看谁在什么时候改了什么 | 不记录令牌和密钥 |

页面上的一滴彩色水代表一个网站。答案里引用某个网站的次数越多，它的水滴越大；在同一处一起引用的网站，水滴会连在一起。只有搜索结果、没有答案时，大小按排名算，摘录用词相近的网站可能连在一起。清水表示还没有查到网站。

指向答案里的一句话，会亮出它的来源；指向一滴，会亮出引用它的句子。

键盘：`n` 提问，`/` 查找，`Esc` 从任务回到记录。

普通 caller 的 `/v1` 请求仍按 principal 隔离，知道任务 ID 不能读取他人的记录；管理员会话带来的全局可见性也不会改变普通 Bearer API 的归属检查。

轮换保留身份及其历史，只替换访问令牌；旧令牌和该身份已有管理会话失效。吊销会阻止新请求并请求取消尚未完成的任务。控制台不能轮换或吊销当前登录管理员自身，也不能吊销最后一名有效管理员；管理员身份的引导与恢复仍由服务器本地命令完成。

## 上游凭据覆盖与持久化

控制台按部署配置中的既有凭据引用管理 key。同一个文件引用或环境变量引用被多条 channel 共用时，一次替换、停用或恢复会作用于所有关联 channel；界面列出这些关联关系。

- **换密钥**（还没有时显示“填密钥”）：写入新的 key 并启用该凭据引用。列表只返回是否配置、是否覆盖、是否停用等元数据，不回读 key，也不展示 key 后缀。
- **停用**：保存停用标记，不能悄悄退回原部署 key 继续调用。
- **恢复原来的密钥**：删除运行时覆盖，重新读取原 `key_file` 或 `key_env`。这不会修改 provider/channel 定义，也不会启用部署配置本身已停用的 channel。

覆盖文件保存在 `dirname(database)/credentials`，默认数据库为 `/var/lib/soseek/soseek.db` 时，对应 `/var/lib/soseek/credentials`。目录权限为 `0700`，文件为 `0600`，归服务用户所有；服务拒绝不安全的权限或软链接。原 `/etc/soseek/credentials` 可以继续只读挂载，控制台不修改它。

升级和回滚二进制时必须保留整个状态目录中的 `credentials` 子目录。Compose 的持久化 `data` 卷与 systemd 的 `/var/lib/soseek` 都需要保留它。删除或重建此目录会丢失覆盖 key 和停用状态；恢复时还应保留原配置中的凭据引用路径/环境变量名称，因为覆盖对象按引用身份关联。

部署中移除或改绑凭据引用后，原覆盖文件会保留以支持回滚，但不再作用于新的引用。它仍属于私有 secret，应按同一备份和保留策略处理；确认不再需要回滚后再由运维人员清理，不自动删除。

`soseekd backup` 只生成 SQLite 快照，**不包含这个凭据目录**。完整恢复需要：数据库快照、部署配置及原始 secret、私有凭据覆盖目录。将覆盖目录纳入独立的受保护 secret 备份；不要把它与可公开分发的镜像、源码、普通日志或数据库附件一起上传。数据库恢复后还应核对快照之后的令牌吊销、管理员授权和配额变更。

## HTTPS 反向代理

控制台与 API 使用同一个外部 origin。原生 systemd 部署中的回环反代可以沿用既有配置。容器部署时，服务看到的来源地址可能是 Docker 网关或反代容器的地址；因此不能假定宿主 `127.0.0.1` 端口映射会让容器也看到回环来源。

需要转发 HTTPS 状态时，在服务配置的 `trusted_proxies` 中显式填入实际反代来源的精确 CIDR：IPv4 使用 `/32`，IPv6 使用 `/128`。默认仅信任回环来源，不信任任意客户端传入的 `X-Forwarded-Proto`。不要配置 `0.0.0.0/0`、`::/0` 或随意扩大到整个私网。

可先读取所用网络的网关或反代容器 IP，再按真实拓扑配置，而不是复制固定子网：

```sh
docker network inspect NETWORK_NAME --format '{{range .IPAM.Config}}{{println .Gateway}}{{end}}'
docker inspect CADDY_CONTAINER --format '{{range .NetworkSettings.Networks}}{{println .IPAddress}}{{end}}'
```

宿主进程反代通常经过容器网关；同一 Docker 网络内的反代容器则可能使用其自身地址。以服务实际看到的来源为准，只信任该跳点，并在变更地址后同步配置。服务端口继续限制为回环或受保护的内部网络。

## 构建与开发

前端构建需要 Node.js 24 或更新版本，以及 `web/package.json` 中固定版本的 pnpm。CI 和 Docker 使用 Node.js 24 与 Corepack；运行中的 `soseekd` 不需要 Node/pnpm。

```sh
# 仓库根目录：冻结安装、TypeScript/Vite 构建并同步 Go embed 文件。
./scripts/build-web.sh

# 再编译可直接服务 /admin/ 的服务器。
go build -o bin/soseekd ./cmd/soseekd
```

脚本在 `web/` 中执行 `pnpm install --frozen-lockfile` 和 `pnpm build`，检查入口引用的脚本真实存在，再把 `web/dist` 复制到 `internal/adminui/dist`。生成文件不入 Git；只保留受版本管理的 `placeholder.txt`。普通 `go test`/`go build` 可以在未装 Node 的 checkout 中运行，但未嵌入真实前端的服务会在 `/admin/` 返回 503 和构建提示，不能作为含控制台的发布物交付。

`scripts/release.sh` 在跨平台编译之前自动执行该脚本。Docker 先在 Node 构建阶段生成前端，再把产物复制到 Go 构建阶段；最终运行镜像只有 Go 二进制、系统证书和时区数据。CI 先构建并检查前端产物，再执行 Go 测试、vet 与镜像构建。

改界面时，用自带示例数据的服务查看效果。它不调用真实服务，也不产生费用，启动后会显示地址和登录令牌：

```sh
go run ./internal/devserver
```

界面规范见 [web/DESIGN.md](../web/DESIGN.md)，代码说明见 [web/README.md](../web/README.md)。

## 验证记录

### 新版控制台（2026-12-25）

在带示例数据的服务上，用真实浏览器走完了登录、提问并看着网站逐个出现、查看答案和来源、返回记录、添加成员、领取令牌、停用服务前的确认、查看花费和改动记录。检查了中英文、深浅主题、1500 和 390 像素宽度，以及没有数据、内容过期、查询失败、服务断开、网络延迟 1 秒、减少动态效果和没有 WebGL 时的显示。主要检查在 Chromium 中完成；Firefox 检查了提问、答案、花费和记录页，iPhone 模拟器里的 Safari 检查了登录、首页和答案页。

axe 对每个页面、两种主题的扫描没有发现问题。页面静止约 5 秒后不再绘制。3,796 个任务（其中 3,165 个带完整内容）时，记录列表的接口约 13 毫秒返回。接口返回与 [API 定义](../schemas/openapi.json) 逐项核对一致。

### 首版（2026-10-17）

已在本地隔离服务中通过浏览器操作验证：管理员登录、令牌创建/额度修改/轮换/吊销、一次性令牌展示、上游密钥更新/停用/恢复、任务正文与来源查看、审计记录，以及 390px 手机导航和页面宽度。上游使用本地 Exa fixture，没有为控制台验收发起付费搜索。

已有 HTTPS 部署完成程序升级，原配置和原凭据逐项比对一致；管理会话 Cookie 实测为 `HttpOnly`、`Secure`、`SameSite=Strict`。五个管理读取接口正常返回，浏览器本地存储没有访问令牌，缺少管理请求头的写操作返回 403。已确认匿名和 caller 不能访问管理数据，原 CLI 认证诊断仍成功。真实上游密钥没有为了验收被轮换或停用。

代码验证包括完整 Go race 测试、`go vet`、TypeScript/Vite 构建及五项前端安全行为测试。管理 API 测试覆盖权限隔离、同源检查、代理信任、令牌失效和密钥操作；凭据与存储测试覆盖原子写入、持久化、审计事务与路径限制。旧容器验收记录不代表新控制台的容器运行验收；新 Docker 构建由 CI 单独验证。
