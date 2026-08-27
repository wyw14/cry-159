package service

import (
	"errors"
	"path/filepath"
	"time"

	"oilseed/internal/campaign"
	"oilseed/internal/condenser"
	"oilseed/internal/desolventizer"
	"oilseed/internal/evaporator"
	"oilseed/internal/extractor"
	"oilseed/internal/flake"
	"oilseed/internal/interlock"
	"oilseed/internal/journal"
	"oilseed/internal/miscella"
	"oilseed/internal/model"
	"oilseed/internal/quality"
	"oilseed/internal/refinery"
	"oilseed/internal/solvent"
)

type App struct {
	now func() time.Time
	defaultSegments []model.Segment
	defaultRecipeID string
	Store *journal.Store
	EventIndex *journal.EventIndex
	EventRecorder *journal.Recorder
	FlakeBook *flake.IntervalBook
	FlakeRegistry *flake.Registry
	FlakePlanner *flake.Planner
	ExtractorState *extractor.StateMachine
	ExtractorController *extractor.Controller
	ExtractorWorker *extractor.Worker
	DeviceJournal *campaign.DeviceJournal
	Routes *miscella.Router
	RouteTracker *miscella.RouteTracker
	FlowStream *solvent.FlowStream
	SolventRoutes *solvent.RouteBook
	SolventPump *solvent.Pump
	SolventLoop *solvent.Loop
	SolventReconciler *solvent.Reconciler
	Permit *interlock.Permit
	DewPoints *interlock.DewPointRegistry
	Shutdown *interlock.ShutdownPlan
	Admission *condenser.Admission
	Condenser *condenser.Controller
	Retry *condenser.RetryLoop
	StageRegistry *evaporator.StageRegistry
	Evaporator *evaporator.Plant
	SteamValve *solvent.Valve
	DesolventizerSequence *desolventizer.Sequence
	Desolventizer *desolventizer.Schedule
	Quality *quality.Analyzer
	Release *quality.ReleaseGate
	RecipeValidator *refinery.Validator
	Recipes *refinery.RecipeBook
	Refinery *refinery.Process
	CampaignRepository *campaign.Repository
	CampaignResults *campaign.Results
	CampaignRecovery *campaign.Recovery
	Campaigns *campaign.Coordinator
	Metrics *Metrics
	Incidents *IncidentBook
}

