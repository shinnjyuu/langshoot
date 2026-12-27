<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="brand/readme-hero-dark.png">
    <img src="brand/readme-hero.png" alt="Langshoot — 识字，盲打，即斩。" width="100%">
  </picture>
</p>

Langshoot 是自托管的日语 N1 训练台。看汉字盲打读音，一键斩掉熟词，在语法墙对照接续和语气。错题进入盲区池，按间隔重刷。首页、训练台和管理控制台支持中文、英语和日语。

*Self-hosted JLPT N1 practice. Type readings from memory in Reading Shoot, retire familiar words with one keystroke, compare patterns on the Grammar Wall, and revisit blind spots with spaced repetition. Optional deepseek-flash explanations appear on request.*

[Linux 下载 / Releases](https://github.com/shinnjyuu/langshoot/releases/latest) · [数据来源 / Sources](server/data/SOURCES.md) · [MIT](LICENSE)

## 自托管 / Deployment

在仓库根目录复制配置。为数据库和管理员设置不同的密码，把随机密钥填入 `JWT_SECRET`。Docker 构建 React 页面并将页面和题库嵌入 Go 程序，同时启动 MySQL 8.4。

*Copy the configuration, set distinct database and administrator passwords, and save a random signing key. Compose builds the single binary and starts MySQL 8.4.*

```sh
cp .env.example .env
openssl rand -hex 32   # JWT_SECRET
# Edit .env before starting
docker compose up -d --build
curl http://127.0.0.1:8080/api/health
```

| [.env](.env.example) | 用途 / Purpose |
| --- | --- |
| `BIND_IP`, `PORT` | 默认仅本机可访问。Compose publishes to `127.0.0.1:8080` by default. |
| `LISTEN_ADDR` | 覆盖 Go 监听地址。If set, match the container port to `PORT`. |
| `MYSQL_PASSWORD` | Compose 必填，用于生成连接串。Required by Compose. MySQL stores data in the `mysql-data` volume. |
| `MYSQL_DSN` | 外部数据库或独立二进制使用。Overrides the Compose DSN. Required for standalone production use. |
| `ADMIN_USER`, `ADMIN_PASS` | 管理员账号与密码。Console credentials. Compose defaults to user `admin` and requires a password. |
| `JWT_SECRET` | 持久保存签名密钥。Leaving this blank invalidates existing sessions on restart. |
| `DEEPSEEK_BASE_URL` | 默认 `https://api.deepseek.com`。Set the optional API key in the console. HTTP is allowed only on localhost or 127.0.0.1. |
| `APP_VERSION` | 显示版本，Compose 默认 `0.1.0`。Omit when running a release binary to use its embedded version. |

**已有 MySQL / Existing MySQL**　创建 utf8mb4 数据库并授权服务账号建表、读写。在 `.env` 中保留 `MYSQL_PASSWORD`，将 `MYSQL_DSN` 指向容器可访问的数据库主机。Create a UTF-8 database with table creation and read/write access. Keep the required Compose password, set the DSN and skip the bundled database.

```dotenv
MYSQL_DSN=langshoot:YOUR_PASSWORD@tcp(db.example.net:3306)/langshoot?charset=utf8mb4&parseTime=true
```

```sh
docker compose up -d --build --no-deps langshoot
```

**Nginx**　在同机已启用 HTTPS 的 `server` 块中代理整个根路径。Proxy the SPA and API together under the HTTPS virtual host.

```nginx
location / {
    proxy_http_version 1.1;
    proxy_read_timeout 90s;
    proxy_set_header Host $host;
    proxy_set_header X-Forwarded-Proto $scheme;
    proxy_pass http://127.0.0.1:8080;
}
```

## 管理与训练 / Console & Practice

1. **`/`**　在线试斩。输入 `toushuu` 看它变成「とうしゅう」，按 Enter 核对「踏襲」。Try the eight-word public demo without an account.
2. **`/console`**　管理员创建学习账号，无公开注册。重置密码使旧会话失效，删除账号会清除学习进度和缓存。Sign in as the administrator to create learners. Password resets revoke sessions. Deletion removes progress and cached insights.
3. **`/app`**　学习账号登录。读音狙击支持罗马音、平假名和片假名。回车提交，词尾 `n` 自动转成「ん」。Enter submits a reading or advances after grading. Press **M** to retire a word or **B** to flag a hit for review. Auto-Master retires correct answers immediately.
4. **极速筛查 / Rapid Screen**　空格翻面，**1** 斩掉，**2** 认识保留，**3** 移入盲区。Space flips the card. Use **1** to master, **2** to keep or **3** to mark a blind spot.
5. **语法墙与检索 / Grammar & Lexicon**　按语义组查阅 210 条句型，按汉字、假名、罗马音或释义搜索 2,509 词。Search by spelling, reading, romaji or gloss. Star a pattern without recording an error. Reset clears that item’s progress and personal note.
6. **盲区池 / Blind Spots**　答错后 5 分钟到期。汉字读音连续答对三次毕业，前两次答对后分别间隔 4 小时、24 小时。Misses return after five minutes. Three consecutive correct readings retire a blind spot, with four and then 24 hours between scheduled reviews. Reveal and self-grade kana and grammar cards.

**按需辅助 / Optional insights**　在控制台保存 DeepSeek API Key 并测试连通。练习无需密钥。请求辨析、音读串联或游戏台词例句时，服务端将条目及相关误答发送给配置的模型服务，按用户、条目、模式和语言缓存结果。The server stores the key in MySQL. Requests send the study item and relevant wrong answer to `deepseek-flash`. Personal notes stay on the instance. Regenerate bypasses the cache.

## 本地构建 / Local build

需要 Node.js 20.17 或 22、Go 1.26、Python 3.12。先构建前端，Go 测试会验证嵌入的真实页面和静态资源。Build the frontend first. Vite writes to `server/webdist`, which Go embeds alongside the catalog.

```sh
python -m pip install pillow fonttools resvg-py
python scripts/validate_data.py
python scripts/validate_brand.py
(cd web && npm ci && npm test && npm run build)
(cd server && go vet ./... && CGO_ENABLED=0 go test -v ./... && CGO_ENABLED=0 go build -trimpath -o ../langshoot ./)
```

**临时体验 / Local preview**　仅本机开发使用，重启即丢失数据。Run with temporary in-memory storage on loopback. For live frontend edits, run `npm run dev` in `web/` in a second terminal. Vite proxies `/api` to port 8080.

```sh
ADMIN_USER=admin ADMIN_PASS="$(openssl rand -hex 16)"
echo "$ADMIN_PASS"
export ADMIN_USER ADMIN_PASS
LISTEN_ADDR=127.0.0.1:8080 DEV_MEMORY_STORE=1 ./langshoot
```

## 发布与来源 / Releases & attribution

推送 `v0.1.0` 形式的版本标签，或在 [Release 工作流](.github/workflows/release.yml) 中输入已有标签。The workflow builds and tests the tagged source, then publishes static Linux amd64 and arm64 binaries with `SHA256SUMS`. Verify the downloaded files with `sha256sum -c SHA256SUMS --ignore-missing`.

题库来自社区分级和编辑选录，非官方考试大纲。[来源与署名](server/data/SOURCES.md) 列出上游许可、选录方法和重建步骤。The [data notes](server/data/SOURCES.md) document community sources, attribution and licenses. Langshoot code is available under the [MIT License](LICENSE).
