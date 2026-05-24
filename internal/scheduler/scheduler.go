package scheduler

import (
	"context"
	"encoding/json"
	"log"
	"math"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/robfig/cron/v3"

	"zakaria-tajer/rulex-market-analytics/internal/db"
	"zakaria-tajer/rulex-market-analytics/internal/options/types"
	"zakaria-tajer/rulex-market-analytics/internal/repository"
	tradeSvc "zakaria-tajer/rulex-market-analytics/internal/services/trade"
	"zakaria-tajer/rulex-market-analytics/middleware"
	"zakaria-tajer/rulex-market-analytics/utils"
)

const (
	// All specs evaluated in America/New_York. Mon–Fri only (DOW 1-5).
	cronOpen        = "0 30 9 * * 1-5" // 9:30 AM — record open vs MHP/WHP
	cronCheck1      = "0 30 10 * * 1-5" // 10:30 AM — first reclaim check
	cronCheck2      = "0 0 12 * * 1-5"  // 12:00 PM — second reclaim check
	cronFinalize    = "0 0 16 * * 1-5"  // 4:00 PM  — final check + mark unresolved
	cronWeeklyStats = "0 15 16 * * 5"   // 4:15 PM Friday — weekly stats snapshot
)

// targets maps config_symbol → continuous-contract quote symbol for spot polling.
var targets = map[string]string{
	"ES": "ES*0",
	"NQ": "NQ*0",
}

type Scheduler struct {
	cron        *cron.Cron
	auth        *middleware.AuthMiddleware
	snapSvc     *tradeSvc.SnapshotService
	sessionRepo *repository.SessionOpenRepository
	weeklyRepo  *repository.WeeklyOpenStatsRepository
	instrRepo   *repository.InstrumentConfigRepository
}

func New(pool *pgxpool.Pool, auth *middleware.AuthMiddleware, snapSvc *tradeSvc.SnapshotService) *Scheduler {
	nyLoc, err := time.LoadLocation("America/New_York")
	if err != nil {
		log.Printf("[scheduler] cannot load America/New_York: %v — using UTC", err)
		nyLoc = time.UTC
	}

	c := cron.New(
		cron.WithSeconds(),
		cron.WithLocation(nyLoc),
		cron.WithChain(
			cron.Recover(cron.DefaultLogger),
			cron.SkipIfStillRunning(cron.DefaultLogger),
		),
	)

	s := &Scheduler{
		cron:        c,
		auth:        auth,
		snapSvc:     snapSvc,
		sessionRepo: repository.NewSessionOpenRepository(pool),
		weeklyRepo:  repository.NewWeeklyOpenStatsRepository(pool),
		instrRepo:   repository.NewInstrumentConfigRepository(pool),
	}

	s.add(cronOpen, "open-context", s.recordOpenContext)
	s.add(cronCheck1, "reclaim-1030", s.checkReclaim)
	s.add(cronCheck2, "reclaim-1200", s.checkReclaim)
	s.add(cronFinalize, "finalize", s.finalize)
	s.add(cronWeeklyStats, "weekly-stats", s.generateWeeklyStats)

	return s
}

func (s *Scheduler) Start() { s.cron.Start() }

func (s *Scheduler) Stop() context.Context { return s.cron.Stop() }

// ── jobs ─────────────────────────────────────────────────────────────────────

