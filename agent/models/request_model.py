from pydantic import BaseModel, Field


class ProfileModel(BaseModel):
    customer_id: str = Field(alias="customerId")
    company_name: str = Field(alias="companyName")
    segment: str
    monthly_revenue: float = Field(alias="monthlyRevenue")
    account_balance: float = Field(alias="accountBalance")
    credit_limit: float = Field(alias="creditLimit")
    risk_level: str = Field(alias="riskLevel")
    city: str
    state: str
    relationship_years: int = Field(alias="relationshipYears")


class TransactionModel(BaseModel):
    id: str
    customer_id: str = Field(alias="customerId")
    date: str
    type: str
    category: str
    amount: float
    description: str


class AgentRequest(BaseModel):
    customer_id: str = Field(alias="customerId")
    profile: ProfileModel
    transactions: list[TransactionModel]
