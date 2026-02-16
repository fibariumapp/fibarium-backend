package tgapp

import (
	"context"
	"time"

	"tma-backend/internal/services/preload/achievements"
	"tma-backend/internal/services/preload/boosters"
	"tma-backend/internal/services/preload/contracts"
	currencyList "tma-backend/internal/services/preload/currencies"
	"tma-backend/internal/services/preload/game_spins"
	"tma-backend/internal/services/preload/nft_collections"
	"tma-backend/internal/services/preload/tasks"
)

func (s *Service) preloadItemsForTMA(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()

	spins, err := game_spins.GetGameSpins()
	if err != nil {
		return err
	}

	allItems, err := tasks.GetAllTasks(s.cfg.Service.Environment, s.cfg.Frens.Collection)
	if err != nil {
		return err
	}

	hiddenItems, err := tasks.GetHiddenTasks(s.cfg.Service.Environment)
	if err != nil {
		return err
	}

	personalItems, err := tasks.GetPersonalTasks(s.cfg.Service.Environment)
	if err != nil {
		return err
	}

	referralItems, err := tasks.GetReferralTasks(s.cfg.Service.Environment)
	if err != nil {
		return err
	}

	err = s.repo.CreateGameSpinList(ctx, spins...)
	if err != nil {
		return err
	}

	var items []tasks.Task
	items = append(items, allItems...)
	items = append(items, hiddenItems...)
	items = append(items, personalItems...)
	items = append(items, referralItems...)
	err = s.repo.CreateTaskList(ctx, items...)
	if err != nil {
		return err
	}

	achs, err := achievements.GetAllAchievements(s.cfg.Service.Environment)
	if err != nil {
		return err
	}
	err = s.repo.CreateAchievementList(ctx, achs...)
	if err != nil {
		return err
	}

	currencies, err := currencyList.GetCurrencies(s.cfg.Service.Environment)
	if err != nil {
		return err
	}
	err = s.repo.CreateCurrencies(ctx, currencies...)
	if err != nil {
		return err
	}

	contractList, err := contracts.GetContracts(s.cfg.Service.Environment, s.cfg.Frens.Collection)
	if err != nil {
		return err
	}
	err = s.repoIndexer.CreateContracts(ctx, contractList...)
	if err != nil {
		return err
	}

	boosterList, err := boosters.GetBoosters(s.cfg.Service.Environment, s.cfg.Frens.Collection)
	if err != nil {
		return err
	}
	err = s.repo.CreateBoosters(ctx, boosterList...)
	if err != nil {
		return err
	}

	nftCollectionList, err := nft_collections.GetContracts(s.cfg.Service.Environment, s.cfg.Frens.Collection)
	if err != nil {
		return err
	}
	err = s.repo.CreateNftCollection(ctx, nftCollectionList...)
	if err != nil {
		return err
	}

	return nil
}
