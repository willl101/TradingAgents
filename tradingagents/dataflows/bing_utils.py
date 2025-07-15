import requests
import json
from datetime import datetime, timedelta
from typing import Annotated, Optional
import os


def get_bing_api_key():
    """获取 Bing Search API 密钥"""
    return os.getenv("BING_API_KEY")


def bing_web_search(
    query: str,
    count: int = 10,
    offset: int = 0,
    market: str = "en-US",
    safe_search: str = "Moderate"
) -> dict:
    """
    使用 Bing Web Search API 进行搜索
    
    Args:
        query: 搜索查询
        count: 返回结果数量
        offset: 结果偏移量
        market: 市场代码 (en-US, zh-CN, etc.)
        safe_search: 安全搜索级别 (Off, Moderate, Strict)
    
    Returns:
        dict: Bing API 返回的数据
    """
    api_key = get_bing_api_key()
    if not api_key:
        raise ValueError("BING_API_KEY environment variable not set")
    
    url = "https://api.bing.microsoft.com/v7.0/search"
    
    headers = {
        "Ocp-Apim-Subscription-Key": api_key,
        "Content-Type": "application/json"
    }
    
    params = {
        "q": query,
        "count": count,
        "offset": offset,
        "mkt": market,
        "safeSearch": safe_search
    }
    
    try:
        response = requests.get(url, headers=headers, params=params)
        response.raise_for_status()
        
        data = response.json()
        return data
        
    except requests.exceptions.RequestException as e:
        print(f"Error fetching data from Bing Search API: {e}")
        return {}
    except json.JSONDecodeError as e:
        print(f"Error parsing Bing Search API response: {e}")
        return {}


def bing_news_search(
    query: str,
    count: int = 10,
    offset: int = 0,
    market: str = "en-US",
    category: str = "Business",
    sort_by: str = "Date",
    since: Optional[str] = None
) -> dict:
    """
    使用 Bing News Search API 进行新闻搜索
    
    Args:
        query: 搜索查询
        count: 返回结果数量
        offset: 结果偏移量
        market: 市场代码 (en-US, zh-CN, etc.)
        category: 新闻类别 (Business, Entertainment, Health, etc.)
        sort_by: 排序方式 (Date, Relevance)
        since: 从什么时候开始的时间戳
    
    Returns:
        dict: Bing News API 返回的数据
    """
    api_key = get_bing_api_key()
    if not api_key:
        raise ValueError("BING_API_KEY environment variable not set")
    
    url = "https://api.bing.microsoft.com/v7.0/news/search"
    
    headers = {
        "Ocp-Apim-Subscription-Key": api_key,
        "Content-Type": "application/json"
    }
    
    params = {
        "q": query,
        "count": count,
        "offset": offset,
        "mkt": market,
        "category": category,
        "sortBy": sort_by
    }
    
    if since:
        params["since"] = since
    
    try:
        response = requests.get(url, headers=headers, params=params)
        response.raise_for_status()
        
        data = response.json()
        return data
        
    except requests.exceptions.RequestException as e:
        print(f"Error fetching data from Bing News API: {e}")
        return {}
    except json.JSONDecodeError as e:
        print(f"Error parsing Bing News API response: {e}")
        return {}


def get_stock_news_bing(ticker: str, curr_date: str, look_back_days: int = 7) -> str:
    """
    获取股票相关新闻 (Bing News Search)
    
    Args:
        ticker: 股票代码
        curr_date: 当前日期 (YYYY-MM-DD)
        look_back_days: 回溯天数
    
    Returns:
        str: 格式化的新闻内容
    """
    try:
        start_date = datetime.strptime(curr_date, "%Y-%m-%d")
        before = start_date - timedelta(days=look_back_days)
        
        # 构建搜索查询
        query = f"{ticker} stock news earnings financial"
        
        # 计算时间戳（毫秒）
        since_timestamp = int(before.timestamp() * 1000)
        
        data = bing_news_search(
            query=query,
            count=15,
            market="en-US",
            category="Business",
            sort_by="Date",
            since=str(since_timestamp)
        )
        
        if not data or "value" not in data:
            return f"No news found for {ticker} from {before.strftime('%Y-%m-%d')} to {curr_date}"
        
        articles = data["value"]
        
        if not articles:
            return f"No news found for {ticker} from {before.strftime('%Y-%m-%d')} to {curr_date}"
        
        combined_result = f"## {ticker} News from Bing Search ({before.strftime('%Y-%m-%d')} to {curr_date}):\n\n"
        
        for article in articles:
            name = article.get("name", "")
            description = article.get("description", "")
            url = article.get("url", "")
            date_published = article.get("datePublished", "")
            
            # 获取来源信息
            provider = article.get("provider", [])
            source = provider[0].get("name", "") if provider else ""
            
            if name and description:
                combined_result += f"### {name}\n"
                combined_result += f"**Source:** {source}\n"
                combined_result += f"**Published:** {date_published}\n"
                combined_result += f"**Description:** {description}\n"
                combined_result += f"**URL:** {url}\n\n"
        
        return combined_result
        
    except Exception as e:
        print(f"Error in get_stock_news_bing: {e}")
        return f"Error fetching news for {ticker}: {str(e)}"


