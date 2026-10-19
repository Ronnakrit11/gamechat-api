package finance

import "time"

type Transaction struct {
	ID              string    `json:"id"`
	TenantID        string    `json:"tenantId"`
	Type            string    `json:"type"` // "income" or "expense"
	CategoryID      string    `json:"categoryId"`
	CategoryName    string    `json:"categoryName,omitempty"`
	CategoryColor   string    `json:"categoryColor,omitempty"`
	BankAccountID   string    `json:"bankAccountId"`
	BankName        string    `json:"bankName,omitempty"`
	ReferenceType   string    `json:"referenceType"` // "document", "spa_billing", "treatment", "manual"
	ReferenceID     string    `json:"referenceId"`
	Description     string    `json:"description"`
	Amount          float64   `json:"amount"`
	TransactionDate string    `json:"transactionDate"`
	PaymentMethod   string    `json:"paymentMethod"`
	ReceiptNumber   string    `json:"receiptNumber"`
	Notes           string    `json:"notes"`
	CreatedBy       string    `json:"createdBy"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

type Summary struct {
	TotalIncome  float64         `json:"totalIncome"`
	TotalExpense float64         `json:"totalExpense"`
	NetProfit    float64         `json:"netProfit"`
	ByCategory   []CategoryTotal `json:"byCategory"`
	ByMonth      []MonthlyTotal  `json:"byMonth"`
}

type CategoryTotal struct {
	CategoryID   string  `json:"categoryId"`
	CategoryName string  `json:"categoryName"`
	Color        string  `json:"color"`
	Type         string  `json:"type"`
	Total        float64 `json:"total"`
}

type MonthlyTotal struct {
	Month   string  `json:"month"`
	Income  float64 `json:"income"`
	Expense float64 `json:"expense"`
	Net     float64 `json:"net"`
}

type DashboardStats struct {
	TodayIncome        float64        `json:"todayIncome"`
	TodayExpense       float64        `json:"todayExpense"`
	MonthIncome        float64        `json:"monthIncome"`
	MonthExpense       float64        `json:"monthExpense"`
	MonthNet           float64        `json:"monthNet"`
	YearIncome         float64        `json:"yearIncome"`
	YearExpense        float64        `json:"yearExpense"`
	YearNet            float64        `json:"yearNet"`
	RecentTransactions []*Transaction `json:"recentTransactions"`
	MonthlyTrend       []MonthlyTotal `json:"monthlyTrend"`

	// This month's money, broken down so the dashboard explains the totals
	IncomeBySource    []LabelTotal `json:"incomeBySource"`
	IncomeByMethod    []LabelTotal `json:"incomeByMethod"`
	ExpenseByCategory []LabelTotal `json:"expenseByCategory"`
	// Doctor fees earned but not yet paid out (a liability, not yet an expense)
	PendingDoctorFee float64 `json:"pendingDoctorFee"`
}

type LabelTotal struct {
	Label string  `json:"label"`
	Total float64 `json:"total"`
}
