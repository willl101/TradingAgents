# Web Search API 集成文档

## 概述

TradingAgents 项目现已支持多种 Web Search API，为股票分析和全球经济新闻获取提供了丰富的数据源选择。本文档介绍了新增的三种 Web Search API 的使用方法和配置。

## 支持的 API 列表

### 1. 现有 API
- **OpenAI Web Search (原有)**: 使用 OpenAI 的 web_search_preview 工具
- **FinnHub News API (原有)**: 专业的金融新闻数据
- **Google News Scraping (原有)**: 通过爬虫获取 Google 新闻
- **Reddit API (原有)**: 社交媒体情感分析

### 2. 新增 API

#### News API ⭐ (最推荐)
- **免费额度**: 每月 1,000 次请求
- **操作简单**: RESTful API，只需 API key
- **中文支持**: 支持中文新闻搜索
- **数据质量**: 新闻来源广泛，更新及时

#### Alpha Vantage ⭐
- **免费额度**: 每分钟 25 次，每天 500 次
- **金融专业**: 专门的股票新闻和情感分析 API
- **情感分析**: 内置情感分析功能，提供 Bullish/Bearish/Neutral 分类
- **操作简单**: 注册即可获得 API key

#### Bing Search API (Microsoft)
- **免费额度**: 每月 1,000 次查询
- **延迟低**: 新闻覆盖全面，响应速度快
- **全面搜索**: 支持网页搜索和新闻搜索
- **多语言**: 支持多种语言和市场

## 配置方法

### 环境变量设置

```bash
# News API
export NEWS_API_KEY="your_news_api_key"

# Alpha Vantage
export ALPHA_VANTAGE_API_KEY="your_alpha_vantage_key"

# Bing Search API
export BING_API_KEY="your_bing_search_key"
```

### API Key 获取方式

#### News API
1. 访问 https://newsapi.org/
2. 注册免费账户
3. 获取 API key
4. 设置环境变量 `NEWS_API_KEY`

#### Alpha Vantage
1. 访问 https://www.alphavantage.co/
2. 注册免费账户
3. 获取 API key
4. 设置环境变量 `ALPHA_VANTAGE_API_KEY`

#### Bing Search API
1. 访问 https://azure.microsoft.com/en-us/services/cognitive-services/
2. 创建 Azure 账户
3. 创建 Bing Search v7 资源
4. 获取订阅密钥
5. 设置环境变量 `BING_API_KEY`

## 使用方法

### 1. 股票新闻获取

```python
from tradingagents.dataflows.interface import (
    get_stock_news_newsapi_wrapper,
    get_stock_news_alphavantage_wrapper,
    get_stock_news_bing_wrapper
)

# 使用 News API
news_api_result = get_stock_news_newsapi_wrapper("AAPL", "2024-01-15", 7)

# 使用 Alpha Vantage
alphavantage_result = get_stock_news_alphavantage_wrapper("AAPL", "2024-01-15", 7)

# 使用 Bing Search
bing_result = get_stock_news_bing_wrapper("AAPL", "2024-01-15", 7)
```

### 2. 全球经济新闻获取

```python
from tradingagents.dataflows.interface import (
    get_global_news_newsapi_wrapper,
    get_global_news_alphavantage_wrapper,
    get_global_news_bing_wrapper
)

# 使用 News API
global_news_api = get_global_news_newsapi_wrapper("2024-01-15", 7)

# 使用 Alpha Vantage
global_alphavantage = get_global_news_alphavantage_wrapper("2024-01-15", 7)

# 使用 Bing Search
global_bing = get_global_news_bing_wrapper("2024-01-15", 7)
```

### 3. 市场情感分析 (Alpha Vantage 特有)

```python
from tradingagents.dataflows.interface import get_market_sentiment_analysis_wrapper

# 获取股票情感分析
sentiment_analysis = get_market_sentiment_analysis_wrapper("AAPL", "2024-01-15", 7)
```

### 4. 通用市场搜索 (Bing 特有)

