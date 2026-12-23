package main

import (
	"context"

	"whatsupbot/internal/config"
	"whatsupbot/internal/domain"
	webHandler "whatsupbot/internal/infra/delivery/web"
	"whatsupbot/internal/infra/service"
	"whatsupbot/internal/infra/storage/sqlite"

	eventRepo "whatsupbot/internal/infra/storage/sqlite/event"
	groupRepo "whatsupbot/internal/infra/storage/sqlite/group"
	loginTokenRepo "whatsupbot/internal/infra/storage/sqlite/logintoken"
	settlementRepo "whatsupbot/internal/infra/storage/sqlite/settlement"
	transactionRepo "whatsupbot/internal/infra/storage/sqlite/transaction"
	userRepo "whatsupbot/internal/infra/storage/sqlite/user"
	webSessionRepo "whatsupbot/internal/infra/storage/sqlite/websession"

	groupusecase "whatsupbot/internal/usecase/group"
	settlementusecase "whatsupbot/internal/usecase/settlement"
	spaceusecase "whatsupbot/internal/usecase/space"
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

	// setup repository
	userRepo := userRepo.NewRepo(sqliteClient.Client())
	groupRepo := groupRepo.NewRepo(sqliteClient.Client())
	eventRepo := eventRepo.NewRepo(sqliteClient.Client())
	settlementRepo := settlementRepo.NewRepo(sqliteClient.Client(), domain.EventSourceWeb)
	transactionRepo := transactionRepo.NewRepo(sqliteClient.Client(), domain.EventSourceWeb)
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

	spaceModule := spaceusecase.NewModule(
		eventRepo,
		groupRepo,
		settlementRepo,
		transactionRepo,
		settlementModule.GetBalanceUsecase(),
	)

	webSessionModule := websessionusecase.NewModule(
		loginTokenRepo,
		webSessionRepo,
		userRepo,
		cfg.URL,
	)

	// setup service
	webService := service.NewWeb(
		webSessionModule.FindLoginUsecase(),
		webSessionModule.LoginUsecase(),
		webSessionModule.AuthenticateUsecase(),
		webSessionModule.LogoutUsecase(),
		groupModule.OpenUsecase(),
		spaceModule.GetEntriesUsecase(),
		spaceModule.GetBalanceUsecase(),
		spaceModule.GetHistoryUsecase(),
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
