package app

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/lilinzezzzzzz/codex-account-desk/internal/config"
	"github.com/lilinzezzzzzz/codex-account-desk/internal/entity"
	"github.com/lilinzezzzzzz/codex-account-desk/internal/infra/codexruntime"
	"github.com/lilinzezzzzzz/codex-account-desk/internal/infra/credentials"
	"github.com/lilinzezzzzzz/codex-account-desk/internal/infra/provider/codex"
	"github.com/lilinzezzzzzz/codex-account-desk/internal/infra/provider/fake"
	"github.com/lilinzezzzzzz/codex-account-desk/internal/provider"
)

func registerProviders(ctx context.Context, providerRegistry *provider.Registry, cfg config.Config, runtimeResolver *codexruntime.Resolver) (*codex.Provider, error) {
	if strings.EqualFold(cfg.ProviderMode, "fake") {
		if err := providerRegistry.Register(ctx, newDefaultFakeProvider()); err != nil {
			return nil, fmt.Errorf("register fake provider: %w", err)
		}
		return nil, nil
	}

	runtime, err := runtimeResolver.Resolve(ctx)
	if err != nil {
		// 本地凭据管理不依赖 runtime；保留 provider，运行命令时再尝试发现。
		slog.WarnContext(ctx, "codex runtime unavailable", "error", err)
	}

	credentialStore, err := credentials.NewStore(credentials.Config{
		RootDir:        cfg.CredentialsDir,
		ActiveCodexDir: cfg.CodexHome,
	})
	if err != nil {
		return nil, fmt.Errorf("create credentials store: %w", err)
	}
	codexProvider, err := codex.New(codex.Config{
		Bin:         runtime.Path,
		Credentials: credentialStore,
		ResolveBin: func(ctx context.Context) (string, error) {
			rt, err := runtimeResolver.Resolve(ctx)
			if err != nil {
				return "", err
			}
			return rt.Path, nil
		},
	})
	if err != nil {
		return nil, fmt.Errorf("create codex provider: %w", err)
	}
	if err := providerRegistry.Register(ctx, codexProvider); err != nil {
		return nil, fmt.Errorf("register codex provider: %w", err)
	}
	return codexProvider, nil
}

func newDefaultFakeProvider() provider.Provider {
	usedPercent := 12.5
	account := entity.Account{
		ProviderID: "codex",
		AccountID:  "fake-codex-account",
		StorageID:  entity.StorageIDForAccount("codex", "fake-codex-account"),
		Label:      "Fake Codex Account",
		Email:      stringPtr("fake@example.local"),
		PlanType:   stringPtr("fake"),
	}
	return fake.New(fake.Config{
		ID:          "codex",
		DisplayName: "OpenAI Codex",
		Accounts: []fake.AccountState{{
			Account: account,
			Usage: entity.UsageSnapshot{
				Status:      entity.UsageStatusReady,
				UsedPercent: &usedPercent,
				RefreshedAt: time.Now().UTC().UnixMilli(),
			},
		}},
	})
}

func stringPtr(value string) *string {
	return &value
}
