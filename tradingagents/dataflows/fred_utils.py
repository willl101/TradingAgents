import requests
import json
import pandas as pd
from datetime import datetime, timedelta
from typing import Annotated, Optional, Dict, List
import os


def get_fred_api_key() -> str:
    """获取 FRED API 密钥"""
    api_key = os.getenv("FRED_API_KEY")
    if not api_key:
        raise ValueError("FRED_API_KEY environment variable not set")
    return api_key


def get_fred_series(
    series_id: str,
    start_date: Optional[str] = None,
    end_date: Optional[str] = None,
    frequency: str = "d",
    units: str = "lin"
) -> Dict:
    """
    获取FRED数据系列
    
    Args:
        series_id: FRED 系列ID
        start_date: 开始日期 (YYYY-MM-DD)
        end_date: 结束日期 (YYYY-MM-DD)
        frequency: 频率 (d=daily, w=weekly, m=monthly, q=quarterly, a=annual)
        units: 单位 (lin=levels, chg=change, ch1=1-period change, pch=percent change)
    
    Returns:
        Dict: FRED API 返回的数据
    """
    api_key = get_fred_api_key()
    url = "https://api.stlouisfed.org/fred/series/observations"
    
    params = {
        "series_id": series_id,
        "api_key": api_key,
        "file_type": "json",
        "frequency": frequency,
        "units": units
    }
    
    if start_date:
        params["observation_start"] = start_date
    if end_date:
        params["observation_end"] = end_date
    
    try:
        response = requests.get(url, params=params)
        response.raise_for_status()
        
        data = response.json()
        
        if "error_code" in data:
            raise ValueError(f"FRED API error: {data.get('error_message', 'Unknown error')}")
        
        return data
        
    except requests.exceptions.RequestException as e:
        print(f"Error fetching FRED data: {e}")
        return {}
    except json.JSONDecodeError as e:
        print(f"Error parsing FRED response: {e}")
        return {}


def get_economic_indicators(
    curr_date: str,
    look_back_days: int = 30
) -> str:
    """
    获取主要经济指标数据
    
    Args:
        curr_date: 当前日期 (YYYY-MM-DD)
        look_back_days: 回溯天数
    
    Returns:
        str: 格式化的经济指标数据
    """
    try:
        start_date = datetime.strptime(curr_date, "%Y-%m-%d")
        before = start_date - timedelta(days=look_back_days)
        before_str = before.strftime("%Y-%m-%d")
        
        # 主要经济指标
        indicators = {
            "GDP": "GDP",
            "CPI": "CPIAUCSL",
            "PCE": "PCE",
            "Unemployment": "UNRATE",
            "Fed_Funds_Rate": "FEDFUNDS",
            "10Y_Treasury": "DGS10",
            "2Y_Treasury": "DGS2",
            "SP500": "SP500",
            "VIX": "VIXCLS"
        }
        
        combined_result = f"## Economic Indicators from FRED ({before_str} to {curr_date}):\n\n"
        
        for name, series_id in indicators.items():
            try:
                data = get_fred_series(
                    series_id=series_id,
                    start_date=before_str,
                    end_date=curr_date,
                    frequency="d"
                )
                
                if data and "observations" in data:
                    observations = data["observations"]
                    if observations:
                        latest_obs = observations[-1]
                        if latest_obs["value"] != ".":
                            combined_result += f"**{name}**: {latest_obs['value']} (as of {latest_obs['date']})\n\n"
                        else:
                            combined_result += f"**{name}**: No recent data available\n\n"
                    else:
                        combined_result += f"**{name}**: No data available\n\n"
                else:
                    combined_result += f"**{name}**: Failed to fetch data\n\n"
                    
            except Exception as e:
                combined_result += f"**{name}**: Error fetching data - {str(e)}\n\n"
        
        return combined_result
        
    except Exception as e:
        print(f"Error in get_economic_indicators: {e}")
        return f"Error fetching economic indicators: {str(e)}"


def get_fed_policy_data(
    curr_date: str,
    look_back_days: int = 90
) -> str:
    """
    获取美联储政策相关数据
    
    Args:
        curr_date: 当前日期 (YYYY-MM-DD)
        look_back_days: 回溯天数
    
    Returns:
        str: 格式化的美联储政策数据
    """
    try:
        start_date = datetime.strptime(curr_date, "%Y-%m-%d")
        before = start_date - timedelta(days=look_back_days)
        before_str = before.strftime("%Y-%m-%d")
        
        # 美联储政策指标
        fed_indicators = {
            "Fed_Funds_Rate": "FEDFUNDS",
            "Fed_Funds_Target": "DFEDTARU",
            "M1_Money_Supply": "M1SL",
            "M2_Money_Supply": "M2SL",
            "Total_Assets": "WALCL",
            "Effective_Fed_Funds": "EFFR"
        }
        
        combined_result = f"## Federal Reserve Policy Data from FRED ({before_str} to {curr_date}):\n\n"
        
        for name, series_id in fed_indicators.items():
            try:
                data = get_fred_series(
                    series_id=series_id,
                    start_date=before_str,
                    end_date=curr_date,
                    frequency="d"
                )
                
                if data and "observations" in data:
                    observations = data["observations"]
                    if observations:
                        # 获取最近的有效数据
                        latest_obs = None
                        for obs in reversed(observations):
                            if obs["value"] != ".":
                                latest_obs = obs
                                break
                        
                        if latest_obs:
                            combined_result += f"**{name}**: {latest_obs['value']} (as of {latest_obs['date']})\n\n"
                        else:
                            combined_result += f"**{name}**: No recent data available\n\n"
                    else:
                        combined_result += f"**{name}**: No data available\n\n"
                else:
                    combined_result += f"**{name}**: Failed to fetch data\n\n"
                    
            except Exception as e:
                combined_result += f"**{name}**: Error fetching data - {str(e)}\n\n"
        
        return combined_result
        
    except Exception as e:
        print(f"Error in get_fed_policy_data: {e}")
        return f"Error fetching Fed policy data: {str(e)}"


