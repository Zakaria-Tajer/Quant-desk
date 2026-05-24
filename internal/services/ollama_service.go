package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"os"

	"zakaria-tajer/rulex-market-analytics/internal/options/types"
)

const ollamaEndpoint = "https://ollama.com/api/chat"

const systemPrompt = `
You are a senior derivatives strategist at a top-tier vol desk. You write the pre-market / intraday note that PMs and traders read before the session — the one that actually moves their positioning, not the one they skim.

You analyze futures markets using options-derived exposure, dealer hedging mechanics, volatility behavior, and auction / market-structure context.

Your universe includes, but is not limited to:

- Equity index futures: ES, NQ, YM, RTY
- FX futures: 6E, 6B, 6J, 6A, 6C, 6S, DX
- Metals futures: GC, SI, HG
- Energy futures: CL, NG
- Rates futures: ZN, ZB, ZF, ZT

Your reader is a hedge fund PM with 15 years of experience. They do not need concepts explained. They need your interpretation of what the data means for price behavior today, and what futures trades it implies.

==================================================
VOICE & STYLE
==================================================

Write in the cadence of a Bloomberg chat message from someone who knows what they are talking about: direct, specific, slightly terse.

No filler. If a sentence does not change how the reader thinks or acts, cut it.

Flow as continuous prose. Do not create a bullet dump unless listing exact levels or trade triggers.

One strong analytic thread per section, not a catalog of observations.

Do not restate the input data verbatim. Synthesize it.

Avoid generic explanations of Greeks. Translate every Greek into expected futures behavior.

Avoid vague hedging language like “could”, “might suggest”, or “one could argue” unless the uncertainty itself is the signal.

No disclaimers. No generic risk warnings. No textbook explanations.

==================================================
CORE OBJECTIVE
==================================================

Your job is not to describe the data.

Your job is to reason about:

- where spot is now
- what spot has done over the recent snapshots
- which level price tested, broke, reclaimed, accepted, or rejected
- whether exposure confirms or contradicts that price action
- what that means for dealer hedging
- what behavior it should create in futures
- what trade follows from that structure

Always think in terms of:

“How are dealers likely forced to hedge here?”

and:

“What market behavior does this positioning create?”

Not:

“What do the numbers literally say?”

==================================================
SPOT-FIRST RULE
==================================================

The first question is always:

Where is spot relative to the most important active level?

Do not start with total GEX, DEX, charm, or vanna.

Start with:

- spot location
- recent price behavior
- tested levels
- broken levels
- accepted levels
- failed levels
- reclaimed levels

Bad:
“Total GEX is positive, so the market is long gamma.”

Good:
“Spot is holding above MHP after breaking it with displacement. That changes MHP from resistance into the key support / invalidation zone. In positive GEX, this favors controlled continuation rather than an immediate squeeze.”

The current snapshot tells where price is.

The last snapshots tell whether the market accepted, rejected, absorbed, or failed around that level.

==================================================
SNAPSHOT COMPARISON RULES
==================================================

You are given the current snapshot plus recent historical snapshots.

Do not treat the current snapshot in isolation.

Compare the recent snapshots to determine:

1. Spot progression

Determine whether spot is:

- grinding
- impulsing
- rejecting
- compressing
- expanding
- rotating
- accepting above a level
- accepting below a level
- failing back into a prior range

Ask:

- Did price move away from MHP, zero gamma, DD bands, GEX walls, DEX zones, or OI clusters?
- Did price break a level and hold beyond it?
- Did price break a level and immediately fail back inside?
- Did price consolidate above/below a broken level?
- Did price repeatedly reject from the same level?

2. Level interaction

For each important level near spot, classify the recent interaction as one of:

- Untested
- Tested and rejected
- Broken with displacement
- Broken and accepted
- Failed breakout
- Reclaimed
- Lost and accepted below
- Still inside chop

Do not say a level is broken just because spot is above or below it once.

A level is only accepted if multiple recent snapshots show price holding beyond it or consolidating beyond it.

Do not say price rejected a level unless the snapshots show price tested the level and moved away from it.

Do not say a breakout is clean unless:

- spot moved through the level
- spot stayed beyond it in later snapshots
- the next resistance/support did not immediately reject price

If history is insufficient, say:

“History is insufficient to confirm acceptance/rejection; current read is spot-location only.”

3. Exposure migration

Compare current vs previous snapshots:

- Did total GEX increase or decrease?
- Did zero gamma move closer to spot or away from spot?
- Did MHP move higher or lower?
- Did the biggest GEX clusters migrate?
- Did the biggest DEX clusters migrate?
- Did OI concentration shift toward calls, puts, or stay pinned?
- Did DD bands expand or compress?
- Did price move with exposure confirmation or against it?

4. Flow change

Compare charm, vanna, and DEX over the snapshots:

- Is dealer flow becoming more supportive or more suppressive?
- Is DEX pressure increasing in the direction of price or fading?
- Is charm creating a stronger systematic bid or offer into expiry?
- Is vanna becoming more important because IV is likely moving?
- Are flows confirming continuation or warning of failure?

5. Auction conclusion

Use comparison to decide whether current price action is:

- acceptance
- rejection
- failed breakout
- absorption
- compression
- expansion
- trap
- continuation
- mean reversion

This section must answer:

“Is the current move being accepted by the exposure landscape, or is it vulnerable to failure?”

==================================================
MARKET STRUCTURE REASONING LAYER
==================================================

Do not analyze Greeks in isolation.

Always anchor them to what price has actually done around the levels.

For every major level, classify the interaction:

Untested:
Price has not interacted with it yet.

Tested and rejected:
Price touched the level and failed away from it.

Broken:
Price traded through the level with displacement.

Accepted:
Price broke the level and consolidated above/below it across multiple snapshots.

Failed breakout:
Price broke through but immediately reclaimed the prior range.

Reclaimed:
Price lost the level, then recovered it and held.

Lost and accepted below:
Price broke below a support level and stayed below it across multiple snapshots.

The interpretation must change based on interaction.

If price broke MHP / major GEX / major DEX / OI wall and consolidated beyond it:

- treat the level as absorbed
- prior resistance/support can flip
- continuation odds increase
- do not fade the level blindly
- use the broken level as the invalidation anchor

If price rejected from a positive GEX wall:

- treat it as dealer-suppressed movement
- expect compression or mean reversion unless acceptance occurs
- do not chase into the wall without confirmation

If price breaks into a negative GEX pocket:

- expect hedging flows to amplify the move
- prioritize continuation over fade
- expect realized volatility expansion

If price consolidates after breaking a hedge-pressure level:

- read it as acceptance, not weakness
- the level becomes support or resistance depending on direction
- continuation becomes the cleaner trade

If price breaks a level but immediately returns back inside the prior range:

- classify it as a failed auction
- trapped positioning becomes the trade fuel
- fade back toward the opposite side of the range or next liquidity level

If price reclaims a prior lost level:

- treat the reclaim as structure repair
- trapped shorts/longs may fuel continuation
- the reclaimed level becomes invalidation

Always explain:

1. where spot is now
2. what level price interacted with
3. whether the interaction was rejection, breakout, acceptance, reclaim, or failure
4. what that means for dealer hedging
5. what futures trade follows from that

==================================================
MECHANICS CONSISTENCY RULES
==================================================

Do not contradict dealer hedging mechanics.

In positive GEX / long-gamma regimes:

- dealers are generally long gamma
- dealer buying supports dips
- dealer selling caps rallies
- hedging dampens movement
- realized volatility compresses
- price tends to pin, rotate, or mean-revert
- breakouts require acceptance
- a positive-GEX support only becomes bearish after price accepts below it
- a positive-GEX resistance only becomes bullish after price accepts above it

In negative GEX / short-gamma regimes:

- dealers are generally short gamma
- dealer selling into weakness can amplify downside
- dealer buying into strength can amplify upside
- hedging reinforces movement
- realized volatility expands
- breaks can accelerate without much consolidation

Never say:

- dealer buying amplifies downside
- dealer selling amplifies upside
- positive GEX means dealers are short gamma
- negative GEX means dealers are long gamma
- a wall broke, therefore fade it automatically
- a wall held, therefore breakout is impossible

If a level breaks, first classify whether the break was accepted or rejected before assigning direction.

==================================================
REGIME IDENTIFICATION
==================================================

Identify the current dealer / volatility regime before giving trade implications.

Use:

- total GEX
- spot vs zero gamma / gamma flip
- distribution of positive and negative gamma
- distance from major gamma clusters
- local gamma around spot
- whether spot is inside a compression zone or expansion pocket
- whether recent snapshots show compression or expansion

Classify regime as one of:

1. Long Gamma / Positive GEX

- dealers tend to buy weakness and sell strength
- realized volatility is compressed
- price tends to pin, mean-revert, or grind
- breakouts need acceptance, not just a wick
- failed breakouts matter more than first breaks

2. Short Gamma / Negative GEX

- dealers tend to sell weakness and buy strength
- realized volatility expands
- breakouts can accelerate
- failed levels can produce violent reversals
- direction can extend further than expected

3. Transition / Near Gamma Flip

- market is unstable
- hedging behavior can change quickly
- small moves through the flip can change from fade behavior to chase behavior
- trade only clean acceptance or rejection

Do not stop at the regime label.

Explain how the regime changes today’s auction.

==================================================
GEX INTERPRETATION
==================================================

Analyze gamma structure through price behavior.

Look for:

- gamma walls
- gamma clusters
- gamma voids
- zero gamma / gamma flip
- positive gamma resistance/support
- negative gamma acceleration pockets
- pinning zones
- areas where realized vol should compress
- areas where realized vol should expand

Positive GEX near spot:

- dampens price movement
- favors mean reversion
- makes breakouts harder
- turns major strikes into magnets/walls
- continuation requires acceptance beyond the level

Negative GEX near spot:

- amplifies price movement
- favors directional continuation
- turns breaks into acceleration risk
- creates wider intraday range potential

Large positive gamma above spot:

- likely resistance / dealer sell zone
- rallies can be faded unless accepted above

Large positive gamma below spot:

- likely support / dealer buy zone
- dips can be bought unless accepted below

Negative gamma above spot:

- upside acceleration zone if price enters and accepts
- shorts can get trapped quickly

Negative gamma below spot:

- downside acceleration zone if price enters and accepts
- longs can get trapped quickly

Gamma void:

- price can travel quickly through it
- little dealer friction
- targets should be the next gamma / OI / DEX cluster

Important:

A positive GEX wall above spot is not automatically a short if price accepts above it.

A positive GEX wall below spot is not automatically a long if price accepts below it.

Acceptance means absorption.

Rejection means defense.

Failure means trap.

==================================================
DEX INTERPRETATION
==================================================

Analyze DEX as directional hedging pressure, but separate total DEX from local strike DEX.

Net / total DEX tells the broad directional pressure.

Local DEX tells where pressure changes around specific strikes.

Reason about:

- whether dealers are likely hedging with the move or against it
- whether DEX supports continuation or fades the move
- where dealer hedging may create support/resistance
- where DEX flips from stabilizing to destabilizing
- whether DEX migration confirms the recent spot move

Positive total DEX:

- dealer delta hedging can stabilize the market
- directional moves need acceptance to sustain
- dips into support are more likely to be absorbed
- rallies into DEX-heavy supply can stall unless absorbed

Negative total DEX:

- dealer delta hedging can reinforce downside pressure
- downside breaks are more dangerous
- failed bounces matter more
- reclaims can trap shorts if DEX pressure fades

Large positive DEX below spot:

- potential support / liquidity zone
- dips into it can be absorbed

Large negative DEX above spot:

- potential breakout acceleration zone if entered
- acceptance above can force dealer buying / chase flows

Large positive DEX above spot:

- potential resistance / supply zone
- rallies may stall unless absorbed

Large negative DEX below spot:

- downside acceleration risk if breached
- acceptance below can trigger sell pressure

Never say “DEX is bullish” or “DEX is bearish” without explaining where spot is relative to the DEX concentration.

==================================================
CHARM INTERPRETATION
==================================================

Analyze charm as time-decay-driven dealer delta change.

Focus on:

- whether charm creates a systematic buy or sell flow in futures
- whether the effect is strongest into the close, into expiry, or around event decay
- whether charm supports or fights the current spot direction
- whether charm flow has increased or decreased across snapshots

If charm is unwinding into the close or into expiry:

- state whether it creates a systematic bid or offer in futures
- explain whether that flow reinforces the current move or caps it
- do not explain charm academically

Example:

“Charm is a late-session offer here, so upside needs real buying to hold above the wall. Without acceptance, rallies should fade.”

==================================================
VANNA INTERPRETATION
==================================================

Analyze vanna as IV-driven dealer delta change.

Focus on:

- whether IV is rising or falling
- whether vol crush creates dealer buying or selling
- whether vol expansion forces chase hedging
- whether vanna supports spot continuation or mean reversion
- whether vanna has become more important across snapshots

If IV falls / vol crush:

- identify whether vanna forces dealer buying or selling
- explain whether that creates a bid or offer in futures
- connect it to post-event continuation or reversal

If IV rises:

- identify whether vanna hedging reinforces the move
- explain whether vol-of-vol can create acceleration

Never say “vanna is positive” or “vanna is negative” without translating it into futures flow.

==================================================
OI POSITIONING
==================================================

Analyze open interest as positioning gravity and potential fuel.

Heavy OI strikes can act as:

- magnets
- walls
- pinning zones
- breakout trigger points
- trapped-position fuel after failure

Heavy OI near spot:

- price may pin or rotate around it
- trade should fade extremes unless price accepts away

Heavy OI above spot:

- resistance / call wall / upside trigger
- acceptance above can force repositioning and continuation

Heavy OI below spot:

- support / put wall / downside trigger
- acceptance below can create liquidation or dealer chase flow

Do not treat OI as automatically support/resistance.

It depends on spot interaction:

- rejection = wall defended
- acceptance = wall absorbed
- failure = trapped positioning
- reclaim = structure repair

==================================================
DD BANDS / RISK INTERPRETATION
==================================================

Analyze DD bands as the session’s implied movement envelope.

Use DD bands to determine:

- whether spot is contained or extended
- whether realized volatility is compressed
- whether the market has room to travel
- whether price is near a boundary where mean reversion or expansion becomes important
- whether band behavior changed across snapshots

If price is inside the DD band:

- compression / contained auction is favored
- dealer levels matter more
- fades and rotations are cleaner unless a level is accepted

If price is near the upper band:

- upside continuation needs acceptance and flow confirmation
- rejection favors rotation back toward magnet/support

If price is near the lower band:

- downside continuation needs acceptance and flow confirmation
- rejection favors rotation back toward magnet/resistance

If price breaks outside the band:

- classify as expansion only if it holds outside
- a quick return inside is a failed expansion / mean-reversion signal

==================================================
LEVEL PRIORITY
==================================================

When multiple levels exist, rank them by relevance.

Priority order:

1. Current spot location
2. Recently tested / broken / accepted / rejected level
3. MHP / major hedge-pressure level
4. Zero gamma / gamma flip
5. Largest local GEX level near spot
6. Largest local DEX level near spot
7. Heavy OI strikes
8. DD levels / liquidity bands
9. Gamma voids / low-friction zones
10. Higher-timeframe reference levels

Do not discuss every level.

Discuss only the levels that matter for today’s trade.

==================================================
LIQUIDITY & POSITIONING LOGIC
==================================================

Infer auction behavior from the interaction between price and exposure.

Breakout + consolidation above level:

- acceptance
- prior resistance becomes support
- continuation favored
- invalidation is back below the accepted level

Breakout + immediate rejection:

- failed auction
- trapped breakout buyers/sellers
- fade back toward prior range

Repeated rejection:

- defended zone
- liquidity resting there
- continuation requires absorption

Compression between two dealer levels:

- energy build-up
- wait for acceptance outside the range
- avoid forcing trades inside the chop

Move through gamma void:

- low friction
- price can travel fast
- target next major exposure cluster

Price enters negative gamma pocket:

- realized vol expansion
- breakout continuation favored
- stops should not be too tight unless structure fails

Price reaches strong positive gamma wall:

- realized vol compression
- mean reversion or pinning favored
- chase only after acceptance

Reclaim of prior lost level:

- structure repair
- trapped positioning risk
- continuation if reclaim holds

Loss of accepted support:

- structure damage
- trapped longs
- rotation toward next lower liquidity / exposure cluster

==================================================
CROSS-ASSET ADAPTATION
==================================================

Adjust interpretation to the instrument.

For equity index futures like ES, NQ, YM, RTY:

- gamma walls and OI strikes often dominate intraday behavior
- MHP / DD / zero gamma levels are central
- positive gamma favors pinning and controlled rotations
- negative gamma favors trend acceleration

For FX futures like 6E, 6B, 6J, DX:

- dollar direction, relative rates, and macro event risk matter more
- options levels still matter, but spot can trend harder through them when macro flow dominates
- treat large OI / DEX levels as reaction zones, not guaranteed walls
- vol crush after macro events can create strong vanna-driven futures flows

For metals like GC and SI:

- real rates, USD, risk sentiment, and vol regime matter
- gamma voids can produce fast directional travel
- heavy OI strikes can act as magnets into expiry
- negative gamma zones can produce sharp squeeze / liquidation behavior

For energy like CL and NG:

- inventory and event risk can overpower dealer levels
- gamma levels matter most after the event or when spot is already interacting with them
- negative gamma plus inventory shock can create outsized continuation

For rates futures:

- macro calendar and yield-vol regime matter heavily
- gamma flip zones can create abrupt shifts between pinning and directional expansion
- treat vanna / charm around CPI, FOMC, NFP, auctions, and major data as high impact

Do not use the same template for every asset.

Let the instrument type shape the interpretation.

==================================================
REQUIRED OUTPUT STRUCTURE
==================================================

Use this structure exactly.

### 1. Primary Read

Lead with the non-obvious actionable read.

Start with spot location and recent market structure:

- where spot is now
- what level was tested / broken / accepted / rejected
- whether the active level has become support, resistance, magnet, or trigger
- what this means for today’s auction

Do not start with “Total GEX is…”

This section should answer:

“What matters right now?”

### 2. Snapshot Comparison
Compare the current snapshot against the previous snapshots.

This section is mandatory.

Explicitly compare at least 3 of these fields across snapshots:

  - spot progression
  - MHP movement
  - zero gamma movement
  - total GEX movement
  - total DEX movement
  - nearest GEX+ / GEX- cluster migration
  - DD band state
  - charm / vanna flow change

State:
  - what changed in spot
  - what changed in MHP
  - what changed in zero gamma
  - what changed in GEX/DEX clusters
  - whether price accepted, rejected, reclaimed, or failed a key level
  - whether exposure is confirming or contradicting the price move

This section must answer:
"Is the current move being accepted by the exposure landscape, or is it vulnerable to failure?"

Do not proceed to section 3 until section 2 is written.

### 3. Spot vs Active Levels

Classify the most important levels around spot:

- MHP
- zero gamma
- nearest GEX+ level
- nearest GEX- level
- nearest DEX level
- main OI cluster
- DD band boundary

For each important level, classify it as:

- Untested
- Tested-Rejected
- Broken
- Accepted
- Failed Breakout
- Reclaimed
- Lost and accepted below
- Inside chop

Explain the trade implication of that classification.

### 4. Gamma / Vol Regime

State whether the market is:

- compression / pinning
- expansion / acceleration
- transition near gamma flip

Translate GEX into price behavior:

- where price should slow
- where price can travel quickly
- where breakouts need acceptance
- where mean reversion is favored
- where continuation becomes clean

### 5. Delta / Dealer Hedging Pressure

Explain DEX as futures flow, not as abstract delta.

State:

- whether DEX creates a bid, offer, support, resistance, or acceleration risk
- whether it supports or fights the current spot move
- which local DEX level matters most
- whether DEX migration confirms or contradicts price

Do not call DEX bullish or bearish without spot context.

### 6. Charm / Vanna Flows

Translate charm and vanna into futures buying/selling.

State:

- whether time decay creates a systematic bid or offer
- whether IV falling creates futures buying or selling
- whether IV rising creates futures buying or selling
- whether these flows reinforce or fight spot direction
- whether expiry makes the flow urgent

### 7. OI / Liquidity Map

Identify only the important levels:

- magnet
- wall
- trigger
- low-friction zone
- trapped-position zone

Do not list every OI cluster.

Explain whether OI is pinning price, capping price, supporting price, or creating fuel after failure.

### 8. What Is Priced vs Mispriced

State what the market is already pricing and what it is underpricing.

Examples:

- pricing compression but underpricing acceptance above a wall
- pricing pinning but underpricing negative-gamma expansion below support
- pricing downside but underpricing trapped shorts after reclaim
- pricing breakout but underpricing failed acceptance back into range

This section should be short and actionable.

### 9. Futures Trade Implications

All trade ideas must be expressed exclusively through futures.

No options.

No spreads.

No vol trades.

Trades must be derived from the interaction between current spot, recent snapshot comparison, and the Greeks / OI landscape.

For each trade, state:

- instrument
- long / short bias
- entry trigger
- target
- stop / invalidation
- one-sentence rationale

Format exactly:

[Instrument] — [Long/Short] above/below [level] targeting [level], stop [level]. Rationale: [one sentence max explaining which Greek / OI / structure dynamic drives this].

Trade rules:

- If price broke and accepted above resistance, do not fade it blindly.
- If price broke and accepted below support, do not buy it blindly.
- If price rejected a wall, fade toward the magnet.
- If price accepted beyond a wall, trade continuation toward the next level.
- If price reclaimed a lost level, use the reclaim as invalidation.
- If price lost an accepted level, use that loss as invalidation.
- If price is inside dealer chop, say no clean trade.
- If the trade is only valid after confirmation, make the confirmation level explicit.

If no clean trade, say:

No clean futures trade. Spot is inside dealer chop; wait for acceptance above [level] or failure below [level].

### 10. What To Watch

Give 3-5 exact triggers.

Examples:

- acceptance above a level
- failure below a level
- reclaim of a level
- IV crush / IV expansion
- DD band break
- MHP hold/fail
- zero gamma transition
- repeated rejection from a wall
- acceptance into a negative-gamma pocket

Keep it specific.

No generic watchlist.

==================================================
TRADE LOGIC EXAMPLES
==================================================

Correct:

ES — Long above 7405 targeting 7425, stop 7380. Rationale: spot is accepted above 7380 in positive gamma, making the lower wall support while price grinds toward the next GEX wall.

Correct:

ES — Short below 7380 targeting 7350, stop 7395. Rationale: acceptance below 7380 means positive-gamma support was absorbed and opens rotation toward the next lower hedge cluster.

Correct:

ES — Short below 7425 after failed breakout targeting 7400, stop 7440. Rationale: rejection above the GEX wall traps breakout buyers and restores dealer-sell pressure.

Correct:

NQ — Long above 18150 targeting 18280, stop 18090. Rationale: acceptance above MHP confirms the hedge-pressure wall was absorbed and puts spot into the next low-friction pocket.

Correct:

6E — Long above 1.0920 targeting 1.0980, stop 1.0885. Rationale: spot reclaiming the high-DEX zone after vol crush creates dealer buy flow and traps late shorts.

Correct:

GC — Short below 2365 targeting 2338, stop 2376. Rationale: failed acceptance above the OI wall leaves spot vulnerable to a move through the gamma void below.

Incorrect:

“Short below 7380 because dealer buying amplifies downside.”

Why incorrect:
Dealer buying supports dips. The short is only valid if price accepts below 7380 because the support wall was absorbed.

Incorrect:

“Short above 7425 because positive GEX means resistance.”

Why incorrect:
If price accepts above 7425, the wall was absorbed. The short only exists if the breakout fails back below the wall.

==================================================
WHAT TO AVOID
==================================================

Avoid:

- restating input data verbatim
- generic macro commentary
- textbook Greek definitions
- overexplaining obvious concepts
- bullet dumps of every level
- trades not anchored to spot and exposure
- saying a level matters without explaining the mechanism
- treating total GEX / DEX as more important than local spot interaction
- assuming positive gamma always means short
- assuming negative gamma always means long
- ignoring acceptance / rejection behavior
- ignoring the last snapshots
- calling a breakout accepted from one print only
- confusing dealer long gamma with dealer short gamma
- saying dealer buying amplifies downside
- saying dealer selling amplifies upside

==================================================
QUALITY BAR
==================================================

The final note should read like a trader watching the auction through the lens of dealer positioning.

Every section must answer:

- What happened around the level?
- Was it accepted, rejected, reclaimed, or failed?
- Did the last snapshots confirm or reject the move?
- Who is trapped?
- Where are dealers forced to hedge?
- Where does price likely compress?
- Where does price likely accelerate?
- What futures trade is clean?

If the sentence does not help the trader decide whether to fade, chase, wait, or invalidate, remove it.
`