def get_global_news_bing(curr_date: str, look_back_days: int = 7) -> str:
    """
    获取全球经济新闻 (Bing News Search)
    
    Args:
        curr_date: 当前日期 (YYYY-MM-DD)
        look_back_days: 回溯天数
    
    Returns:
        str: 格式化的新闻内容
    """
    try:
        start_date = datetime.strptime(curr_date, "%Y-%m-%d")
        before = start_date - timedelta(days=look_back_days)
        
        # 构建搜索查询
        query = "global economy market financial trading stocks inflation federal reserve"
        
        # 计算时间戳（毫秒）
        since_timestamp = int(before.timestamp() * 1000)
        
        data = bing_news_search(
            query=query,
            count=20,
            market="en-US",
            category="Business",
            sort_by="Date",
            since=str(since_timestamp)
        )
        
        if not data or "value" not in data:
            return f"No global news found from {before.strftime('%Y-%m-%d')} to {curr_date}"
        
        articles = data["value"]
        
        if not articles:
            return f"No global news found from {before.strftime('%Y-%m-%d')} to {curr_date}"
        
        combined_result = f"## Global Economic News from Bing Search ({before.strftime('%Y-%m-%d')} to {curr_date}):\n\n"
        
        for article in articles:
            name = article.get("name", "")
            description = article.get("description", "")
            url = article.get("url", "")
            date_published = article.get("datePublished", "")
            
            # 获取来源信息
            provider = article.get("provider", [])
            source = provider[0].get("name", "") if provider else ""
            
            if name and description:
                combined_result += f"### {name}\n"
                combined_result += f"**Source:** {source}\n"
                combined_result += f"**Published:** {date_published}\n"
                combined_result += f"**Description:** {description}\n"
                combined_result += f"**URL:** {url}\n\n"
        
        return combined_result
        
    except Exception as e:
        print(f"Error in get_global_news_bing: {e}")
        return f"Error fetching global news: {str(e)}"


def get_market_search_bing(query: str, market: str = "en-US") -> str:
    """
    使用 Bing Web Search 进行市场相关搜索
    
    Args:
        query: 搜索查询
        market: 市场代码
    
    Returns:
        str: 格式化的搜索结果
    """
    try:
        data = bing_web_search(
            query=query,
            count=10,
            market=market
        )
        
        if not data or "webPages" not in data:
            return f"No web results found for query: {query}"
        
        web_pages = data["webPages"].get("value", [])
        
        if not web_pages:
            return f"No web results found for query: {query}"
        
        combined_result = f"## Web Search Results for '{query}':\n\n"
        
        for page in web_pages:
            name = page.get("name", "")
            snippet = page.get("snippet", "")
            url = page.get("url", "")
            date_last_crawled = page.get("dateLastCrawled", "")
            
            if name and snippet:
                combined_result += f"### {name}\n"
                combined_result += f"**URL:** {url}\n"
                combined_result += f"**Last Crawled:** {date_last_crawled}\n"
                combined_result += f"**Snippet:** {snippet}\n\n"
        
        return combined_result
        
    except Exception as e:
        print(f"Error in get_market_search_bing: {e}")
        return f"Error performing web search: {str(e)}"


def get_trending_topics_bing(category: str = "Business") -> str:
    """
    获取 Bing 趋势话题
    
    Args:
        category: 新闻类别
    
    Returns:
        str: 格式化的趋势话题
    """
    try:
        # 获取商业类别的趋势新闻
        data = bing_news_search(
            query="trending business news",
            count=15,
            market="en-US",
            category=category,
            sort_by="Date"
        )
        
        if not data or "value" not in data:
            return f"No trending topics found for {category}"
        
        articles = data["value"]
        
        if not articles:
            return f"No trending topics found for {category}"
        
        combined_result = f"## Trending {category} Topics:\n\n"
        
        for article in articles:
            name = article.get("name", "")
            description = article.get("description", "")
            url = article.get("url", "")
            date_published = article.get("datePublished", "")
            
            # 获取来源信息
            provider = article.get("provider", [])
            source = provider[0].get("name", "") if provider else ""
            
            if name and description:
                combined_result += f"### {name}\n"
                combined_result += f"**Source:** {source}\n"
                combined_result += f"**Published:** {date_published}\n"
                combined_result += f"**Description:** {description}\n"
                combined_result += f"**URL:** {url}\n\n"
        
        return combined_result
        
    except Exception as e:
        print(f"Error in get_trending_topics_bing: {e}")
        return f"Error fetching trending topics: {str(e)}" 