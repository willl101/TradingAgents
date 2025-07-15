import requests
import json
from datetime import datetime, timedelta
from typing import Annotated, Optional
import os


def get_news_api_key():
    """获取 News API 密钥"""
    return os.getenv("NEWS_API_KEY")


def get_news_data(
    query: str,
    start_date: str,
    end_date: str,
    language: str = "en",
    sort_by: str = "publishedAt",
    page_size: int = 20
) -> list:
    """
    使用 News API 搜索新闻
    
    Args:
        query: 搜索关键词
        start_date: 开始日期 (YYYY-MM-DD)
        end_date: 结束日期 (YYYY-MM-DD)
        language: 语言代码 (en, zh, etc.)
        sort_by: 排序方式 (publishedAt, relevancy, popularity)
        page_size: 每页结果数量
    
    Returns:
        list: 新闻结果列表
    """
    api_key = get_news_api_key()
    if not api_key:
        raise ValueError("NEWS_API_KEY environment variable not set")
    
    url = "https://newsapi.org/v2/everything"
    
    params = {
        "q": query,
        "from": start_date,
        "to": end_date,
        "language": language,
        "sortBy": sort_by,
        "pageSize": page_size,
        "apiKey": api_key
    }
    
    try:
        response = requests.get(url, params=params)
        response.raise_for_status()
        
        data = response.json()
        
        if data.get("status") != "ok":
            raise ValueError(f"News API error: {data.get('message', 'Unknown error')}")
        
        articles = data.get("articles", [])
        
        news_results = []
        for article in articles:
            news_results.append({
                "title": article.get("title", ""),
                "description": article.get("description", ""),
                "url": article.get("url", ""),
                "source": article.get("source", {}).get("name", ""),
                "published_at": article.get("publishedAt", ""),
                "content": article.get("content", "")
            })
        
        return news_results
        
    except requests.exceptions.RequestException as e:
        print(f"Error fetching news from News API: {e}")
        return []
    except json.JSONDecodeError as e:
        print(f"Error parsing News API response: {e}")
        return []


def get_stock_news_newsapi(ticker: str, curr_date: str, look_back_days: int = 7) -> str:
    """
    获取股票相关新闻 (News API)
    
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
        before_str = before.strftime("%Y-%m-%d")
        
        # 构建搜索查询
        query = f"{ticker} stock OR {ticker} shares OR {ticker} earnings"
        
        news_results = get_news_data(
            query=query,
            start_date=before_str,
            end_date=curr_date,
            language="en",
            sort_by="publishedAt",
            page_size=10
        )
        
        if not news_results:
            return f"No news found for {ticker} from {before_str} to {curr_date}"
        
        combined_result = f"## {ticker} News from News API ({before_str} to {curr_date}):\n\n"
        
        for news in news_results:
            if news["title"] and news["description"]:
                combined_result += f"### {news['title']}\n"
                combined_result += f"**Source:** {news['source']}\n"
                combined_result += f"**Published:** {news['published_at']}\n"
                combined_result += f"**Description:** {news['description']}\n"
                combined_result += f"**URL:** {news['url']}\n\n"
        
        return combined_result
        
    except Exception as e:
        print(f"Error in get_stock_news_newsapi: {e}")
        return f"Error fetching news for {ticker}: {str(e)}"


def get_global_news_newsapi(curr_date: str, look_back_days: int = 7) -> str:
    """
    获取全球经济新闻 (News API)
    
    Args:
        curr_date: 当前日期 (YYYY-MM-DD)
        look_back_days: 回溯天数
    
    Returns:
        str: 格式化的新闻内容
    """
    try:
        start_date = datetime.strptime(curr_date, "%Y-%m-%d")
        before = start_date - timedelta(days=look_back_days)
        before_str = before.strftime("%Y-%m-%d")
        
        # 构建搜索查询
        query = "economy OR market OR trading OR finance OR stocks OR inflation OR fed OR interest rates"
        
        news_results = get_news_data(
            query=query,
            start_date=before_str,
            end_date=curr_date,
            language="en",
            sort_by="publishedAt",
            page_size=15
        )
        
        if not news_results:
            return f"No global news found from {before_str} to {curr_date}"
        
        combined_result = f"## Global Economic News from News API ({before_str} to {curr_date}):\n\n"
        
        for news in news_results:
            if news["title"] and news["description"]:
                combined_result += f"### {news['title']}\n"
                combined_result += f"**Source:** {news['source']}\n"
                combined_result += f"**Published:** {news['published_at']}\n"
                combined_result += f"**Description:** {news['description']}\n"
                combined_result += f"**URL:** {news['url']}\n\n"
        
        return combined_result
        
    except Exception as e:
        print(f"Error in get_global_news_newsapi: {e}")
        return f"Error fetching global news: {str(e)}" 