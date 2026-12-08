package report

import (
	"context"
	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

type GetSummary struct {
	transactionRepo TransactionRepository
	userRepo        UserRepository
}

func NewGetSummary(
	transactionRepo TransactionRepository,
	userRepo UserRepository,
) *GetSummary {
	return &GetSummary{
		transactionRepo: transactionRepo,
		userRepo:        userRepo,
	}
}

type (
	// SummaryRequest asks for the totals of User's transactions in Period, scoped to Group in a group chat.
	SummaryRequest struct {
		User   *domain.User
		Group  *domain.Group
		Period domain.TransactionPeriod
		Type   domain.TransactionType // empty means all transaction types
	}

	SummaryStatus int32

	SummaryResult struct {
		TransactionPeriod domain.TransactionPeriod
		ExpenseInfo       *SummaryInfo
		IncomeInfo        *SummaryInfo
		Transactions      []*domain.Transaction
	}

	SummaryInfo struct {
		Total              int64
		Count              int
		HighestTransaction domain.Transaction
		TotalPerCategories map[domain.Category]int64
	}
)

const (
	defaultGetSummaryLimit  = -1
	defaultGetSummaryOffset = 0
)

func NewSummaryInfo() *SummaryInfo {
	return &SummaryInfo{
		TotalPerCategories: make(map[domain.Category]int64),
	}
}

func (s *SummaryInfo) Add(transaction *domain.Transaction) {
	s.Total += transaction.Amount
	s.Count += 1

	if s.HighestTransaction.Amount < transaction.Amount {
		s.HighestTransaction = *transaction
	}

	s.TotalPerCategories[transaction.Category] += transaction.Amount
}

func (s *SummaryInfo) GetHighestTransaction() domain.Transaction {
	return s.HighestTransaction
}

func (s *SummaryInfo) GetTopTransaction() (domain.Category, int64) {
	var (
		topCategory      domain.Category
		totalTopCategory int64
	)

	for category, total := range s.TotalPerCategories {
		if totalTopCategory < total {
			topCategory = category
			totalTopCategory = total
		}
	}

	return topCategory, totalTopCategory
}

func (uc *GetSummary) Execute(ctx context.Context, req SummaryRequest) (*SummaryResult, error) {
	// validate user
	isValidUser, userID := ValidateUser(ctx, req.User)
	if !isValidUser {
		return nil, util.Wrap(constant.ErrInvalidUser, "invalid user")
	}

	// validate transaction period
	transactionPeriod, err := validatePeriod(req.Period)
	if err != nil {
		return nil, err
	}

	// get transaction
	trarnsactions, _, err := uc.transactionRepo.GetListByPeriod(
		ctx,
		userID,
		groupIDOf(req.Group),
		transactionPeriod.Start,
		transactionPeriod.End,
		req.Type,
		defaultGetSummaryLimit,
		defaultGetSummaryOffset,
	)
	if err != nil {
		return nil, util.WrapStd(constant.ErrInternal, "list transactions failed", err)
	}

	if len(trarnsactions) == 0 {
		return nil, util.Wrap(constant.ErrReportNotFound, "transaction not found")
	}

	// generate summarize
	return sumarize(trarnsactions, *transactionPeriod), nil
}

func sumarize(transactions []*domain.Transaction, transactionPeriod domain.TransactionPeriod) *SummaryResult {
	var (
		calculatedTransaction = make([]*domain.Transaction, 0, len(transactions))
		expenseInfo           = NewSummaryInfo()
		incomeInfo            = NewSummaryInfo()
	)

	for _, transaction := range transactions {
		if transaction == nil {
			continue
		}

		calculatedTransaction = append(calculatedTransaction, transaction)

		switch transaction.Type {
		case domain.Expense:
			expenseInfo.Add(transaction)
		case domain.Income:
			incomeInfo.Add(transaction)
		}
	}

	return &SummaryResult{
		TransactionPeriod: transactionPeriod,
		ExpenseInfo:       expenseInfo,
		IncomeInfo:        incomeInfo,
		Transactions:      calculatedTransaction,
	}
}