func NewApp(dataRoot string) (*App, error) {
	if dataRoot == "" {
		return nil, errors.New("data root is required")
	}
	now := func() time.Time { return time.Now().UTC() }
	store, err := journal.NewStore(filepath.Join(dataRoot, "journal"))
	if err != nil {
		return nil, err
	}
	eventIndex := journal.NewEventIndex()
	recorder, err := journal.NewRecorder(store, eventIndex, now)
	if err != nil {
		return nil, err
	}
	if err := recorder.Replay(); err != nil {
		return nil, err
	}
	flakeBook := flake.NewIntervalBook()
	flakeRegistry := flake.NewRegistry()
	flakePlanner, err := flake.NewPlanner(flakeBook, flakeRegistry)
	if err != nil {
		return nil, err
	}
	extractorState, err := extractor.NewStateMachine("extractor-A", now())
	if err != nil {
		return nil, err
	}
	extractorController, err := extractor.NewController(extractorState)
	if err != nil {
		return nil, err
	}
	solventPump, err := solvent.NewPump("solvent-main")
	if err != nil {
		return nil, err
	}
	extractorWorker, err := extractor.NewWorker(extractorController, solventPump, now)
	if err != nil {
		return nil, err
	}
	deviceJournal := campaign.NewDeviceJournal()
	if err := extractorState.AddListener(deviceJournal.Listener(extractorState)); err != nil {
		return nil, err
	}
	routes := miscella.NewRouter()
	routeTracker, err := miscella.NewRouteTracker(2)
	if err != nil {
		return nil, err
	}
	flowStream, err := solvent.NewFlowStream(routeTracker)
	if err != nil {
		return nil, err
	}
	solventRoutes := solvent.NewRouteBook()
	solventLoop, err := solvent.NewLoop(solventRoutes, solventPump)
	if err != nil {
		return nil, err
	}
	solventReconciler, err := solvent.NewReconciler(solventLoop)
	if err != nil {
		return nil, err
	}
	detector := interlock.NewSolventDetector("LEL-A", 500, func() (int, error) { return 40, nil })
	permit, err := interlock.NewPermit(detector)
	if err != nil {
		return nil, err
	}
	if err := permit.Add(interlock.NewSolventDetector("LEL-B", 500, func() (int, error) { return 35, nil })); err != nil {
		return nil, err
	}
	dewPoints := interlock.NewDewPointRegistry()
	shutdown, err := interlock.NewShutdownPlan("steam-valve", "miscella-pump", "condenser-fan")
	if err != nil {
		return nil, err
	}
	admission, err := condenser.NewAdmission(8)
	if err != nil {
		return nil, err
	}
	condenserController, err := condenser.NewController(admission, dewPoints, recorder, now)
	if err != nil {
		return nil, err
	}
	retry := condenser.NewRetryLoop()
	stageRegistry := evaporator.NewStageRegistry()
	evaporatorPlant, err := evaporator.NewPlant(stageRegistry, evaporator.NewCoordinator(), condenserController, shutdown, recorder)
	if err != nil {
		return nil, err
	}
	steamValve, err := solvent.NewValve("desolventizer-steam")
	if err != nil {
		return nil, err
	}
	desolventizerSequence, err := desolventizer.NewSequence(steamValve, permit, recorder, now)
	if err != nil {
		return nil, err
	}
	desolventizerSchedule, err := desolventizer.NewSchedule(desolventizerSequence)
	if err != nil {
		return nil, err
	}
	analyzer, err := quality.NewAnalyzer(recorder, now)
	if err != nil {
		return nil, err
	}
	release, err := quality.NewReleaseGate(700, 1500, 8)
	if err != nil {
		return nil, err
	}
	recipeValidator, err := refinery.NewValidator(5000, 4000)
	if err != nil {
		return nil, err
	}
	recipes, err := refinery.NewRecipeBook(recipeValidator)
	if err != nil {
		return nil, err
	}
	refineryProcess, err := refinery.NewProcess(recipes, analyzer, recorder, now)
	if err != nil {
		return nil, err
	}
	campaignRepository, err := campaign.NewRepository(store)
	if err != nil {
		return nil, err
	}
	campaignResults := campaign.NewResults()
	starter, err := campaign.NewStarter(campaignRepository, flakePlanner, extractorWorker, recorder, campaignResults, now)
	if err != nil {
		return nil, err
	}
	campaignRecovery, err := campaign.NewRecovery(campaignRepository, solventReconciler)
	if err != nil {
		return nil, err
	}
	campaignCoordinator, err := campaign.NewCoordinator(starter, campaignRepository, campaignResults, campaignRecovery)
	if err != nil {
		return nil, err
	}
	app := &App{
		now: now,
		Store: store,
		EventIndex: eventIndex,
		EventRecorder: recorder,
		FlakeBook: flakeBook,
		FlakeRegistry: flakeRegistry,
		FlakePlanner: flakePlanner,
		ExtractorState: extractorState,
		ExtractorController: extractorController,
		ExtractorWorker: extractorWorker,
		DeviceJournal: deviceJournal,
		Routes: routes,
		RouteTracker: routeTracker,
		FlowStream: flowStream,
		SolventRoutes: solventRoutes,
		SolventPump: solventPump,
		SolventLoop: solventLoop,
		SolventReconciler: solventReconciler,
		Permit: permit,
		DewPoints: dewPoints,
		Shutdown: shutdown,
		Admission: admission,
		Condenser: condenserController,
		Retry: retry,
		StageRegistry: stageRegistry,
		Evaporator: evaporatorPlant,
		SteamValve: steamValve,
		DesolventizerSequence: desolventizerSequence,
		Desolventizer: desolventizerSchedule,
		Quality: analyzer,
		Release: release,
		RecipeValidator: recipeValidator,
		Recipes: recipes,
		Refinery: refineryProcess,
		CampaignRepository: campaignRepository,
		CampaignResults: campaignResults,
		CampaignRecovery: campaignRecovery,
		Campaigns: campaignCoordinator,
		Metrics: NewMetrics(now()),
		Incidents: NewIncidentBook(),
	}
	if err := app.bootstrap(); err != nil {
		return nil, err
	}
	return app, nil
}

func (a *App) Now() time.Time {
	return a.now()
}

func (a *App) DefaultRecipeID() string {
	return a.defaultRecipeID
}