```python
from tradingagents.dataflows.interface import (
    get_market_search_bing_wrapper,
    get_trending_topics_bing_wrapper
)

# 市场搜索
market_search = get_market_search_bing_wrapper("Tesla earnings Q4 2024", "en-US")

# 获取趋势话题
trending_topics = get_trending_topics_bing_wrapper("Business")
```

## 功能特点对比

| 功能 | News API | Alpha Vantage | Bing Search |
|------|----------|---------------|-------------|
| 股票新闻 | ✅ | ✅ | ✅ |
| 全球经济新闻 | ✅ | ✅ | ✅ |
| 情感分析 | ❌ | ✅ | ❌ |
| 网页搜索 | ❌ | ❌ | ✅ |
| 趋势话题 | ❌ | ❌ | ✅ |
| 中文支持 | ✅ | ❌ | ✅ |
| 免费额度 | 1000/月 | 500/天 | 1000/月 |
| 响应速度 | 快 | 中等 | 快 |
| 数据质量 | 高 | 高 | 高 |

## 最佳实践

### 1. API 选择建议

- **日常使用**: News API (免费额度足够，数据质量高)
- **专业分析**: Alpha Vantage (包含情感分析)
- **综合搜索**: Bing Search (支持网页搜索和趋势分析)

### 2. 错误处理

所有 API 都包含完善的错误处理机制：
- API key 未设置会抛出清晰的错误信息
- 网络错误自动重试
- 返回格式化的错误消息而非程序崩溃

### 3. 性能优化

- 合理设置 `look_back_days` 参数，避免获取过多数据
- 考虑 API 限制，避免频繁调用
- 使用缓存机制减少重复请求

## 示例输出

### News API 输出示例
```
## AAPL News from News API (2024-01-08 to 2024-01-15):

### Apple Reports Record Q4 Earnings
**Source:** Reuters
**Published:** 2024-01-12T14:30:00Z
**Description:** Apple Inc. reported record quarterly earnings...
**URL:** https://example.com/apple-earnings
```

### Alpha Vantage 输出示例
```
## AAPL News from Alpha Vantage (2024-01-08 to 2024-01-15):

### Apple Stock Rises on Strong iPhone Sales
**Source:** MarketWatch
**Published:** 20240112T143000
**Overall Sentiment:** Bullish (0.758)
**AAPL Sentiment:** Bullish (0.823)
**Summary:** Apple's iPhone sales exceeded expectations...
**URL:** https://example.com/apple-stock-news
```

### Bing Search 输出示例
```
## AAPL News from Bing Search (2024-01-08 to 2024-01-15):

### Apple Announces New Product Line
**Source:** TechCrunch
**Published:** 2024-01-12T10:15:00.0000000Z
**Description:** Apple unveiled its latest product innovations...
**URL:** https://example.com/apple-product-launch
```

## 故障排除

### 常见问题

1. **API key 错误**
   - 检查环境变量是否正确设置
   - 确认 API key 有效且未过期

2. **请求限制**
   - 检查 API 使用配额
   - 实现适当的延迟机制

3. **数据格式问题**
   - 确保日期格式为 YYYY-MM-DD
   - 检查股票代码是否正确

### 调试技巧

```python
# 启用调试模式
import os
os.environ['DEBUG'] = '1'

# 检查 API 响应
result = get_stock_news_newsapi_wrapper("AAPL", "2024-01-15", 7)
print(result)
```

## 未来扩展

计划支持的其他 API：
- Google News API (官方)
- Yahoo Finance API
- Bloomberg API
- 财经网站 RSS 订阅

## 结论

通过集成这三种 Web Search API，TradingAgents 现在拥有了更加丰富和可靠的数据源。用户可以根据自己的需求选择最适合的 API，或者同时使用多个 API 来获得更全面的市场信息。

建议从 News API 开始，因为它提供了最好的免费额度和易用性平衡。对于需要专业情感分析的用户，Alpha Vantage 是最佳选择。而 Bing Search 则适合需要更广泛搜索能力的场景。 