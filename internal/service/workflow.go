package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"time"

	"oilseed/internal/campaign"
	"oilseed/internal/model"
	"oilseed/internal/solvent"
)

type RuntimeSummary struct {
	Campaigns int `json:"campaigns"`
	ActiveRoutes int `json:"active_routes"`
	EventCampaigns int `json:"event_campaigns"`
	CompletedResults int `json:"completed_results"`
	ExtractorState string `json:"extractor_state"`
	ExtractorValves map[string]bool `json:"extractor_valves"`
	ExtractorWorkerRunning bool `json:"extractor_worker_running"`
	LatestDeviceRevision uint64 `json:"latest_device_revision"`
	PumpAssignments int `json:"pump_assignments"`
	CondenserUsed int64 `json:"condenser_used"`
	CondenserCapacity int64 `json:"condenser_capacity"`
	PendingShutdown []string `json:"pending_shutdown"`
	ShutdownActions int `json:"shutdown_actions"`
	FlakeIntervals int `json:"flake_intervals"`
	CampaignMass int64 `json:"campaign_mass"`
	Lots []string `json:"lots"`
	RecipeNames []string `json:"recipe_names"`
	SeedMass int64 `json:"seed_mass"`
	DefaultRecipeID string `json:"default_recipe_id"`
	JournalRoot string `json:"journal_root"`
	PermitDetectors int `json:"permit_detectors"`
	PermitFailure string `json:"permit_failure"`
	SteamValve string `json:"steam_valve"`
	SteamValveOwner string `json:"steam_valve_owner"`
	SolventDifference int64 `json:"solvent_difference"`
	LatestQuality bool `json:"latest_quality"`
	Metrics MetricsSnapshot `json:"metrics"`
	CheckedAt time.Time `json:"checked_at"`
}

func (a *App) StartCampaign(ctx context.Context, seedLot string, duration time.Duration) (model.Campaign, error) {
	a.Metrics.Request(a.now())
	campaignValue, err := a.Campaigns.Start(ctx, seedLot, duration)
	if err != nil {
		a.Metrics.Failure(a.now())
		return model.Campaign{}, err
	}
	segments := model.CloneSegments(a.defaultSegments)
	for index := range segments {
		segments[index].Owner = campaignValue.ID
	}
	route, err := a.Routes.Register(campaignValue.ID, segments, a.now())
	if err != nil {
		a.Campaigns.Cancel(campaignValue.ID)
		a.Metrics.Failure(a.now())
		return model.Campaign{}, err
	}
	if err := a.SolventLoop.Start(ctx, route); err != nil {
		a.Campaigns.Cancel(campaignValue.ID)
		a.Routes.Close(campaignValue.ID)
		a.Metrics.Failure(a.now())
		return model.Campaign{}, err
	}
	a.Metrics.CampaignStarted(a.now())
	return campaignValue, nil
}

func (a *App) PreviewRoute(campaignID string, keep int, replacements []model.Segment) (model.Route, error) {
	a.Metrics.Request(a.now())
	preview, err := a.Routes.Preview(campaignID, keep, replacements)
	if err != nil {
		a.Metrics.Failure(a.now())
		return model.Route{}, err
	}
	return preview, nil
}

func (a *App) CommitRoutePreview(preview model.Route) (model.Route, error) {
	committed, err := a.Routes.CommitPreview(preview)
	if err != nil {
		a.Metrics.Failure(a.now())
		return model.Route{}, err
	}
	if err := a.SolventRoutes.Release(preview.CampaignID); err != nil {
		return model.Route{}, err
	}
	if err := a.SolventRoutes.Acquire(committed); err != nil {
		return model.Route{}, err
	}
	return committed, nil
}

