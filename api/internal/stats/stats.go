package stats

import "sync/atomic"

type Snapshot struct {
	TotalRequest int64 `json:"totalRequest"`
	BloomBlocked int64 `json:"bloomBlocked"`
	DBQuery      int64 `json:"dbQuery"`
	CacheHit     int64 `json:"cacheHit"`
}

var (
	totalRequest int64
	bloomBlocked int64
	dbQuery      int64
)

func IncTotalRequest() { atomic.AddInt64(&totalRequest, 1) }
func IncBloomBlocked() { atomic.AddInt64(&bloomBlocked, 1) }
func IncDBQuery()      { atomic.AddInt64(&dbQuery, 1) }

func Reset() {
	atomic.StoreInt64(&totalRequest, 0)
	atomic.StoreInt64(&bloomBlocked, 0)
	atomic.StoreInt64(&dbQuery, 0)
}

func Get() Snapshot {
	t := atomic.LoadInt64(&totalRequest)
	b := atomic.LoadInt64(&bloomBlocked)
	d := atomic.LoadInt64(&dbQuery)
	return Snapshot{
		TotalRequest: t,
		BloomBlocked: b,
		DBQuery:      d,
		CacheHit:     t - b - d,
	}
}
