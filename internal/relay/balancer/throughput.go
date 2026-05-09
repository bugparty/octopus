package balancer

import (
	"sync"
	"sync/atomic"
	"time"
)

const (
	smartThroughputAlpha = 0.35
	smartExploreEvery    = uint64(20)
	smartMinDurationMS   = int64(100)
	smartMinOutputTokens = int64(16)
	smartMinSamplesToWin = int64(2)
)

type throughputKey struct {
	GroupItemID int
	ChannelID   int
	ModelName   string
}

type throughputStat struct {
	TPS         float64
	Samples     int64
	LastUpdated time.Time
}

var throughputStats = struct {
	sync.RWMutex
	values map[throughputKey]throughputStat
}{
	values: make(map[throughputKey]throughputStat),
}

var smartGroupCounters sync.Map // map[int]*uint64

// RecordThroughput updates the in-memory EWMA effective TPS for one group item.
// It is intentionally in-memory: the smart balancer should react to recent
// runtime behavior and recover naturally after restarts.
func RecordThroughput(groupItemID, channelID int, modelName string, outputTokens, totalTimeMs int64) {
	if (groupItemID <= 0 && (channelID <= 0 || modelName == "")) || outputTokens < smartMinOutputTokens {
		return
	}
	if totalTimeMs < smartMinDurationMS {
		totalTimeMs = smartMinDurationMS
	}

	sampleTPS := float64(outputTokens) * 1000 / float64(totalTimeMs)
	if sampleTPS <= 0 {
		return
	}

	key := newThroughputKey(groupItemID, channelID, modelName)

	throughputStats.Lock()
	defer throughputStats.Unlock()

	stat := throughputStats.values[key]
	if stat.Samples == 0 {
		stat.TPS = sampleTPS
	} else {
		stat.TPS = stat.TPS*(1-smartThroughputAlpha) + sampleTPS*smartThroughputAlpha
	}
	stat.Samples++
	stat.LastUpdated = time.Now()
	throughputStats.values[key] = stat
}

func getThroughputStat(groupItemID, channelID int, modelName string) (throughputStat, bool) {
	key := newThroughputKey(groupItemID, channelID, modelName)

	throughputStats.RLock()
	defer throughputStats.RUnlock()

	stat, ok := throughputStats.values[key]
	return stat, ok && stat.Samples > 0 && stat.TPS > 0
}

func newThroughputKey(groupItemID, channelID int, modelName string) throughputKey {
	if groupItemID > 0 {
		return throughputKey{GroupItemID: groupItemID}
	}
	return throughputKey{ChannelID: channelID, ModelName: modelName}
}

func shouldSmartExplore(groupID int) bool {
	counterPtr, _ := smartGroupCounters.LoadOrStore(groupID, new(uint64))
	count := atomic.AddUint64(counterPtr.(*uint64), 1)
	return count%smartExploreEvery == 0
}

func resetThroughputStatsForTest() {
	throughputStats.Lock()
	defer throughputStats.Unlock()
	throughputStats.values = make(map[throughputKey]throughputStat)
	smartGroupCounters.Clear()
}
