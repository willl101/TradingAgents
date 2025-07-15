import requests
import json
from datetime import datetime, timedelta
from typing import Annotated, Optional
import os


def get_alpha_vantage_api_key():
    """获取 Alpha Vantage API 密钥"""
    return os.getenv("ALPHA_VANTAGE_API_KEY")


def get_news_sentiment(
    tickers: str,
    time_from: Optional[str] = None,
    time_to: Optional[str] = None,
    sort: str = "LATEST",
    limit: int = 50
) -> dict:
    """
    使用 Alpha Vantage News Sentiment API 获取新闻情感分析
    
    Args:
        tickers: 股票代码，多个用逗号分隔
        time_from: 开始时间 (YYYYMMDDTHHMM)
        time_to: 结束时间 (YYYYMMDDTHHMM)
        sort: 排序方式 (LATEST, EARLIEST, RELEVANCE)
        limit: 结果数量限制
    
    Returns:
        dict: Alpha Vantage API 返回的数据
    """
    api_key = get_alpha_vantage_api_key()
    if not api_key:
        raise ValueError("ALPHA_VANTAGE_API_KEY environment variable not set")
    
    url = "https://www.alphavantage.co/query"
    
    params = {
        "function": "NEWS_SENTIMENT",
        "tickers": tickers,
        "sort": sort,
        "limit": limit,
        "apikey": api_key
    }
    
    if time_from:
        params["time_from"] = time_from
    if time_to:
        params["time_to"] = time_to
    
    try:
        response = requests.get(url, params=params)
        response.raise_for_status()
        
        data = response.json()
        
        # 检查 API 错误
        if "Error Message" in data:
            raise ValueError(f"Alpha Vantage API error: {data['Error Message']}")
        
        if "Note" in data:
            raise ValueError(f"Alpha Vantage API note: {data['Note']}")
        
        return data
        
    except requests.exceptions.RequestException as e:
        print(f"Error fetching data from Alpha Vantage API: {e}")
        return {}
    except json.JSONDecodeError as e:
        print(f"Error parsing Alpha Vantage API response: {e}")
        return {}