// recordOpenContext runs at 9:30 AM ET.
// Polls spot price for each target, reads MHP/WHP from the latest snapshot,
// and inserts one session_open_context row per symbol (idempotent).
func (s *Scheduler) recordOpenContext(ctx context.Context) error {
	instruments, err := s.instrRepo.List(ctx)
	if err != nil {
		return err
	}

	for configSym, quoteSym := range targets {
		instr := findByConfigSymbol(instruments, configSym)
		if instr == nil {
			log.Printf("[scheduler/open] no instrument config for %s", configSym)
			continue
		}

		snap, err := s.snapSvc.GetLatestSnapshotBySymbol(ctx, instr.ConfigSymbol)
		if err != nil {
			log.Printf("[scheduler/open] no snapshot for %s: %v", configSym, err)
			continue
		}

		var gex types.GEXResult
		if err := json.Unmarshal(snap.RawJson, &gex); err != nil {
			log.Printf("[scheduler/open] cannot parse snapshot for %s: %v", configSym, err)
			continue
		}

		spot, err := pollSpot(s.auth, quoteSym)
		if err != nil || spot == 0 {
			log.Printf("[scheduler/open] spot poll failed for %s: %v", configSym, err)
			continue
		}

		mhp := float64(gex.Gamma.MHP.Strike)
		whp := float64(gex.Gamma.WHP.Strike)

		rec, err := s.sessionRepo.Insert(ctx, repository.InsertSessionOpenParams{
			Symbol:       instr.Symbol,
			ConfigSymbol: instr.ConfigSymbol,
			SessionDate:  todayDate(),
			OpenPrice:    spot,
			SnapshotID:   snap.ID,
			MHPStrike:    mhp,
			OpenVsMHP:    side(spot, mhp),
			MHPDistPts:   spot - mhp,
			WHPStrike:    whp,
			OpenVsWHP:    side(spot, whp),
			WHPDistPts:   spot - whp,
		})
		if err != nil {
			log.Printf("[scheduler/open] insert failed for %s: %v", configSym, err)
			continue
		}

		log.Printf("[scheduler/open] %s spot=%.2f mhp=%.2f(%s) whp=%.2f(%s)",
			configSym, spot, mhp, rec.OpenVsMhp, whp, rec.OpenVsWhp)
	}
	return nil
}

// checkReclaim runs at 10:30 AM and 12:00 PM ET.
// Polls spot and updates crossed flags when price has crossed back through a level.
func (s *Scheduler) checkReclaim(ctx context.Context) error {
	instruments, err := s.instrRepo.List(ctx)
	if err != nil {
		return err
	}

	for configSym, quoteSym := range targets {
		instr := findByConfigSymbol(instruments, configSym)
		if instr == nil {
			continue
		}

		rec, err := s.sessionRepo.GetToday(ctx, instr.Symbol)
		if err != nil {
			continue // no record yet for today
		}
		if rec.MhpCrossed.Valid && rec.WhpCrossed.Valid {
			continue // already fully resolved
		}

		spot, err := pollSpot(s.auth, quoteSym)
		if err != nil || spot == 0 {
			log.Printf("[scheduler/reclaim] spot poll failed for %s: %v", configSym, err)
			continue
		}

		mins := int32(minutesSince930())
		p := repository.UpdateCrossedParams{ID: rec.ID}

		if !rec.MhpCrossed.Valid {
			mhp := numericToFloat(rec.MhpStrike)
			if crossed(rec.OpenVsMhp, spot, mhp) {
				v := true
				p.MHPCrossed = &v
				p.MHPCrossedMinutes = &mins
				log.Printf("[scheduler/reclaim] %s MHP crossed back spot=%.2f mhp=%.2f +%dmin", configSym, spot, mhp, mins)
			}
		}

		if !rec.WhpCrossed.Valid {
			whp := numericToFloat(rec.WhpStrike)
			if crossed(rec.OpenVsWhp, spot, whp) {
				v := true
				p.WHPCrossed = &v
				p.WHPCrossedMinutes = &mins
				log.Printf("[scheduler/reclaim] %s WHP crossed back spot=%.2f whp=%.2f +%dmin", configSym, spot, whp, mins)
			}
		}

		if p.MHPCrossed != nil || p.WHPCrossed != nil {
			if _, err := s.sessionRepo.UpdateCrossed(ctx, p); err != nil {
				log.Printf("[scheduler/reclaim] update failed for %s: %v", configSym, err)
			}
		}
	}
	return nil
}

