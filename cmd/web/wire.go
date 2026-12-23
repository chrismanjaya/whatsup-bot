package main

import (
	"context"

	"whatsupbot/internal/config"
	webHandler "whatsupbot/internal/infra/delivery/web"
	"whatsupbot/internal/infra/service"
	"whatsupbot/internal/infra/storage/sqlite"

	groupRepo "whatsupbot/internal/infra/storage/sqlite/group"
	loginTokenRepo "whatsupbot/internal/infra/storage/sqlite/logintoken"
	userRepo "whatsupbot/internal/infra/storage/sqlite/user"
	webSessionRepo "whatsupbot/internal/infra/storage/sqlite/websession"

	groupusecase "whatsupbot/internal/usecase/group"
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
	loginTokenRepo := loginTokenRepo.NewRepo(sqliteClient.Client())
	webSessionRepo := webSessionRepo.NewRepo(sqliteClient.Client())

	// setup usecase module
	groupModule := groupusecase.NewModule(
		groupRepo,
		userRepo,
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
