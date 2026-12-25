package main

import (
	"fmt"
	"strings"
)

type page struct{ host, path, title, text string }

func (p page) url() string { return "https://" + p.host + p.path }

// article is a page as a reading service returns it: what matters, between
// parts that nobody asked about.
func (p page) article() string {
	filler := strings.Repeat("This section explains background that the question does not ask about. ", 5)
	return fmt.Sprintf("# %s\n\n%s\n\n## Details\n\n%s\n\n## Background\n\n%s\n\n%s\n\n## Compatibility\n\n%s", p.title, p.text, p.text, filler, filler, filler)
}

type topic struct {
	question string
	answer   string // numbers refer to the pages below, in this order
	pages    []page
}

// Short factual sentences in our own words. Nothing here is a quotation.
var topics = []topic{
	{"When does SQLite checkpoint the WAL file by default?",
		"SQLite checkpoints on its own once the WAL file reaches **1000 pages**, about 4 MB with the default page size [S1][S3].\n\n`PRAGMA wal_autocheckpoint` changes this for one connection, and zero turns it off [S2].\n\nA reader that stays open can keep a checkpoint from finishing, so the file may still grow beyond that size [S1][S4].",
		[]page{
			{"www.sqlite.org", "/wal.html", "Write-Ahead Logging", "An automatic checkpoint runs when the WAL file reaches 1000 pages. A long-running reader can keep a checkpoint from finishing."},
			{"www.sqlite.org", "/pragma.html", "PRAGMA statements", "wal_autocheckpoint sets the threshold in pages for this connection; zero or a negative number turns it off."},
			{"stackoverflow.com", "/questions/sqlite-wal-size", "Why does my SQLite WAL file keep growing?", "The automatic checkpoint runs when the WAL file reaches 1000 pages, which is about 4 MB with pages of 4096 bytes."},
			{"fly.io", "/blog/sqlite-internals-wal", "How SQLite scales reads", "A long-running reader can keep a checkpoint from finishing, and then the WAL file grows until the reader is done."},
			{"litestream.io", "/how-it-works", "How it works", "Replication tools take over checkpointing so that no frame is lost before it is copied elsewhere."},
		}},
	{"How does DNS rebinding get around a loopback check?",
		"The check and the connection each look the name up. The first answer is a public address and passes, the second is `127.0.0.1` [S1][S2].\n\nThe fix is to look the name up once, check that address and connect to exactly that address [S2][S4]. Checking the `Host` header protects local services as well [S3].",
		[]page{
			{"en.wikipedia.org", "/wiki/DNS_rebinding", "DNS rebinding", "A name first resolves to a public address, and shortly after to a private or loopback address."},
			{"owasp.org", "/www-community/attacks/Server_Side_Request_Forgery", "Server-side request forgery", "A name first resolves to a public address and passes the check, then to a loopback address. Connect to the address that was checked."},
			{"github.com", "/topics/dns-rebinding", "Tools for DNS rebinding", "Local services should refuse requests whose Host header is not one of their own names."},
			{"go.dev", "/pkg/net", "net package", "Dialer.Control sees the address after the lookup, so a program can refuse it before it connects."},
			{"developer.mozilla.org", "/docs/Web/HTTP/Headers/Host", "Host header", "The Host header names the server and port the request is sent to."},
			{"portswigger.net", "/web-security/ssrf", "What is SSRF?", "Lists of blocked addresses are often incomplete: decimal, octal and IPv6 forms reach the same machine."},
		}},
	{"小型团队自建搜索服务，要注意哪些安全问题？",
		"最要紧的是别把管理入口放到公网：只监听本机地址，需要远程访问时走 HTTPS 反向代理 [S1][S2]。\n\n令牌按人发放，每人设一个每日限额，丢了只需换掉一个 [S1][S3]。\n\n读取网页的服务还要拦住内网地址，否则别人能借它访问你的内部系统 [S4]。",
		[]page{
			{"docs.nginx.com", "/nginx/admin-guide/security-controls", "Security controls", "后端只监听本机地址，对外由反向代理提供 HTTPS 和访问控制。"},
			{"wiki.archlinux.org", "/title/Security", "Security", "不对外的服务只监听本机地址，对外由反向代理提供 HTTPS。"},
			{"www.ruanyifeng.com", "/blog/api-token.html", "接口令牌怎么管理", "令牌按人发放，设置限额和有效期，泄露后只更换这一个。"},
			{"owasp.org", "/www-community/attacks/Server_Side_Request_Forgery", "Server-side request forgery", "替用户读取网页的服务要拦住内网和云主机元数据地址。"},
			{"zhuanlan.zhihu.com", "/p/self-hosted-search", "自建搜索一年的经验", "真正花时间的是密钥额度和失败重试，搜索本身很稳定。"},
		}},
	{"PostgreSQL SKIP LOCKED as a job queue",
		"`SELECT … FOR UPDATE SKIP LOCKED` lets several workers take different rows without waiting for each other [S1][S2].\n\nKeep the transaction short, or move the work outside it with a lease column: a long transaction also holds back vacuum [S3][S4].",
		[]page{
			{"www.postgresql.org", "/docs/current/sql-select.html", "SELECT", "With SKIP LOCKED, rows that cannot be locked at once are skipped, which suits several workers reading one queue table."},
			{"www.crunchydata.com", "/blog/message-queuing-using-native-postgresql", "Message queuing with PostgreSQL", "SKIP LOCKED suits several workers reading one queue table: rows locked by another worker are skipped."},
			{"github.com", "/riverqueue/river", "River", "A job queue for Go that keeps jobs in the same database, so that jobs and data commit together."},
			{"brandur.org", "/postgres-queues", "Postgres job queues and failure by MVCC", "A long transaction keeps dead rows alive, and every worker then has to step over them."},
			{"news.ycombinator.com", "/item", "Ask: queue in the database or a broker?", "Most teams stay with one database until they need thousands of jobs a second."},
		}},
	{"HTTP/3 behind a firewall that limits UDP",
		"",
		[]page{
			{"www.rfc-editor.org", "/rfc/rfc9114", "HTTP/3", "Some networks block UDP. Clients should then fall back to a version of HTTP that uses TCP."},
			{"blog.cloudflare.com", "/http3-the-past-present-and-future", "HTTP/3: the past, the present and the future", "Some networks block UDP or limit it, so browsers race a TCP connection and fall back when needed."},
			{"developer.mozilla.org", "/docs/Glossary/HTTP_3", "HTTP/3", "The third major version of HTTP runs over QUIC, which itself uses UDP."},
			{"nginx.org", "/en/docs/quic.html", "Support for QUIC and HTTP/3", "Add an Alt-Svc header so that browsers learn that the same site is offered over HTTP/3."},
		}},
	{"Python explicit lazy imports, PEP 810",
		"",
		[]page{
			{"peps.python.org", "/pep-0810/", "PEP 810: explicit lazy imports", "A lazy import statement loads the module when the name is used for the first time."},
			{"docs.python.org", "/3.15/whatsnew/3.15.html", "What's new in Python 3.15", "With a lazy import statement the module is loaded when the name is used for the first time. A filter can exclude modules."},
			{"discuss.python.org", "/t/pep-810", "PEP 810 discussion", "Libraries with import side effects are the main reason why this is opt-in."},
			{"lwn.net", "/Articles/python-lazy-imports", "Lazy imports for Python", "Command-line tools gain the most: they start faster because most of their modules are never used."},
			{"www.reddit.com", "/r/Python", "Do lazy imports help small scripts?", "Hardly. Measure with -X importtime before changing anything."},
			{"realpython.com", "/python-import", "Python import: advanced techniques", "Importing inside a function delays the cost, and it hides the dependency from readers."},
		}},
	{"SQLite 和 PostgreSQL 做任务队列，并发写入差多少？",
		"",
		[]page{
			{"www.sqlite.org", "/whentouse.html", "Appropriate uses for SQLite", "SQLite 同一时间只允许一个写入者，写入者排队等待，每次通常只要几毫秒。"},
			{"www.postgresql.org", "/docs/current/explicit-locking.html", "Explicit locking", "PostgreSQL 按行加锁，写不同行的事务互不等待。"},
			{"juejin.cn", "/post/sqlite-queue", "用 SQLite 做任务队列", "SQLite 同一时间只允许一个写入者，任务量不大时每次写入只要几毫秒，完全够用。"},
			{"www.v2ex.com", "/t/queue-database", "小项目的队列用什么？", "先用现有的数据库，等真的不够了再换。"},
		}},
	{"Which Go release added crypto/mldsa?",
		"Go 1.27 added `crypto/mldsa`, an implementation of ML-DSA as specified in FIPS 204 [S1][S2].",
		[]page{
			{"go.dev", "/doc/go1.27", "Go 1.27 release notes", "The new crypto/mldsa package implements ML-DSA, the signature scheme specified in FIPS 204."},
			{"pkg.go.dev", "/crypto/mldsa", "mldsa package", "Package mldsa implements ML-DSA, the signature scheme specified in FIPS 204."},
			{"csrc.nist.gov", "/pubs/fips/204/final", "FIPS 204", "The standard defines three parameter sets: ML-DSA-44, ML-DSA-65 and ML-DSA-87."},
			{"github.com", "/golang/go/issues", "crypto/mldsa: new package", "The proposal discusses names, key formats and how contexts are passed."},
		}},
	{"Compare what the web search APIs charge for one request, whether pages are included in that price, and which of them let a small team set a hard monthly limit instead of only sending a warning",
		"",
		[]page{
			{"exa.ai", "/pricing", "Pricing", "Searches are charged per request, and page contents are charged separately per page."},
			{"docs.tavily.com", "/documentation/api-credits", "Credits", "A basic search costs one credit, an advanced one two."},
			{"docs.firecrawl.dev", "/billing", "Billing", "Credits are charged per page, and searches are charged per result."},
			{"brave.com", "/search/api/", "Search API", "Plans differ by requests per second and by whether results may be stored."},
			{"jina.ai", "/reader", "Reader", "A page is returned as text; the price depends on the number of tokens."},
			{"www.reddit.com", "/r/selfhosted", "Which search API for a small tool?", "Several people suggest a limit of your own, because not every service offers one."},
			{"news.ycombinator.com", "/item", "Search APIs compared", "Prices per request differ less than the length of the results."},
		}},
	{"systemd socket activation: pass a listener to the service",
		"",
		[]page{
			{"www.freedesktop.org", "/software/systemd/man/latest/sd_listen_fds.html", "sd_listen_fds", "Descriptors start at 3, and LISTEN_FDS tells how many of them were passed."},
			{"0pointer.de", "/blog/projects/socket-activation.html", "Socket activation", "The socket exists before the service does, so no connection is lost while it restarts."},
			{"wiki.archlinux.org", "/title/Systemd", "systemd", "A socket unit needs a service unit with the same name."},
		}},
	{"What is the largest QR code version and how much text fits?",
		"",
		[]page{
			{"www.qrcode.com", "/en/about/version.html", "Version and capacity", "Version 40 has 177 by 177 modules and holds up to 4296 letters and digits."},
			{"en.wikipedia.org", "/wiki/QR_code", "QR code", "Version 40, the largest, has 177 by 177 modules and holds up to 4296 letters and digits or 2953 bytes."},
		}},
	{"Tailwind CSS container queries",
		"",
		[]page{
			{"tailwindcss.com", "/docs/responsive-design", "Responsive design", "Mark a parent with @container and use variants such as @md on its children."},
			{"developer.mozilla.org", "/docs/Web/CSS/CSS_containment/Container_queries", "Container queries", "Styles can depend on the size of a containing element instead of the size of the window."},
			{"web.dev", "/blog/cq-stable", "Container queries land in stable browsers", "Styles can depend on the size of a containing element; all current browsers support this."},
			{"css-tricks.com", "/css-container-queries/", "CSS container queries", "An element cannot query itself: the container has to be one of its ancestors."},
			{"caniuse.com", "/css-container-queries", "Can I use container queries?", "Supported by current versions of all major browsers."},
		}},
	{"Should our app make users change their passwords every 90 days? What do NIST, the FTC, and the UK NCSC say?",
		"**No.** Change a password when there is evidence of compromise, not on a calendar [S1][S2][S3].\n\n**NIST** does not let services require periodic changes, but they must force one when there is evidence of compromise [S1]. People who expect the next change pick weaker passwords and vary them in ways that are easy to guess [S4].\n\n**NCSC**, in the UK, found that regular changing harms rather than improves security [S2]. A stolen password is usually used at once, long before it would expire [S5].\n\n**FTC** staff wrote that required changes may do more harm than good [S3].",
		[]page{
			{"pages.nist.gov", "/800-63-4/sp800-63b/authenticators/", "Authenticators", "Services do not require periodic password changes, but force one when there is evidence of compromise."},
			{"www.ncsc.gov.uk", "/collection/passwords/updating-your-approach", "Updating your approach", "Regular expiry adds work and leads to predictable small changes. Change a password when it may be known to others."},
			{"www.ftc.gov", "/policy/advocacy-research/tech-at-ftc/2016/03/time-rethink-mandatory-password-changes", "Time to rethink mandatory password changes", "Users who must change passwords often start with weaker ones, so required changes may do more harm than good."},
			{"pages.nist.gov", "/800-63-FAQ/", "Digital identity guidelines: questions", "People who expect the next change pick weaker passwords and vary them in predictable ways."},
			{"www.ncsc.gov.uk", "/blog-post/problems-forcing-regular-password-expiry", "The problems with forcing regular password expiry", "A stolen password is usually used at once, long before it would expire."},
		}},
	{"做登录功能，要不要强制用户每 90 天改密码？NIST、FTC 和英国 NCSC 怎么说？",
		"**不要。**已知或怀疑泄露时，才要求更换 [S1][S2][S3]。\n\n**NIST** 不允许服务要求用户定期改密码；但若有证据表明密码已被攻破，就必须强制更换 [S1]。人们知道很快又要换，就会选更弱的密码，再做容易猜到的小改动 [S4]。\n\n**英国 NCSC** 认为定期更换会增加负担、催生可预测的小改动 [S2]。失窃的密码通常马上就被使用，等不到过期 [S5]。\n\n**FTC** 的技术负责人写过，强制更换可能弊大于利 [S3]。",
		[]page{
			{"pages.nist.gov", "/800-63-4/sp800-63b/authenticators/", "Authenticators", "服务不得要求用户定期改密码；有证据表明密码已被攻破时必须强制更换。"},
			{"www.ncsc.gov.uk", "/collection/passwords/updating-your-approach", "Updating your approach", "定期过期会增加负担，催生可预测的小改动。有泄露迹象时才换。"},
			{"www.ftc.gov", "/policy/advocacy-research/tech-at-ftc/2016/03/time-rethink-mandatory-password-changes", "Time to rethink mandatory password changes", "必须频繁更换的人一开始就会选更弱的密码，强制更换可能弊大于利。"},
			{"pages.nist.gov", "/800-63-FAQ/", "Digital identity guidelines: questions", "人们知道很快又要换，就会选更弱的密码，再做容易猜到的小改动。"},
			{"www.ncsc.gov.uk", "/blog-post/problems-forcing-regular-password-expiry", "The problems with forcing regular password expiry", "失窃的密码通常马上就被使用，等不到过期。"},
		}},
}
