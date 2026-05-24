package schema

import _ "embed"

//go:embed backtest_schema.sql
var BacktestSchema string

//go:embed instrument_configs_schema.sql
var InstrumentConfigsSchema string

//go:embed analysis_briefings_schema.sql
var AnalysisBriefingsSchema string
