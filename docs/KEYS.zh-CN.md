# 怎么领取 API key

[English](KEYS.md) · **简体中文**

不用注册也能试用 soseek。Exa、Tavily 和 Firecrawl 都允许少量免 key 请求。各家按网络地址限制用量，没有公布具体次数。使用 VPN、代理或机房网络时，有些服务可能不接受请求。

想多搜一些，可以到下面任何一家搜索服务的网站上注册，领取免费的 API key。

## 先选哪一家？

如果想搜索和阅读网页，又不想绑卡，可以先用 **Tavily**。每月的免费额度够普通搜索 1,000 次。

**Firecrawl** 也不用绑卡，每月有免费额度，还能读取一些需要浏览器加载才能看到内容的网页。

先接入一家就够了。想同时搜几家，或者希望一家用不了时还有别家可用，再接入第二家。

| 服务 | 注册后的免费额度 | 是否需要绑卡 |
| --- | --- | --- |
| [Exa](#exa) | 每月约 1,400 次搜索 | 可能需要绑卡验证 |
| [Tavily](#tavily) | 每月 1,000 次搜索 | 不需要 |
| [Firecrawl](#firecrawl) | 每月 500 次搜索 | 不需要 |
| [Serper](#serper) | 注册送 2,500 次搜索 | 不需要 |
| [Brave Search](#brave-search) | 每月 1,000 次搜索 | 需要绑定信用卡 |
| [Jina Reader](#jina-reader) | 注册送 1,000 万 token，只能阅读网页 | 官网未说明 |

额度和绑卡要求于 2026 年 12 月 27 日查自各家官网。表中的搜索次数按普通搜索、每次最多返回 10 条结果换算。阅读网页或使用其他功能，也可能消耗同一笔额度。

各家的套餐和价格会调整，购买前请查看官网的最新说明。

## 怎么把 key 加到 soseek 里？

1. 在自己的电脑上运行 `soseek setup`。
2. 展开想用的服务，点「领取 API key」。
3. 按下面对应的步骤注册、复制 key。
4. 回到 soseek，把 key 粘贴到「API key」一栏，点「保存」。

保存时，soseek 会实际搜索一次，检查这个 key 能不能用。Jina Reader 会读取一次网页。这次请求计入相应服务的用量。

把 key 贴在本机的设置页里就行，不用发给 Agent。

保存后，可以试着搜一次。

```sh
soseek search "Go HTTP client timeout"
```

## Exa

可以搜索和阅读网页。

1. 打开 [API keys 页面](https://dashboard.exa.ai/api-keys)，登录或注册。
2. 创建一个 API key，复制下来。
3. 回到 soseek，在「Exa」下面粘贴并保存。

Exa 每月提供 10 美元的免费额度。普通搜索每次 0.007 美元，全部用来搜索的话，大约能搜 1,400 次。注册时可能需要绑卡验证。

[查看 Exa 价格](https://exa.ai/pricing)

## Tavily

可以搜索和阅读网页。

1. 打开 [Tavily 控制台](https://app.tavily.com/home)，登录或注册。
2. 找到自己的 API key，复制下来。
3. 回到 soseek，在「Tavily」下面粘贴并保存。

免费套餐每月有 1,000 点。普通搜索每次用 1 点，阅读网页也会消耗点数。免费套餐无需绑卡。

[查看 Tavily 价格](https://www.tavily.com/pricing)

## Firecrawl

可以搜索和阅读网页，也能读取一些需要浏览器加载才能看到内容的网页。

1. 打开 [API keys 页面](https://www.firecrawl.dev/app/api-keys)，登录或注册。
2. 复制名为「Default」的 key。如果页面上还没有 key，就创建一个。
3. 回到 soseek，在「Firecrawl」下面粘贴并保存。

免费套餐每月有 1,000 点。普通搜索每次用 2 点，全部用来搜索的话，够搜 500 次。读取一个网页用 1 点。免费套餐无需绑卡。

[查看 Firecrawl 价格](https://www.firecrawl.dev/pricing)

## Serper

通过 Serper 查询 Google 的搜索结果。

1. 用邮箱[注册 Serper](https://serper.dev/signup)。
2. 在控制台里找到 API key，复制下来。
3. 回到 soseek，在「Serper」下面粘贴并保存。

注册送 2,500 次搜索，无需绑卡。官网没有说明这笔额度会不会定期补充。

[查看 Serper 价格](https://serper.dev)

## Brave Search

使用 Brave 自己建立的网页索引搜索。

1. [注册 Brave Search API](https://api-dashboard.search.brave.com/register)。
2. 选择 Search 套餐，绑定信用卡。
3. 在 [API keys 页面](https://api-dashboard.search.brave.com/app/keys)创建一个 key，复制下来。
4. 回到 soseek，在「Brave Search」下面粘贴并保存。

每月的免费额度够普通搜索 1,000 次。开通套餐需要绑定信用卡。

默认情况下，任务结束约 10 分钟后，soseek 会删除 Brave 返回的搜索结果。[哪些内容还会保留](PROVIDERS.md#results-that-are-not-kept)

[查看 Brave Search 价格](https://api-dashboard.search.brave.com/documentation/pricing)

## Jina Reader

知道网址时，可以用它读取网页。要搜索网页，还需要接入一家搜索服务。

1. 打开 [Jina Reader](https://jina.ai/reader/)，选择创建 API key。
2. 复制生成的 key。
3. 回到 soseek，在「Jina Reader」下面粘贴并保存。

注册送 1,000 万 token。能读多少个网页，取决于每个网页的长度。

[查看 Jina Reader 价格](https://jina.ai/reader/)

## 填了 key 还是用不了？

- **key 被拒绝。** 检查有没有复制完整，以及是否贴在了对应的服务下面。
- **达到用量限制。** 到服务商的控制台看看。如果只是请求太频繁，等一会儿再试。如果免费额度已经用完，可以等下次补充、换一家服务，或者购买额度。
- **暂时连不上。** 可以稍后重试，或先用其他服务。

想单独检查某一家，可以在搜索时指定它。以 Tavily 为例：

```sh
soseek search "Go HTTP client timeout" --provider tavily
```

指定 `--provider` 后，soseek 会直接告诉你这家服务返回了什么。即使失败，也不会切换到其他服务。

## 没有浏览器怎么办？

在自己的终端里添加服务。以 Tavily 为例：

```sh
soseek local add tavily
```

如果已经设置了环境变量 `TAVILY_API_KEY`，soseek 会直接使用它。否则，按提示粘贴 key 即可，终端不会显示输入的内容。

其他服务的名称、自己的 SearXNG 实例和研究模型的接入方法，见[搜索服务和模型](PROVIDERS.md)。
