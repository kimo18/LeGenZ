package main

import (
	"context"
	"database/sql"
	"github.com/heroiclabs/nakama-common/runtime"
	"legenz/internal/records"
)

func InitModule(ctx context.Context, logger runtime.Logger, db *sql.DB, nk runtime.NakamaModule, init runtime.Initializer) error {
	if err := records.Migrate(ctx, db); err != nil {
		return err
	}
	if err := init.RegisterMatch("legenz", func(ctx context.Context, logger runtime.Logger, db *sql.DB, nk runtime.NakamaModule) (runtime.Match, error) {
		return &match{}, nil
	}); err != nil {
		return err
	}
	if err := init.RegisterRpc("hall", hall); err != nil {
		return err
	}
	if err := init.RegisterRpc("party", partyRPC); err != nil {
		return err
	}
	if err := init.RegisterRpc("room", roomRPC); err != nil {
		return err
	}
	if err := init.RegisterRpc("cup", cupRPC); err != nil {
		return err
	}
	logger.Info("LeGenZ authoritative room ready")
	return nil
}
