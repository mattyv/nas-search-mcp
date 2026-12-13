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

func HunchBatchSize(n int) bool {
	return core.Companion_Default___.HunchBatchSize(dafny.IntOf(n))
}

func HunchBatchOp(op string) bool {
	return core.Companion_Default___.HunchBatchOp(str(op))
}

func HunchSocketOp(op string) bool {
	return core.Companion_Default___.HunchSocketOp(str(op))
}

func HunchScratch(key string) bool {
	return core.Companion_Default___.HunchScratch(str(key))
}

func HunchLink(child, parent bool) bool {
	return core.Companion_Default___.HunchLink(child, parent)
}

func HunchEphemeral(key string, version int, flagged bool) bool {
	return core.Companion_Default___.HunchEphemeral(str(key), dafny.IntOf(version), flagged)
}

func HunchExpired(key string, ageMS int64) bool {
	return core.Companion_Default___.HunchExpired(str(key), dafny.IntOfInt64(ageMS))
}

func HunchExpiryMS(updatedMS int64) int64 {
	return core.Companion_Default___.HunchExpiryMS(dafny.IntOfInt64(updatedMS)).Int64()
}

func HunchVerified(op string, requested bool) bool {
	return core.Companion_Default___.HunchVerified(str(op), requested)
}

func HunchOrigin(verified bool, rate bool, derived bool) string {
	return dafny.SequenceVerbatimString(core.Companion_Default___.HunchOrigin(verified, rate, derived), false)
}

func HunchDelete(expected int, current int, children int) bool {
	return core.Companion_Default___.HunchDelete(dafny.IntOf(expected), dafny.IntOf(current), dafny.IntOf(children))
}

func HunchSelfTest(recommended string, vc int, vr int, cc int, cr int, vb int, cb int) bool {
	return core.Companion_Default___.HunchSelfTest(str(recommended), dafny.IntOf(vc), dafny.IntOf(vr), dafny.IntOf(cc), dafny.IntOf(cr), dafny.IntOf(vb), dafny.IntOf(cb))
}

func HunchConfirm(key, typed string) bool {
	return core.Companion_Default___.HunchConfirm(str(key), str(typed))
}

func HunchExampleAction(action string, loss, perfect int, yes, no string) bool {
	return core.Companion_Default___.HunchExampleAction(str(action), dafny.IntOf(loss), dafny.IntOf(perfect), str(yes), str(no))
}

func HunchDeleteSelector(key, prefix string) bool {
	return core.Companion_Default___.HunchDeleteSelector(str(key), str(prefix))
}

func HunchDeleteSize(keys, links int) bool {
	return core.Companion_Default___.HunchDeleteSize(dafny.IntOf(keys), dafny.IntOf(links))
}

func HunchDeleteReady(expected, actual string, blockers int) bool {
	return core.Companion_Default___.HunchDeleteReady(str(expected), str(actual), dafny.IntOf(blockers))
}

func HunchDeleteExternal(child, key, prefix string) bool {
	return core.Companion_Default___.HunchDeleteExternal(str(child), str(key), str(prefix))
}

func HunchCanApply(op string, reviewed bool, target, typed string) bool {
	return core.Companion_Default___.HunchCanApply(str(op), reviewed, str(target), str(typed))
}

func HunchReviewSpace(count int) bool {
	return core.Companion_Default___.HunchReviewSpace(dafny.IntOf(count))
}

func HunchReviewActive(now, expires int64) bool {
	return core.Companion_Default___.HunchReviewActive(dafny.IntOfInt64(now), dafny.IntOfInt64(expires))
}
