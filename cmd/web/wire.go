package main

import (
	"context"

	"google.golang.org/genai"

	"whatsupbot/internal/config"
	"whatsupbot/internal/domain"
	webHandler "whatsupbot/internal/infra/delivery/web"
	"whatsupbot/internal/infra/external/gemini"
	"whatsupbot/internal/infra/service"
	"whatsupbot/internal/infra/storage/sqlite"

	eventRepo "whatsupbot/internal/infra/storage/sqlite/event"
	groupRepo "whatsupbot/internal/infra/storage/sqlite/group"
	loginNoticeRepo "whatsupbot/internal/infra/storage/sqlite/loginnotice"
	loginTokenRepo "whatsupbot/internal/infra/storage/sqlite/logintoken"
	settlementRepo "whatsupbot/internal/infra/storage/sqlite/settlement"
	transactionRepo "whatsupbot/internal/infra/storage/sqlite/transaction"
	userRepo "whatsupbot/internal/infra/storage/sqlite/user"
	webSessionRepo "whatsupbot/internal/infra/storage/sqlite/websession"

	categoryusecase "whatsupbot/internal/usecase/category"
	groupusecase "whatsupbot/internal/usecase/group"
	interpreterusecase "whatsupbot/internal/usecase/interpreter"
	settlementusecase "whatsupbot/internal/usecase/settlement"
	spaceusecase "whatsupbot/internal/usecase/space"
	transactionusecase "whatsupbot/internal/usecase/transaction"
	websessionusecase "whatsupbot/internal/usecase/websession"

	"whatsupbot/internal/util"
)

func Build(ctx context.Context, cfg config.WebConfig) (*webHandler.Handler, error) {
	// setup persistence clients
	sqliteClient, err := sqlite.NewClient(ctx, sqlite.Config{
		DBPath: cfg.AppDBPath,
	})
	if err != nil {
		return nil, util.Wrap(err, "init sqlite failed")
	}

	// setup interpreter: the website works without it
	var interpreter categoryusecase.Interpreter
	if cfg.GeminiAPIKey != "" {
		geminiClient, err := gemini.NewClient(ctx, gemini.Config{
			ClientConfig: &genai.ClientConfig{
				APIKey:  cfg.GeminiAPIKey,
				Backend: genai.BackendGeminiAPI,
			},
			Model: cfg.GeminiModel,
		})
		if err != nil {
			return nil, util.Wrap(err, "init gemini failed")
		}
		interpreter = interpreterusecase.New(geminiClient)
	}

	// setup repository
	userRepo := userRepo.NewRepo(sqliteClient.Client())
	groupRepo := groupRepo.NewRepo(sqliteClient.Client())
	eventRepo := eventRepo.NewRepo(sqliteClient.Client())
	settlementRepo := settlementRepo.NewRepo(sqliteClient.Client(), domain.EventSourceWeb)
	transactionRepo := transactionRepo.NewRepo(sqliteClient.Client(), domain.EventSourceWeb)
	loginNoticeRepo := loginNoticeRepo.NewRepo(sqliteClient.Client())
	loginTokenRepo := loginTokenRepo.NewRepo(sqliteClient.Client())
	webSessionRepo := webSessionRepo.NewRepo(sqliteClient.Client())

	// setup usecase module
	groupModule := groupusecase.NewModule(
		groupRepo,
		userRepo,
	)

	settlementModule := settlementusecase.NewModule(
		groupRepo,
		settlementRepo,
		transactionRepo,
	)

	categoryModule := categoryusecase.NewModule(
		transactionRepo,
		interpreter,
	)

	transactionModule := transactionusecase.NewModule(
		transactionRepo,
	)

	spaceModule := spaceusecase.NewModule(
		eventRepo,
		groupRepo,
		settlementRepo,
		transactionRepo,
		settlementModule.GetBalanceUsecase(),
		categoryModule.SuggestUsecase(),
		transactionModule.RecordUsecase(),
		transactionModule.AmendUsecase(),
		settlementModule.RecordUsecase(),
		settlementModule.AmendUsecase(),
	)

	webSessionModule := websessionusecase.NewModule(
		loginTokenRepo,
		webSessionRepo,
		loginNoticeRepo,
		userRepo,
		cfg.URL,
	)

	// setup service
	webService := service.NewWeb(
		webSessionModule.FindLoginUsecase(),
		webSessionModule.LoginUsecase(),
		webSessionModule.AuthenticateUsecase(),
		webSessionModule.LogoutUsecase(),
		webSessionModule.ListDevicesUsecase(),
		webSessionModule.LogoutDeviceUsecase(),
		groupModule.OpenUsecase(),
		spaceModule.GetEntriesUsecase(),
		spaceModule.GetBalanceUsecase(),
		spaceModule.GetHistoryUsecase(),
		spaceModule.FindExpenseUsecase(),
		spaceModule.AddExpenseUsecase(),
		spaceModule.UpdateExpenseUsecase(),
		spaceModule.DeleteExpenseUsecase(),
		spaceModule.FindSettlementUsecase(),
		spaceModule.AddSettlementUsecase(),
		spaceModule.UpdateSettlementUsecase(),
		spaceModule.DeleteSettlementUsecase(),
	)

	// setup delivery
	handler := webHandler.NewHandler(
		webHandler.Config{
			Addr:     cfg.Addr,
			IsSecure: cfg.IsSecure,
		},
		webService,
	)

	return handler, nil
}
