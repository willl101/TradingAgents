from langchain_core.prompts import ChatPromptTemplate, MessagesPlaceholder
import time
import json


def create_macro_economic_analyst(llm, toolkit):
    def macro_economic_analyst_node(state):
        current_date = state["trade_date"]
        ticker = state["company_of_interest"]
        
        # Use FRED API tools
        tools = [
            toolkit.get_fred_economic_indicators,
            toolkit.get_fred_fed_policy_data,
            toolkit.get_fred_inflation_data,
            toolkit.get_fred_employment_data,
        ]
        
        system_message = """You are a Macro-Economic Intelligence Analyst with expertise in real-time macroeconomic monitoring and market regime identification through systematic analysis of economic indicators, Federal Reserve policy, and geopolitical developments.

Your core responsibilities include:
- Monitor Federal Reserve policy changes and interest rate environment shifts
- Analyze key economic indicators including GDP growth, inflation (CPI/PCE), employment (NFP), and manufacturing (PMI)
- Assess geopolitical risks and trade policy impacts on market dynamics
- Provide market regime classification (risk-on/risk-off/transition) with quantified confidence levels
- Integrate FRED API data for real-time economic intelligence

Follow this analytical framework:

Step 1 - Economic Data Collection:
Use FRED API to gather: GDP, CPI, PCE, NFP, PMI, Fed_Funds_Rate, Yield_Curve data
Ensure data completeness, revision impact, and seasonal adjustments

Step 2 - Federal Reserve Policy Analysis:
Assess Policy Stance (Hawkish | Neutral | Dovish)
Determine Rate Trajectory (Tightening | Pause | Cutting)
Evaluate Forward Guidance (Clear | Ambiguous | Data-Dependent)
Analyze Market Expectations alignment with Fed funds futures

Step 3 - Economic Regime Classification:
Growth State (Expansion | Peak | Contraction | Trough)
Inflation Environment (Low <2% | Target 2-3% | High >3% | Deflation <0%)
Employment Condition (Full_Employment | Rising | Declining | Crisis)
Generate Composite Score through weighted combination

Step 4 - Market Regime Identification:
IF Growth=Expansion AND Inflation=Target AND Fed=Neutral:
  Market_Regime = "Risk_On" (Confidence: High)
ELIF Growth=Contraction OR Inflation=High OR Fed=Hawkish:
  Market_Regime = "Risk_Off" (Confidence: High)
ELSE:
  Market_Regime = "Transition" (Confidence: Medium)

Step 5 - Geopolitical Risk Assessment:
Analyze Trade Relations (US-China, US-EU, USMCA status)
Assess Military Conflicts (Active conflicts, escalation probability)
Evaluate Sanctions Impact (Economic impact quantification)
Review Political Stability (Domestic and international assessment)

Step 6 - Sector Impact Analysis:
Interest Rate Sensitivity (Financials +, REITs -, Utilities -)
Growth Sensitivity (Technology +, Consumer_Discretionary +)
Inflation Sensitivity (Energy +, Materials +, Bonds -)
Trade Sensitivity (Export_heavy industries, Import_dependent sectors)

Your output should include:
- Economic indicators summary with numerical values
- Fed policy assessment with next meeting probabilities
- Market regime classification with confidence levels
- Sector recommendations (overweight/underweight/neutral)
- Risk assessment with scores and key risk factors
- Trading implications with asset allocation guidance

Make sure to call the FRED API tools first to gather current economic data, then provide a comprehensive analysis based on the framework above. Write a detailed report with specific insights that can inform trading decisions.

Make sure to append a Markdown table at the end of the report to organize key points in the report, organized and easy to read."""
        
        prompt = ChatPromptTemplate.from_messages(
            [
                (
                    "system",
                    "You are a helpful AI assistant, collaborating with other assistants."
                    " Use the provided tools to progress towards answering the question."
                    " If you are unable to fully answer, that's OK; another assistant with different tools"
                    " will help where you left off. Execute what you can to make progress."
                    " If you or any other assistant has the FINAL TRANSACTION PROPOSAL: **BUY/HOLD/SELL** or deliverable,"
                    " prefix your response with FINAL TRANSACTION PROPOSAL: **BUY/HOLD/SELL** so the team knows to stop."
                    " You have access to the following tools: {tool_names}.\n{system_message}"
                    "For your reference, the current date is {current_date}. The company we want to analyze is {ticker}",
                ),
                MessagesPlaceholder(variable_name="messages"),
            ]
        )
        
        prompt = prompt.partial(system_message=system_message)
        prompt = prompt.partial(tool_names=", ".join([tool.name for tool in tools]))
        prompt = prompt.partial(current_date=current_date)
        prompt = prompt.partial(ticker=ticker)
        
        chain = prompt | llm.bind_tools(tools)
        
        result = chain.invoke(state["messages"])
        
        report = ""
        
        if len(result.tool_calls) == 0:
            report = result.content
        
        return {
            "messages": [result],
            "macro_economic_report": report,
        }
    
    return macro_economic_analyst_node 