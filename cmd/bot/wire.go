package main

import (
	"context"

	"whatsupbot/internal/config"
	"whatsupbot/internal/domain"
	whatsappHandler "whatsupbot/internal/infra/delivery/whatsapp"

	"whatsupbot/internal/infra/external/gemini"
	"whatsupbot/internal/infra/external/whatsapp"
	"whatsupbot/internal/infra/service"
	"whatsupbot/internal/infra/storage/sqlite"

	groupRepo "whatsupbot/internal/infra/storage/sqlite/group"
	loginNoticeRepo "whatsupbot/internal/infra/storage/sqlite/loginnotice"
	loginTokenRepo "whatsupbot/internal/infra/storage/sqlite/logintoken"
	mcpTokenRepo "whatsupbot/internal/infra/storage/sqlite/mcptoken"
	settlementRepo "whatsupbot/internal/infra/storage/sqlite/settlement"
	transactionRepo "whatsupbot/internal/infra/storage/sqlite/transaction"
	userRepo "whatsupbot/internal/infra/storage/sqlite/user"
	webSessionRepo "whatsupbot/internal/infra/storage/sqlite/websession"

	groupusecase "whatsupbot/internal/usecase/group"
	integrationusecase "whatsupbot/internal/usecase/integration"
	interpreterusecase "whatsupbot/internal/usecase/interpreter"
	personausecase "whatsupbot/internal/usecase/persona"
	reportusecase "whatsupbot/internal/usecase/report"
	settlementusecase "whatsupbot/internal/usecase/settlement"
	transactionusecase "whatsupbot/internal/usecase/transaction"
	userusecase "whatsupbot/internal/usecase/user"
	websessionusecase "whatsupbot/internal/usecase/websession"

	"whatsupbot/internal/util"

	"google.golang.org/genai"
)

func Build(ctx context.Context, cfg config.Config) (*whatsappHandler.Handler, error) {
	// setup persistence clients
	sqliteClient, err := sqlite.NewClient(ctx, sqlite.Config{
		DBPath: cfg.AppDBPath,
	})
	if err != nil {
		return nil, util.Wrap(err, "init sqlite failed")
	}

	// setup repository
	userRepo := userRepo.NewRepo(sqliteClient.Client())
	transactionRepo := transactionRepo.NewRepo(sqliteClient.Client(), domain.EventSourceWhatsApp)
	groupRepo := groupRepo.NewRepo(sqliteClient.Client())
	settlementRepo := settlementRepo.NewRepo(sqliteClient.Client(), domain.EventSourceWhatsApp)
	mcpTokenRepo := mcpTokenRepo.NewRepo(sqliteClient.Client())
	loginNoticeRepo := loginNoticeRepo.NewRepo(sqliteClient.Client())
	loginTokenRepo := loginTokenRepo.NewRepo(sqliteClient.Client())
	webSessionRepo := webSessionRepo.NewRepo(sqliteClient.Client())

	// setup external clients
	whatsappClient, err := whatsapp.NewClient(ctx, whatsapp.Config{
		StorePath: cfg.WAStorePath,
	})
	if err != nil {
		return nil, util.Wrap(err, "init whatsapp failed")
	}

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

	// setup usecase module
	transactionModule := transactionusecase.NewModule(transactionRepo)

	settlementModule := settlementusecase.NewModule(
		groupRepo,
		settlementRepo,
		transactionRepo,
	)

	groupModule := groupusecase.NewModule(
		groupRepo,
		userRepo,
	)

	userModule := userusecase.NewModule(userRepo)

	reportModule := reportusecase.NewModule(
		transactionRepo,
		userRepo,
	)

	integrationModule := integrationusecase.NewModule(
		mcpTokenRepo,
		userRepo,
		cfg.MCPURL,
	)

	webSessionModule := websessionusecase.NewModule(
		loginTokenRepo,
		webSessionRepo,
		loginNoticeRepo,
		userRepo,
		cfg.WebURL,
	)

	personaModule := personausecase.NewModule()

	// the interpreter is the only user of the AI parser: usecases take typed requests
	interpreter := interpreterusecase.New(geminiClient)

	// setup service
	recordPipeline := service.NewRecordPipeline(
		interpreter,
		transactionModule.RecordUsecase(),
	)

	recordBatcher := service.NewRecordBatcher(
		recordPipeline,
		personaModule.GetPickerUsecase(),
		service.RecordBatcherConfig{
			FlushInterval: cfg.RecordBatchInterval,
			MaxBatchSize:  cfg.RecordBatchMaxSize,
		},
	)

	chatbotService := service.NewChatbot(
		interpreter,
		groupModule.ValidateUsecase(),
		transactionModule.RecordUsecase(),
		transactionModule.AmendUsecase(),
		settlementModule.SplitUsecase(),
		settlementModule.GetBalanceUsecase(),
		settlementModule.RecordUsecase(),
		settlementModule.AmendUsecase(),
		recordBatcher,
		userModule.RegisterUsecase(),
		userModule.ValidateUsecase(),
		userModule.SetPersonaUsecase(),
		reportModule.GetDetailUsecase(),
		reportModule.GetSummarylUsecase(),
		integrationModule.GenerateMCPTokenUsecase(),
		webSessionModule.IssueLoginUsecase(),
		webSessionModule.LogoutAllUsecase(),
		personaModule.GetPickerUsecase(),
	)

	// setup delivery
	handler := whatsappHandler.NewHandler(
		whatsappClient,
		chatbotService,
		service.NewLoginAnnouncer(webSessionModule.AnnounceLoginsUsecase()),
	)

	handler.Register()

	return handler, nil
}
