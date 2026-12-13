package policy

import (
	core "github.com/mattyv/nas-search-mcp/generated/core/Core"
	"github.com/mattyv/nas-search-mcp/generated/core/dafny"
)

func HunchRate(s, f, ds, df int) (alpha, beta int, ok bool) {
	result := core.Companion_Default___.HunchRate(dafny.IntOf(s), dafny.IntOf(f), dafny.IntOf(ds), dafny.IntOf(df))
	return (*result.IndexInt(0)).(dafny.Int).Int(), (*result.IndexInt(1)).(dafny.Int).Int(), (*result.IndexInt(2)).(bool)
}

func HunchBest(values []int) int {
	seq := make([]interface{}, len(values))
	for i, v := range values {
		seq[i] = dafny.IntOf(v)
	}
	return core.Companion_Default___.HunchBest(dafny.SeqOf(seq...)).Int()
}

func HunchRetry(s int, f int, ds int, df int, source string, original string) bool {
	return core.Companion_Default___.HunchRetry(dafny.IntOf(s), dafny.IntOf(f), dafny.IntOf(ds), dafny.IntOf(df), str(source), str(original))
}

func HunchInput(used int, latest int, stale bool) bool {
	return core.Companion_Default___.HunchInput(dafny.IntOf(used), dafny.IntOf(latest), stale)
}

func HunchKind(kind string, op string) bool {
	return core.Companion_Default___.HunchKind(str(kind), str(op))
}

func HunchActive(status string) bool {
	return core.Companion_Default___.HunchActive(str(status))
}

func HunchOpen(status string) bool {
	return core.Companion_Default___.HunchOpen(str(status))
}

func HunchWorth(net int) bool {
	return core.Companion_Default___.HunchWorth(dafny.IntOf(net))
}

func HunchBounds(lo int, mid int, hi int) bool {
	return core.Companion_Default___.HunchBounds(dafny.IntOf(lo), dafny.IntOf(mid), dafny.IntOf(hi))
}

func HunchRisk(y int, n int, lo int, mid int, hi int, worst bool) int {
	return core.Companion_Default___.HunchRisk(dafny.IntOf(y), dafny.IntOf(n), dafny.IntOf(lo), dafny.IntOf(mid), dafny.IntOf(hi), worst).Int()
}
