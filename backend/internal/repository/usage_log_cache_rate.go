package repository

import (
	"database/sql"
	"math"
)

// Keep eligibility aligned with channelMonitorV2CacheEligibleUL and opsAccountRequestStatsSQL, including legacy rows.
const usageLogCacheEligible = "(COALESCE(request_type, 0) NOT IN (1, 4, 6) AND (stream = TRUE OR openai_ws_mode = TRUE OR COALESCE(request_type, 0) = 3))"
const usageLogCacheNumeratorSQL = "COALESCE(SUM(GREATEST(cache_read_tokens, 0)) FILTER (WHERE " + usageLogCacheEligible + "), 0)"
const usageLogCacheDenominatorSQL = "COALESCE(SUM(GREATEST(input_tokens::bigint - COALESCE(image_input_tokens, 0), 0) + GREATEST(cache_creation_tokens, 0) + GREATEST(cache_read_tokens, 0)) FILTER (WHERE " + usageLogCacheEligible + "), 0)"
const usageLogCacheRateSQL = usageLogCacheNumeratorSQL + "::double precision / NULLIF(" + usageLogCacheDenominatorSQL + ", 0)"

func nullableCacheHitRate(value sql.NullFloat64) *float64 {
	if !value.Valid || math.IsNaN(value.Float64) || math.IsInf(value.Float64, 0) {
		return nil
	}
	rate := value.Float64
	if rate < 0 {
		rate = 0
	} else if rate > 1 {
		rate = 1
	}
	return &rate
}