def get_stock_news_alphavantage(ticker: str, curr_date: str, look_back_days: int = 7) -> str:
    """
    获取股票相关新闻 (Alpha Vantage)
    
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
        
        # Alpha Vantage 需要的时间格式 YYYYMMDDTHHMM
        time_from = before.strftime("%Y%m%dT0000")
        time_to = start_date.strftime("%Y%m%dT2359")
        
        data = get_news_sentiment(
            tickers=ticker,
            time_from=time_from,
            time_to=time_to,
            sort="LATEST",
            limit=20
        )
        
        if not data or "feed" not in data:
            return f"No news found for {ticker} from {before.strftime('%Y-%m-%d')} to {curr_date}"
        
        feed = data["feed"]
        
        if not feed:
            return f"No news found for {ticker} from {before.strftime('%Y-%m-%d')} to {curr_date}"
        
        combined_result = f"## {ticker} News from Alpha Vantage ({before.strftime('%Y-%m-%d')} to {curr_date}):\n\n"
        
        for article in feed:
            title = article.get("title", "")
            summary = article.get("summary", "")
            url = article.get("url", "")
            time_published = article.get("time_published", "")
            source = article.get("source", "")
            
            # 获取情感分析数据
            overall_sentiment = article.get("overall_sentiment_label", "")
            overall_score = article.get("overall_sentiment_score", 0)
            
            # 获取股票相关的情感分析
            ticker_sentiment = ""
            if "ticker_sentiment" in article:
                for ts in article["ticker_sentiment"]:
                    if ts.get("ticker") == ticker:
                        sentiment_label = ts.get("ticker_sentiment_label", "")
                        sentiment_score = ts.get("ticker_sentiment_score", 0)
                        ticker_sentiment = f"**{ticker} Sentiment:** {sentiment_label} ({sentiment_score:.3f})\n"
                        break
            
            if title and summary:
                combined_result += f"### {title}\n"
                combined_result += f"**Source:** {source}\n"
                combined_result += f"**Published:** {time_published}\n"
                combined_result += f"**Overall Sentiment:** {overall_sentiment} ({overall_score:.3f})\n"
                combined_result += ticker_sentiment
                combined_result += f"**Summary:** {summary}\n"
                combined_result += f"**URL:** {url}\n\n"
        
        return combined_result
        
    except Exception as e:
        print(f"Error in get_stock_news_alphavantage: {e}")
        return f"Error fetching news for {ticker}: {str(e)}"


def get_global_news_alphavantage(curr_date: str, look_back_days: int = 7) -> str:
    """
    获取全球经济新闻 (Alpha Vantage)
    
    Args:
        curr_date: 当前日期 (YYYY-MM-DD)
        look_back_days: 回溯天数
    
    Returns:
        str: 格式化的新闻内容
    """
    try:
        start_date = datetime.strptime(curr_date, "%Y-%m-%d")
        before = start_date - timedelta(days=look_back_days)
        
        # Alpha Vantage 需要的时间格式 YYYYMMDDTHHMM
        time_from = before.strftime("%Y%m%dT0000")
        time_to = start_date.strftime("%Y%m%dT2359")
        
        # 使用主要市场 ETF 和指数来获取全球经济新闻
        tickers = "SPY,QQQ,VTI,DIA,IWM"  # 主要市场 ETF
        
        data = get_news_sentiment(
            tickers=tickers,
            time_from=time_from,
            time_to=time_to,
            sort="LATEST",
            limit=30
        )
        
        if not data or "feed" not in data:
            return f"No global news found from {before.strftime('%Y-%m-%d')} to {curr_date}"
        
        feed = data["feed"]
        
        if not feed:
            return f"No global news found from {before.strftime('%Y-%m-%d')} to {curr_date}"
        
        combined_result = f"## Global Economic News from Alpha Vantage ({before.strftime('%Y-%m-%d')} to {curr_date}):\n\n"
        
        for article in feed:
            title = article.get("title", "")
            summary = article.get("summary", "")
            url = article.get("url", "")
            time_published = article.get("time_published", "")
            source = article.get("source", "")
            
            # 获取情感分析数据
            overall_sentiment = article.get("overall_sentiment_label", "")
            overall_score = article.get("overall_sentiment_score", 0)
            
            if title and summary:
                combined_result += f"### {title}\n"
                combined_result += f"**Source:** {source}\n"
                combined_result += f"**Published:** {time_published}\n"
                combined_result += f"**Overall Sentiment:** {overall_sentiment} ({overall_score:.3f})\n"
                combined_result += f"**Summary:** {summary}\n"
                combined_result += f"**URL:** {url}\n\n"
        
        return combined_result
        
    except Exception as e:
        print(f"Error in get_global_news_alphavantage: {e}")
        return f"Error fetching global news: {str(e)}"


def get_market_sentiment_analysis(tickers: str, curr_date: str, look_back_days: int = 7) -> dict:
    """
    获取市场情感分析汇总
    
    Args:
        tickers: 股票代码，多个用逗号分隔
        curr_date: 当前日期 (YYYY-MM-DD)
        look_back_days: 回溯天数
    
    Returns:
        dict: 情感分析汇总数据
    """
    try:
        start_date = datetime.strptime(curr_date, "%Y-%m-%d")
        before = start_date - timedelta(days=look_back_days)
        
        time_from = before.strftime("%Y%m%dT0000")
        time_to = start_date.strftime("%Y%m%dT2359")
        
        data = get_news_sentiment(
            tickers=tickers,
            time_from=time_from,
            time_to=time_to,
            sort="LATEST",
            limit=50
        )
        
        if not data or "feed" not in data:
            return {"error": "No data available"}
        
        feed = data["feed"]
        
        # 分析情感分布
        sentiment_counts = {"Bullish": 0, "Bearish": 0, "Neutral": 0}
        sentiment_scores = []
        
        for article in feed:
            sentiment = article.get("overall_sentiment_label", "")
            score = article.get("overall_sentiment_score", 0)
            
            if sentiment in sentiment_counts:
                sentiment_counts[sentiment] += 1
            sentiment_scores.append(score)
        
        # 计算平均情感分数
        avg_sentiment = sum(sentiment_scores) / len(sentiment_scores) if sentiment_scores else 0
        
        return {
            "period": f"{before.strftime('%Y-%m-%d')} to {curr_date}",
            "total_articles": len(feed),
            "sentiment_distribution": sentiment_counts,
            "average_sentiment_score": avg_sentiment,
            "tickers": tickers
        }
        
    except Exception as e:
        print(f"Error in get_market_sentiment_analysis: {e}")
        return {"error": str(e)} 