// generateWeeklyStats runs at 4:15 PM ET on Fridays.
// Aggregates the current week's session_open_context rows for each target
// and upserts one weekly_open_stats row per symbol.
func (s *Scheduler) generateWeeklyStats(ctx context.Context) error {
	instruments, err := s.instrRepo.List(ctx)
	if err != nil {
		return err
	}

	for configSym := range targets {
		instr := findByConfigSymbol(instruments, configSym)
		if instr == nil {
			log.Printf("[scheduler/weekly] no instrument config for %s", configSym)
			continue
		}

		stat, err := s.weeklyRepo.Upsert(ctx, instr.Symbol)
		if err != nil {
			log.Printf("[scheduler/weekly] upsert failed for %s: %v", configSym, err)
			continue
		}

		log.Printf(
			"[scheduler/weekly] %s week=%s sessions=%d mhp_above=%d mhp_below=%d mhp_crossed=%d whp_above=%d whp_below=%d whp_crossed=%d",
			configSym,
			stat.WeekStart.Time.Format("2006-01-02"),
			stat.TotalSessions,
			stat.MhpOpenedAbove, stat.MhpOpenedBelow, stat.MhpCrossedCount,
			stat.WhpOpenedAbove, stat.WhpOpenedBelow, stat.WhpCrossedCount,
		)
	}
	return nil
}

// finalize runs at 4:00 PM ET.
// Does one last reclaim check then marks any still-NULL crossed columns as false.
func (s *Scheduler) finalize(ctx context.Context) error {
	if err := s.checkReclaim(ctx); err != nil {
		log.Printf("[scheduler/finalize] reclaim check error: %v", err)
	}

	instruments, err := s.instrRepo.List(ctx)
	if err != nil {
		return err
	}

	for configSym := range targets {
		instr := findByConfigSymbol(instruments, configSym)
		if instr == nil {
			continue
		}
		if err := s.sessionRepo.Finalize(ctx, instr.Symbol); err != nil {
			log.Printf("[scheduler/finalize] %s: %v", configSym, err)
		} else {
			log.Printf("[scheduler/finalize] %s done", configSym)
		}
	}
	return nil
}

// ── helpers ───────────────────────────────────────────────────────────────────

func (s *Scheduler) add(spec, name string, fn func(context.Context) error) {
	_, err := s.cron.AddFunc(spec, func() {
		start := time.Now()
		log.Printf("[scheduler] start job=%s", name)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		if err := fn(ctx); err != nil {
			log.Printf("[scheduler] fail job=%s dur=%s err=%v", name, time.Since(start), err)
			return
		}
		log.Printf("[scheduler] done job=%s dur=%s", name, time.Since(start))
	})
	if err != nil {
		log.Printf("[scheduler] invalid spec job=%s %q: %v", name, spec, err)
	}
}

func findByConfigSymbol(instruments []db.InstrumentConfig, configSym string) *db.InstrumentConfig {
	for i := range instruments {
		if instruments[i].ConfigSymbol == configSym {
			return &instruments[i]
		}
	}
	return nil
}

func pollSpot(auth *middleware.AuthMiddleware, quoteSym string) (float64, error) {
	ch := utils.PollSpotPrice(auth.GetCredentials, auth.Refresh, quoteSym, 5*time.Second)
	select {
	case price := <-ch:
		return price, nil
	case <-time.After(30 * time.Second):
		return 0, nil
	}
}

// side returns 'above', 'below', or 'at' (±0.25pt tolerance).
func side(spot, level float64) string {
	const tol = 0.25
	diff := spot - level
	if math.Abs(diff) <= tol {
		return "at"
	}
	if diff > 0 {
		return "above"
	}
	return "below"
}

// crossed returns true when spot has moved back through the level from its opening side.
func crossed(openSide string, spot, level float64) bool {
	switch openSide {
	case "above":
		return spot < level
	case "below":
		return spot > level
	}
	return false
}

func minutesSince930() int {
	ny, _ := time.LoadLocation("America/New_York")
	now := time.Now().In(ny)
	open930 := time.Date(now.Year(), now.Month(), now.Day(), 9, 30, 0, 0, ny)
	d := now.Sub(open930)
	if d < 0 {
		return 0
	}
	return int(d.Minutes())
}

func todayDate() pgtype.Date {
	ny, _ := time.LoadLocation("America/New_York")
	now := time.Now().In(ny)
	return pgtype.Date{
		Time:  time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC),
		Valid: true,
	}
}

func numericToFloat(n pgtype.Numeric) float64 {
	if !n.Valid {
		return 0
	}
	f, err := n.Float64Value()
	if err != nil {
		return 0
	}
	return f.Float64
}
