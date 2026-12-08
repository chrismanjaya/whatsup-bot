package report

import (
	"context"
	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

type GetDetail struct {
	transactionRepo TransactionRepository
	userRepo        UserRepository
}

func NewGetDetail(
	transactionRepo TransactionRepository,
	userRepo UserRepository,
) *GetDetail {
	return &GetDetail{
		transactionRepo: transactionRepo,
		userRepo:        userRepo,
	}
}

type (
	// DetailRequest asks for one page of User's transactions in Period, scoped to Group in a group chat.
	DetailRequest struct {
		User   *domain.User
		Group  *domain.Group
		Period domain.TransactionPeriod
		Page   int // 1-based; below 1 means the first page
	}

	DetailResult struct {
		Transactions []*domain.Transaction
		Page         DetailPage
	}

	DetailPage struct {
		TotalPage   int
		CurrentPage int
		Period      domain.TransactionPeriod
		Start       int
		End         int
		TotalCount  int
	}
)

const (
	// DetailPageSize is how many transactions one page of the list shows.
	DetailPageSize = 10
)

func (uc *GetDetail) Execute(ctx context.Context, req DetailRequest) (*DetailResult, error) {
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

	page := max(req.Page, 1)
	offset := (page - 1) * DetailPageSize

	// get list of transactions
	transactions, totalCount, err := uc.transactionRepo.GetListByPeriod(
		ctx,
		userID,
		groupIDOf(req.Group),
		transactionPeriod.Start,
		transactionPeriod.End,
		"", // all transaction types
		DetailPageSize,
		offset,
	)
	if err != nil {
		return nil, util.WrapStd(constant.ErrInternal, "get transaction period failed", err)
	}

	if len(transactions) == 0 {
		return nil, util.Wrap(constant.ErrReportNotFound, "transaction not found")
	}

	return detailed(transactions, transactionPeriod, totalCount, offset), nil
}

func detailed(transactions []*domain.Transaction, transactionPeriod *domain.TransactionPeriod, totalCount, offset int) *DetailResult {
	var (
		totalPage   int
		currentPage int
		start       int
		end         int
	)

	if totalCount > 0 {
		totalPage = totalCount / DetailPageSize
		if totalCount%DetailPageSize > 0 {
			totalPage += 1
		}
	}

	currentPage = offset/DetailPageSize + 1
	start = offset + 1
	end = start + len(transactions) - 1

	return &DetailResult{
		Transactions: transactions,
		Page: DetailPage{
			TotalPage:   totalPage,
			CurrentPage: currentPage,
			Period: domain.TransactionPeriod{
				Start: transactionPeriod.Start,
				End:   transactionPeriod.End,
			},
			Start:      start,
			End:        end,
			TotalCount: totalCount,
		},
	}
}