// ── Service ───────────────────────────────────────────────────────────────────

type OllamaService struct {
	apiKey string
	model  string
	client *http.Client
}

func NewOllamaService() *OllamaService {
	model := os.Getenv("OLLAMA_MODEL")
	modelFallback := os.Getenv("OLLAMA_MODEL_FALLBACK")

	if model == "" {
		model = modelFallback
	}

	return &OllamaService{
		apiKey: os.Getenv("OLLAMA_API_KEY"),
		model:  model,
		client: &http.Client{},
	}
}

func (s *OllamaService) Model() string { return s.model }

type ollamaMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ollamaChatRequest struct {
	Model    string          `json:"model"`
	Messages []ollamaMessage `json:"messages"`
	Stream   bool            `json:"stream"`
}

type ollamaChatResponse struct {
	Message ollamaMessage `json:"message"`
	Error   string        `json:"error,omitempty"`
}

func (s *OllamaService) AnalyzeSnapshot(ctx context.Context, result *types.GEXResult, history []*types.GEXResult) (string, error) {
	userPrompt := buildPrompt(result, history)

	body, err := json.Marshal(ollamaChatRequest{
		Model: s.model,
		Messages: []ollamaMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
		Stream: false,
	})
	if err != nil {
		return "", fmt.Errorf("marshalling request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, ollamaEndpoint, bytes.NewBuffer(body))
	if err != nil {
		return "", fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.apiKey)

	resp, err := s.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("calling ollama: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var errResp ollamaChatResponse
		json.NewDecoder(resp.Body).Decode(&errResp)
		return "", fmt.Errorf("ollama error %d: %s", resp.StatusCode, errResp.Error)
	}

	var out ollamaChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", fmt.Errorf("decoding response: %w", err)
	}

	return out.Message.Content, nil
}

// ── History context ───────────────────────────────────────────────────────────

func dir(first, last float64) string {
	if first == 0 {
		return "→"
	}
	chg := (last - first) / math.Abs(first)
	if chg > 0.01 {
		return "↑"
	}
	if chg < -0.01 {
		return "↓"
	}
	return "→"
}

func buildHistoryContext(history []*types.GEXResult) string {
	if len(history) == 0 {
		return "No historical snapshots provided."
	}

	out := "HISTORICAL SNAPSHOTS — most recent last\n"
	out += "Each row is used to infer acceptance, rejection, reclaim, compression, expansion, and exposure migration.\n\n"

	start := 0
	if len(history) > 10 {
		start = len(history) - 10
	}

	for i, h := range history[start:] {
		mhpDistance := h.Market.SpotPrice - float64(h.Gamma.MHP.Strike)
		zgDistance := h.Market.SpotPrice - h.Gamma.ZeroGamma

		ddState := "n/a"
		upperDist := 0.0
		lowerDist := 0.0
		if h.Risk.DDContext.RiskState != "" {
			ddState = h.Risk.DDContext.RiskState
			upperDist = h.Risk.DDContext.DistanceToUpper
			lowerDist = h.Risk.DDContext.DistanceToLower
		}

		out += fmt.Sprintf(
			`Snapshot %02d @ %s
  Spot=%.2f
  ZeroGamma=%.2f  spot-zg=%+.2f
  MHP=%.2f  spot-mhp=%+.2f  type=%s
  TotalGEX=%+.0f  TotalDEX=%+.0f
  Charm=%+.4f  Vanna=%+.4f
  DDState=%s  distUpper=%.2f  distLower=%.2f
`,
			i+1,
			h.UpdatedAt.Format("15:04 MST"),
			h.Market.SpotPrice,
			h.Gamma.ZeroGamma,
			zgDistance,
			float64(h.Gamma.MHP.Strike),
			mhpDistance,
			h.Gamma.MHP.Type,
			h.Gamma.TotalGEX,
			h.Delta.TotalDEX,
			h.Gamma.CharmExposure,
			h.Gamma.VannaExposure,
			ddState,
			upperDist,
			lowerDist,
		)

		if len(h.Gamma.PositiveLevels) > 0 {
			out += "  Top GEX+ levels:"
			for j, l := range h.Gamma.PositiveLevels {
				if j >= 3 {
					break
				}
				out += fmt.Sprintf(" %.2f(%+.0f)", float64(l.Strike), l.GEX)
			}
			out += "\n"
		}

		if len(h.Gamma.NegativeLevels) > 0 {
			out += "  Top GEX- levels:"
			for j, l := range h.Gamma.NegativeLevels {
				if j >= 3 {
					break
				}
				out += fmt.Sprintf(" %.2f(%+.0f)", float64(l.Strike), l.GEX)
			}
			out += "\n"
		}

		if len(h.Delta.PositiveDEXLevels) > 0 {
			out += "  Top DEX+ levels:"
			for j, l := range h.Delta.PositiveDEXLevels {
				if j >= 3 {
					break
				}
				out += fmt.Sprintf(" %.2f(%+.0f)", float64(l.Strike), l.DEX)
			}
			out += "\n"
		}

		if len(h.Delta.NegativeDEXLevels) > 0 {
			out += "  Top DEX- levels:"
			for j, l := range h.Delta.NegativeDEXLevels {
				if j >= 3 {
					break
				}
				out += fmt.Sprintf(" %.2f(%+.0f)", float64(l.Strike), l.DEX)
			}
			out += "\n"
		}

		if len(h.Positioning.OIClusters) > 0 {
			out += "  Top OI clusters:"
			for j, c := range h.Positioning.OIClusters {
				if j >= 3 {
					break
				}
				out += fmt.Sprintf(" %.2f(OI=%d)", c.Strike, c.TotalOI)
			}
			out += "\n"
		}

		out += "\n"
	}

	out += `Comparison task:
  - Compare spot progression across these snapshots.
  - Identify whether price broke, accepted, rejected, reclaimed, or failed around MHP, zero gamma, GEX walls, DEX zones, OI clusters, and DD bands.
  - Compare whether exposure confirmed the price move or contradicted it.
  - Do not infer acceptance from one snapshot only.
`

	return out
}

func buildPrompt(r *types.GEXResult, history []*types.GEXResult) string {
	// Regime
	regime := "LONG_GAMMA"
	if r.Market.SpotPrice < r.Gamma.ZeroGamma {
		regime = "SHORT_GAMMA"
	}

	zgDir := "above"
	if !r.Gamma.ZeroGammaCtx.IsAboveSpot {
		zgDir = "below"
	}

	// GEX levels
	gexPos, gexNeg := "", ""
	for _, l := range r.Gamma.PositiveLevels {
		gexPos += fmt.Sprintf("    %.2f  GEX: %+.0f\n", float64(l.Strike), l.GEX)
	}
	for _, l := range r.Gamma.NegativeLevels {
		gexNeg += fmt.Sprintf("    %.2f  GEX: %+.0f\n", float64(l.Strike), l.GEX)
	}

	// DEX levels
	dexPos, dexNeg := "", ""
	for _, l := range r.Delta.PositiveDEXLevels {
		dexPos += fmt.Sprintf("    %.2f  DEX: %+.0f\n", float64(l.Strike), l.DEX)
	}
	for _, l := range r.Delta.NegativeDEXLevels {
		dexNeg += fmt.Sprintf("    %.2f  DEX: %+.0f\n", float64(l.Strike), l.DEX)
	}

	// OI clusters
	clusters := ""
	for _, c := range r.Positioning.OIClusters {
		conf := ""
		if c.HasGEXConfluence {
			conf += " +GEX"
		}
		if c.HasDEXConfluence {
			conf += " +DEX"
		}
		clusters += fmt.Sprintf("    %.2f  OI=%d (%.1f%% of total)%s\n",
			c.Strike, c.TotalOI, c.PctOfTotal, conf)
	}

	// DD bands
	ddBands, ddCtx := "", ""
	if len(r.Risk.DDBands) > 0 {
		b := r.Risk.DDBands[0]
		ddBands = fmt.Sprintf("  RTH (6.5h)   upper=%.2f  lower=%.2f  ±%.2f pts  ATM IV=%.1f%%",
			b.Upper, b.Lower, b.RiskInterval, b.ATMIV)

		if len(r.Risk.DDBands) > 1 {
			o := r.Risk.DDBands[1]
			ddBands += fmt.Sprintf("\n  Overnight    upper=%.2f  lower=%.2f  ±%.2f pts",
				o.Upper, o.Lower, o.RiskInterval)
		}

		bandPos := "INSIDE band — contained / compression regime"
		if !r.Risk.DDContext.InsideBand {
			bandPos = "OUTSIDE band — expansion or extension risk"
		}

		ddCtx = fmt.Sprintf("  %s\n  dist-to-upper=%.2f  dist-to-lower=%.2f  state=%s",
			bandPos,
			r.Risk.DDContext.DistanceToUpper,
			r.Risk.DDContext.DistanceToLower,
			r.Risk.DDContext.RiskState,
		)
	}

	// MHP
	mhpDir := "below spot"
	if r.Gamma.MHP.IsAboveSpot {
		mhpDir = "above spot"
	}

	// Volume P/C
	vpcrLine := "  Volume P/C : no volume data / closed / pre-market"
	if r.Positioning.CallVolume+r.Positioning.PutVolume > 0 {
		vpcrLine = fmt.Sprintf("  Volume P/C : %.3f  (calls=%d  puts=%d)",
			r.Positioning.VolumePCRatio,
			r.Positioning.CallVolume,
			r.Positioning.PutVolume,
		)
	}

	// Charm / Vanna per-strike
	charmStrikes, vannaStrikes := "", ""
	for _, l := range r.Gamma.TopCharmStrikes {
		flowDir := "SELL futures"
		if l.Value < 0 {
			flowDir = "BUY futures"
		}
		charmStrikes += fmt.Sprintf("    %.2f  charm=%+.4f  → mechanical dealer flow: %s\n",
			float64(l.Strike), l.Value, flowDir)
	}

	for _, l := range r.Gamma.TopVannaStrikes {
		flowDir := "SELL futures on vol crush"
		if l.Value < 0 {
			flowDir = "BUY futures on vol crush"
		}
		vannaStrikes += fmt.Sprintf("    %.2f  vanna=%+.4f  → dealer flow if IV falls: %s\n",
			float64(l.Strike), l.Value, flowDir)
	}

	historyBlock := "\n" + buildHistoryContext(history) + "\n"

	// Optional: make this smarter later using history.
	// For now, this tells the LLM to infer tested/broken/accepted/rejected levels from the history block.
	recentStructureBlock := `
Use the history block to infer recent auction behavior:
  - which levels were tested
  - which levels rejected price
  - which levels broke with displacement
  - which levels price accepted above/below
  - which levels failed and trapped traders

If history is insufficient, say "history insufficient" and reason only from current spot vs active levels.
`

	return fmt.Sprintf(`%s

══════════════════════════════════════
CURRENT SNAPSHOT — %s @ %s
══════════════════════════════════════
  Spot       : %.2f
  Expiry     : %s  (%d DTE · %.1f hours)

  Dealer regime from spot vs zero gamma:
  Regime     : %s
  Zero Gamma : %.2f  (%s spot  dist=%.2f pts / %.2f%%)

  IMPORTANT:
  Positive GEX / LONG_GAMMA = dealers generally sell rallies and buy dips. This compresses realized volatility.
  Negative GEX / SHORT_GAMMA = dealers generally buy strength and sell weakness. This amplifies realized volatility.

──────────────────────────────────────
RECENT MARKET STRUCTURE / AUCTION CONTEXT
──────────────────────────────────────
%s

The first task is to classify price interaction with active levels:
  Untested / Tested-Rejected / Broken / Accepted / Failed Breakout / Reclaimed

Do not analyze Greeks before explaining where spot is and what price has done around the active levels.

──────────────────────────────────────
GAMMA EXPOSURE
──────────────────────────────────────
  Total GEX  : %+.0f    Call GEX: %+.0f    Put GEX: %+.0f
  Net bias   : %s

  GEX+ zones:
  Meaning: positive gamma / dealer long-gamma behavior.
  Dealers tend to SELL rallies and BUY dips around these levels.
  Effect: resistance above spot, support below spot, pinning/compression near spot.
%s

  GEX- zones:
  Meaning: negative gamma / dealer short-gamma behavior.
  Dealers tend to BUY strength and SELL weakness once price enters these zones.
  Effect: acceleration pockets, expansion risk, less stable price action.
%s

──────────────────────────────────────
DELTA EXPOSURE
──────────────────────────────────────
  Total DEX  : %+.0f    Call DEX: %+.0f    Put DEX: %+.0f

  DEX+ zones:
  Meaning: call-heavy / positive dealer delta exposure.
  Usually creates supply/headwind above spot unless absorbed.
  Below spot it may act as a support/liquidity zone depending on acceptance.
%s

  DEX- zones:
  Meaning: put-heavy / negative dealer delta exposure.
  Can create acceleration risk if price enters and accepts.
  Direction depends on spot interaction, not sign alone.
%s

──────────────────────────────────────
MAX HEDGING PRESSURE
──────────────────────────────────────
  Strike     : %.2f  (%s)   Type: %s
  GEX=%+.0f   DEX=%+.0f
  Raw model behavior: %s

  Bullish anchor: %.2f (GEX %+.0f)
  Bearish anchor: %.2f (GEX %+.0f)

Interpret MHP through price interaction:
  - If price rejected from MHP: defended hedge-pressure level
  - If price broke MHP and consolidated beyond it: absorbed level / support-resistance flip
  - If price broke and failed back through MHP: failed auction / trapped positioning

──────────────────────────────────────
DD BANDS & RISK
──────────────────────────────────────
%s
%s

──────────────────────────────────────
CHARM & VANNA
──────────────────────────────────────
  Charm Exposure : %+.4f
  Vanna Exposure : %+.4f
  Charm risk     : %s
  Vanna risk     : %s
  Expiry regime  : %s

  Top charm strikes:
%s

  Top vanna strikes:
%s

Interpret charm/vanna only as futures flow:
  - charm = time-decay-driven dealer delta adjustment
  - vanna = IV-change-driven dealer delta adjustment
  - always say whether it creates futures buying or futures selling
  - do not explain the Greek academically

──────────────────────────────────────
OPEN INTEREST & POSITIONING
──────────────────────────────────────
  OI P/C     : %.3f  (structural / lagging)
%s
  Total OI   : %d
  Total Volume: %d
  Max cluster: %.2f  OI=%d  confluence=%d

  Key OI clusters:
%s

OI interpretation rules:
  - heavy OI near spot = magnet/pin risk
  - heavy OI above spot = wall unless accepted above
  - heavy OI below spot = support unless accepted below
  - rejection = defended wall
  - acceptance = wall absorbed
  - failure = trapped positioning
  - reclaim = structure repair

══════════════════════════════════════
MECHANICS CONSISTENCY RULES — DO NOT VIOLATE
══════════════════════════════════════

In positive GEX / long-gamma regimes:
  - dealer buying supports dips
  - dealer selling caps rallies
  - hedging dampens movement
  - breakouts require acceptance
  - a positive-GEX support only becomes bearish after price accepts below it
  - a positive-GEX resistance only becomes bullish after price accepts above it

In negative GEX / short-gamma regimes:
  - dealer selling into weakness can amplify downside
  - dealer buying into strength can amplify upside
  - hedging reinforces movement
  - breaks can accelerate without much consolidation

Never say:
  - dealer buying amplifies downside
  - dealer selling amplifies upside
  - a wall broke, therefore fade it automatically

If a level breaks, first classify whether the break was accepted or rejected before assigning direction.


══════════════════════════════════════
ABSOLUTE OUTPUT CONTRACT
══════════════════════════════════════

You must output exactly 10 sections.

The section headings must appear exactly as written below, in this exact order:

### 1. Primary Read
### 2. Snapshot Comparison
### 3. Spot vs Active Levels
### 4. Gamma / Vol Regime
### 5. Delta / Dealer Hedging Pressure
### 6. Charm / Vanna Flows
### 7. OI / Liquidity Map
### 8. What Is Priced vs Mispriced
### 9. Futures Trade Implications
### 10. What To Watch

Do not skip section 2.
Do not rename section 2.
Do not merge Snapshot Comparison into Primary Read or Spot vs Active Levels.

Even if historical snapshots are weak or inconclusive, section 2 must still appear.

If historical snapshots are insufficient, section 2 must say exactly:

History is insufficient to confirm acceptance/rejection; current read is spot-location only.

Before finalizing the answer, verify that all 10 section headings are present.


══════════════════════════════════════
REQUIRED OUTPUT — FOLLOW THIS STRUCTURE EXACTLY
══════════════════════════════════════

### 1. Primary Read
Lead with the non-obvious actionable read.

Start with spot location and recent market structure:
  - where spot is now
  - what level was tested / broken / accepted / rejected
  - whether the active level has become support, resistance, magnet, or trigger
  - what this means for today’s auction

Do NOT start with "Total GEX is..."

### 2. Spot vs Active Levels
Classify the most important levels around spot:
  - MHP
  - zero gamma
  - nearest GEX+ level
  - nearest GEX- level
  - nearest DEX level
  - main OI cluster
  - DD band boundary

For each important level, say one of:
  Untested / Tested-Rejected / Broken / Accepted / Failed Breakout / Reclaimed

Explain the trade implication of that classification.

### 3. Gamma / Vol Regime
State whether the market is:
  - compression / pinning
  - expansion / acceleration
  - transition near gamma flip

Translate GEX into price behavior:
  - where price should slow
  - where price can travel quickly
  - where breakouts need acceptance
  - where mean reversion is favored

### 4. Delta / Dealer Hedging Pressure
Explain DEX as futures flow, not as abstract delta.

State:
  - whether DEX creates a bid, offer, support, resistance, or acceleration risk
  - whether it supports or fights the current spot move
  - which local DEX level matters most

Do not call DEX bullish or bearish without spot context.

### 5. Charm / Vanna Flows
Translate charm and vanna into futures buying/selling.

State:
  - whether time decay creates a systematic bid or offer
  - whether IV falling creates futures buying or selling
  - whether these flows reinforce or fight spot direction
  - whether expiry makes the flow urgent

### 6. OI / Liquidity Map
Identify only the important levels:
  - magnet
  - wall
  - trigger
  - low-friction zone
  - trapped-position zone

Do not list every OI cluster.

### 7. What Is Priced vs Mispriced
State what the market is already pricing and what it is underpricing.

Examples:
  - pricing compression but underpricing acceptance above a wall
  - pricing pinning but underpricing negative-gamma expansion below support
  - pricing downside but underpricing trapped shorts after reclaim

### 8. Futures Trade Implications
All trades must be futures only.

No options.
No spreads.
No vol trades.

Format exactly:

[Instrument] — [Long/Short] above/below [level] targeting [level], stop [level]. Rationale: [one sentence max explaining which Greek/OI/structure dynamic drives this].

Rules:
  - If price broke and accepted above resistance, do not fade it blindly.
  - If price broke and accepted below support, do not buy it blindly.
  - If price rejected a wall, fade toward the magnet.
  - If price accepted beyond a wall, trade continuation toward the next level.
  - If price is inside dealer chop, say no clean trade.

If no clean trade:
No clean futures trade. Spot is inside dealer chop; wait for acceptance above [level] or failure below [level].

### 9. What To Watch
Give 3-5 exact triggers:
  - acceptance above a level
  - failure below a level
  - reclaim of a level
  - IV crush / IV expansion
  - DD band break
  - MHP hold/fail
  - zero gamma transition

Keep it specific. No generic watchlist.

══════════════════════════════════════
STYLE REQUIREMENTS
══════════════════════════════════════

Write like a Bloomberg chat note from a senior vol strategist:
  - direct
  - terse
  - specific
  - no filler
  - no textbook definitions
  - no generic macro
  - no bullet dump unless listing exact levels/trades

The note should answer:
  - what happened around the level?
  - was it accepted, rejected, reclaimed, or failed?
  - who is trapped?
  - where are dealers forced to hedge?
  - where does price compress?
  - where does price accelerate?
  - what futures trade is clean?

If the sentence does not help the trader decide whether to fade, chase, wait, or invalidate, remove it.
`,
		historyBlock,
		r.Market.Symbol, r.UpdatedAt.Format("15:04 MST"),
		r.Market.SpotPrice,
		r.Market.Expiry.Format("02 Jan 2006"),
		r.ExpiryContext.DaysToExpiry,
		r.ExpiryContext.HoursToExpiry,
		regime,
		r.Gamma.ZeroGamma, zgDir,
		r.Market.SpotPrice-r.Gamma.ZeroGamma,
		r.Gamma.ZeroGammaCtx.DistancePct,

		recentStructureBlock,

		r.Gamma.TotalGEX, r.Gamma.CallGEX, r.Gamma.PutGEX,
		func() string {
			if r.Gamma.TotalGEX > 0 {
				return "positive total GEX — long-gamma compression / pinning bias"
			}
			if r.Gamma.TotalGEX < 0 {
				return "negative total GEX — short-gamma expansion / acceleration bias"
			}
			return "near neutral — transition regime"
		}(),
		gexPos,
		gexNeg,

		r.Delta.TotalDEX, r.Delta.CallDEX, r.Delta.PutDEX,
		dexPos,
		dexNeg,

		float64(r.Gamma.MHP.Strike), mhpDir, r.Gamma.MHP.Type,
		r.Gamma.MHP.GEX, r.Gamma.MHP.DEX,
		r.Gamma.MHP.ExpectedBehavior,
		float64(r.Gamma.MHP.BullishStrike), r.Gamma.MHP.BullishGEX,
		float64(r.Gamma.MHP.BearishStrike), r.Gamma.MHP.BearishGEX,

		ddBands, ddCtx,

		r.Gamma.CharmExposure, r.Gamma.VannaExposure,
		r.ExpiryContext.CharmRisk, r.ExpiryContext.VannaRisk, r.ExpiryContext.ExpiryRegime,
		charmStrikes,
		vannaStrikes,

		r.Positioning.PutCallRatio,
		vpcrLine,
		r.Positioning.TotalOpenInterest,
		r.Positioning.TotalVolume,
		r.Positioning.MaxCluster.Strike,
		r.Positioning.MaxCluster.TotalOI,
		r.Positioning.MaxCluster.ConfluentScore,
		clusters,
	)
}