def get_inflation_data(
    curr_date: str,
    look_back_days: int = 365
) -> str:
    """
    获取通胀相关数据
    
    Args:
        curr_date: 当前日期 (YYYY-MM-DD)
        look_back_days: 回溯天数
    
    Returns:
        str: 格式化的通胀数据
    """
    try:
        start_date = datetime.strptime(curr_date, "%Y-%m-%d")
        before = start_date - timedelta(days=look_back_days)
        before_str = before.strftime("%Y-%m-%d")
        
        # 通胀指标
        inflation_indicators = {
            "CPI_All_Items": "CPIAUCSL",
            "Core_CPI": "CPILFESL",
            "PCE_Price_Index": "PCEPI",
            "Core_PCE": "PCEPILFE",
            "Producer_Price_Index": "PPIFIS",
            "Import_Price_Index": "IR"
        }
        
        combined_result = f"## Inflation Data from FRED ({before_str} to {curr_date}):\n\n"
        
        for name, series_id in inflation_indicators.items():
            try:
                data = get_fred_series(
                    series_id=series_id,
                    start_date=before_str,
                    end_date=curr_date,
                    frequency="m"  # Monthly data for inflation
                )
                
                if data and "observations" in data:
                    observations = data["observations"]
                    if observations:
                        # 获取最近的有效数据
                        latest_obs = None
                        for obs in reversed(observations):
                            if obs["value"] != ".":
                                latest_obs = obs
                                break
                        
                        if latest_obs:
                            combined_result += f"**{name}**: {latest_obs['value']} (as of {latest_obs['date']})\n\n"
                        else:
                            combined_result += f"**{name}**: No recent data available\n\n"
                    else:
                        combined_result += f"**{name}**: No data available\n\n"
                else:
                    combined_result += f"**{name}**: Failed to fetch data\n\n"
                    
            except Exception as e:
                combined_result += f"**{name}**: Error fetching data - {str(e)}\n\n"
        
        return combined_result
        
    except Exception as e:
        print(f"Error in get_inflation_data: {e}")
        return f"Error fetching inflation data: {str(e)}"


def get_employment_data(
    curr_date: str,
    look_back_days: int = 90
) -> str:
    """
    获取就业相关数据
    
    Args:
        curr_date: 当前日期 (YYYY-MM-DD)
        look_back_days: 回溯天数
    
    Returns:
        str: 格式化的就业数据
    """
    try:
        start_date = datetime.strptime(curr_date, "%Y-%m-%d")
        before = start_date - timedelta(days=look_back_days)
        before_str = before.strftime("%Y-%m-%d")
        
        # 就业指标
        employment_indicators = {
            "Unemployment_Rate": "UNRATE",
            "Nonfarm_Payrolls": "PAYEMS",
            "Labor_Force_Participation": "CIVPART",
            "Average_Hourly_Earnings": "AHETPI",
            "Initial_Jobless_Claims": "ICSA",
            "Continuing_Claims": "CCSA"
        }
        
        combined_result = f"## Employment Data from FRED ({before_str} to {curr_date}):\n\n"
        
        for name, series_id in employment_indicators.items():
            try:
                freq = "w" if "Claims" in name else "m"  # Weekly for claims, monthly for others
                
                data = get_fred_series(
                    series_id=series_id,
                    start_date=before_str,
                    end_date=curr_date,
                    frequency=freq
                )
                
                if data and "observations" in data:
                    observations = data["observations"]
                    if observations:
                        # 获取最近的有效数据
                        latest_obs = None
                        for obs in reversed(observations):
                            if obs["value"] != ".":
                                latest_obs = obs
                                break
                        
                        if latest_obs:
                            combined_result += f"**{name}**: {latest_obs['value']} (as of {latest_obs['date']})\n\n"
                        else:
                            combined_result += f"**{name}**: No recent data available\n\n"
                    else:
                        combined_result += f"**{name}**: No data available\n\n"
                else:
                    combined_result += f"**{name}**: Failed to fetch data\n\n"
                    
            except Exception as e:
                combined_result += f"**{name}**: Error fetching data - {str(e)}\n\n"
        
        return combined_result
        
    except Exception as e:
        print(f"Error in get_employment_data: {e}")
        return f"Error fetching employment data: {str(e)}" 