func (a *App) RunWorkflow(ctx context.Context, campaignID string) (model.Campaign, error) {
	campaignValue, exists := a.Campaigns.Campaign(campaignID)
	if !exists {
		return model.Campaign{}, Missing("campaign_not_found", "campaign not found")
	}
	switch campaignValue.State {
	case model.CampaignDesolventizing:
		result := a.Desolventizer.Start(ctx, campaignID, time.Millisecond)
		if err := <-result; err != nil {
			a.recordWorkflowFailure(campaignID, err)
			return model.Campaign{}, err
		}
		return a.Campaigns.Advance(campaignID, a.now())
	case model.CampaignEvaporating:
		pressure := make(chan bool, 1)
		pressure <- true
		if err := a.Retry.WaitForStable(ctx, pressure, time.Millisecond, 3); err != nil {
			a.recordWorkflowFailure(campaignID, err)
			return model.Campaign{}, err
		}
		if err := a.Evaporator.Run(ctx, campaignID, []string{"evaporator-1", "evaporator-2", "stripper"}); err != nil {
			a.recordWorkflowFailure(campaignID, err)
			return model.Campaign{}, err
		}
		released, err := a.Campaigns.Advance(campaignID, a.now())
		if err != nil {
			return model.Campaign{}, err
		}
		activeRoute, hasRoute := a.Routes.Active(campaignID)
		a.SolventLoop.Stop(campaignID)
		a.Routes.Close(campaignID)
		if hasRoute {
			a.RouteTracker.Reset(activeRoute.ID)
		}
		a.ExtractorController.Reset(a.now())
		return released, nil
	case model.CampaignRefining:
		sample, err := a.Refinery.Run(ctx, campaignValue, a.defaultRecipeID, []byte("500,800,4\n"))
		if err != nil {
			a.recordWorkflowFailure(campaignID, err)
			return model.Campaign{}, err
		}
		decision := a.Release.Decide(campaignValue, sample, a.now())
		if !decision.Approved {
			err := errors.New(decision.Reason)
			a.recordWorkflowFailure(campaignID, err)
			return model.Campaign{}, err
		}
		return a.Campaigns.Advance(campaignID, a.now())
	default:
		return model.Campaign{}, Invalid("campaign_state", fmt.Sprintf("campaign cannot advance from %s", campaignValue.State))
	}
}

func (a *App) recordWorkflowFailure(campaignID string, cause error) {
	a.Metrics.Failure(a.now())
	a.Campaigns.Fail(campaignID, cause, a.now())
	a.Incidents.Raise(campaignID, "workflow-failed", cause.Error(), a.now())
}

func (a *App) Summary() RuntimeSummary {
	used, capacity := a.Condenser.Capacity()
	attempts, activeTimers := a.Retry.Metrics()
	a.Metrics.Timers(attempts, activeTimers, a.now())
	extractorSnapshot := a.ExtractorController.Snapshot()
	feedValve, drainValve, agitator := a.ExtractorController.ValveStatus()
	campaigns := a.Campaigns.Campaigns()
	intervals := 0
	var campaignMass int64
	workerRunning := false
	latestDeviceRevision := uint64(0)
	latestQuality := false
	var solventDifference int64
	for _, value := range campaigns {
		intervals += len(a.FlakeBook.ForCampaign(value.ID))
		campaignMass += a.FlakePlanner.CampaignMass(value.ID)
		workerRunning = workerRunning || a.ExtractorWorker.Running(value.ID)
		if snapshot, exists := a.DeviceJournal.Latest(value.ID); exists && snapshot.Revision > latestDeviceRevision {
			latestDeviceRevision = snapshot.Revision
		}
		if _, exists := a.Quality.Latest(value.ID); exists {
			latestQuality = true
		}
		solventDifference += a.SolventReconciler.Difference(value.ID, a.FlakePlanner.CampaignMass(value.ID))
	}
	_, permitFailure, permitDetectors := a.Permit.Status()
	steamValve, steamOwner, _ := a.SteamValve.Status()
	return RuntimeSummary{
		Campaigns: len(campaigns),
		ActiveRoutes: len(a.Routes.Campaigns()),
		EventCampaigns: len(a.EventIndex.CampaignIDs()),
		CompletedResults: a.CampaignResults.Count(),
		ExtractorState: string(extractorSnapshot.State),
		ExtractorValves: map[string]bool{"feed": feedValve, "drain": drainValve, "agitator": agitator},
		ExtractorWorkerRunning: workerRunning,
		LatestDeviceRevision: latestDeviceRevision,
		PumpAssignments: len(a.SolventPump.Statuses()),
		CondenserUsed: used,
		CondenserCapacity: capacity,
		PendingShutdown: a.Shutdown.Pending(),
		ShutdownActions: len(a.Shutdown.Actions()),
		FlakeIntervals: intervals,
		CampaignMass: campaignMass,
		Lots: a.FlakeRegistry.Names(),
		RecipeNames: recipeNames(a.Recipes),
		SeedMass: stageMass(a.FlakeRegistry),
		DefaultRecipeID: a.DefaultRecipeID(),
		JournalRoot: a.Store.Root(),
		PermitDetectors: permitDetectors,
		PermitFailure: permitFailure,
		SteamValve: steamValve,
		SteamValveOwner: steamOwner,
		SolventDifference: solventDifference,
		LatestQuality: latestQuality,
		Metrics: a.Metrics.Snapshot(),
		CheckedAt: a.now(),
	}
}

func (a *App) Result(id string) (campaign.Result, bool) {
	return a.Campaigns.Result(id)
}

func (a *App) RecordFlow(frame model.FlowFrame) error {
	payload, err := solvent.EncodeFrame(frame)
	if err != nil {
		return err
	}
	count, err := a.FlowStream.Consume(bytes.NewReader(payload))
	if err != nil {
		return err
	}
	if count != 1 {
		return errors.New("flow stream did not consume exactly one frame")
	}
	return nil
}
