module RoutineClock {
  function RemainingMillis(now: int, deadline: int): nat
    ensures RemainingMillis(now, deadline) == 0 <==> now >= deadline
    ensures now < deadline ==> RemainingMillis(now, deadline) == deadline - now
  { if now < deadline then deadline - now else 0 }

  const MinuteMillis: nat := 60000

  function DisplayMinutes(remaining: nat): nat
    ensures remaining <= DisplayMinutes(remaining) * MinuteMillis
    ensures DisplayMinutes(remaining) > 0 ==>
      (DisplayMinutes(remaining) - 1) * MinuteMillis < remaining
  { (remaining + MinuteMillis - 1) / MinuteMillis }

  predicate CanReplace(running: bool, confirmed: bool) { !running || confirmed }

  predicate MayStart(running: bool, confirmed: bool, expected: int, current: int)
    ensures MayStart(running, confirmed, expected, current) <==>
      expected == current && (!running || confirmed)
  { expected == current && CanReplace(running, confirmed) }

  const DiscardExpired := 0
  const WaitOffline := 1
  const ReviewOffline := 2
  const SendOffline := 3

  // A live offline timer needs a fresh matching revision before it can be sent.
  function OfflineAction(now: int, deadline: int, expected: int, current: int,
                         running: bool, confirmed: bool, online: bool): (action: int)
    ensures action == DiscardExpired <==> deadline <= now
    ensures action == WaitOffline <==> now < deadline && !online
    ensures action == ReviewOffline <==>
      now < deadline && online &&
      (expected < 0 || current < 0 || expected != current || (running && !confirmed))
    ensures action == SendOffline <==>
      now < deadline && online && 0 <= expected == current && (!running || confirmed)
  {
    if deadline <= now then DiscardExpired
    else if !online then WaitOffline
    else if expected < 0 || !MayStart(running, confirmed, expected, current) then ReviewOffline
    else SendOffline
  }

  // A shared boundary belongs only to the following slot.
  predicate InSlot(now: int, start: int, end: int)
    ensures InSlot(now, start, end) <==> 0 <= start <= now < end
  { start >= 0 && now >= start && now < end }

  predicate ValidSlot(previousEnd: int, start: int, end: int, until: int)
    ensures ValidSlot(previousEnd, start, end, until) <==>
      0 <= previousEnd <= start < end <= until
    ensures ValidSlot(previousEnd, start, end, until) ==>
      InSlot(start, start, end) && !InSlot(end, start, end)
  { 0 <= previousEnd <= start && InSlot(start, start, end) && end <= until }

  // Signed millisecond instants cross the host boundary as int64.
  const Highest: int := 9223372036854775807
  const Lowest: int := -9223372036854775808

  // A later boot must have begun at or after the server observation.
  // A wall time of -1 means automatic time is unavailable.
  function CacheTime(savedBoot: int, boot: int, received: int, elapsed: int,
                     server: int, wall: int, until: int): (estimate: int)
    ensures estimate == -1 || 0 <= server <= estimate < until <= Highest
    ensures estimate != -1 <==>
      0 <= savedBoot <= boot && received >= 0 && elapsed >= 0 && 0 <= server < until <= Highest &&
      (if savedBoot == boot then received <= elapsed && server + elapsed - received < until
       else server + elapsed <= wall < until)
    ensures estimate != -1 && savedBoot == boot ==> estimate == server + elapsed - received
    ensures estimate != -1 && savedBoot < boot ==> estimate == wall && wall - elapsed >= server
  {
    if savedBoot < 0 || boot < savedBoot || received < 0 || elapsed < 0 ||
       server < 0 || until <= server || until > Highest then -1
    else
      var now := if boot == savedBoot then server + (elapsed - received) else wall;
      if boot != savedBoot && now - elapsed < server then -1
      else if InSlot(now, server, until) then now else -1
  }

  // Pause keeps the exact duration. Invalid resumes produce no future deadline.
  function PauseMillis(now: int, deadline: int): nat
    ensures PauseMillis(now, deadline) == 0 <==> deadline <= now
    ensures now < deadline ==> now + PauseMillis(now, deadline) == deadline
  { RemainingMillis(now, deadline) }

  function ResumeDeadline(now: int, remaining: int): int
    ensures var result := ResumeDeadline(now, remaining);
      if remaining > 0 && Lowest <= now <= Highest - remaining then
        now < result <= Highest && PauseMillis(now, result) == remaining
      else result == now
  {
    if remaining <= 0 || now < Lowest || now + remaining > Highest then now
    else now + remaining
  }

  const NotDue := 0
  const Complete := 1
  const Advance := 2

  function ExpiryAction(now: int, deadline: int, hasQueued: bool): int
    ensures var action := ExpiryAction(now, deadline, hasQueued);
      (action == NotDue <==> now < deadline) &&
      (action == Complete <==> now >= deadline && !hasQueued) &&
      (action == Advance <==> now >= deadline && hasQueued)
  { if now < deadline then NotDue else if hasQueued then Advance else Complete }

  const CompletionMillis := 15000

  // Called once when consuming a live expiry, never on subsequent display refreshes.
  predicate ShouldChime(enabled: bool, quiet: bool, now: int, deadline: int)
    ensures ShouldChime(enabled, quiet, now, deadline) <==>
      enabled && !quiet && 0 <= now - deadline < CompletionMillis
  { enabled && !quiet && deadline <= now < deadline + CompletionMillis }

  const DayMinutes := 1440

  predicate Quiet(minute: int, start: int, stop: int)
    ensures Quiet(minute, start, stop) <==>
      0 <= minute < DayMinutes && 0 <= start < DayMinutes && 0 <= stop < DayMinutes &&
      (if start <= stop then start <= minute < stop else minute >= start || minute < stop)
  {
    if !(0 <= minute < DayMinutes && 0 <= start < DayMinutes && 0 <= stop < DayMinutes)
    then false
    else if start > stop then minute >= start || minute < stop
    else start <= minute < stop
  }

  datatype Timer = Timer(activity: int, started: int, ends: int, revision: int, applied: seq<int>)
  datatype Request = Start(target: int, until: int, confirmed: bool) | Extend(extra: int)
  datatype Decision = Decision(state: Timer, status: string, offer: int)

  predicate ValidTimer(t: Timer) {
    |t.applied| <= t.revision <= Highest &&
    (forall id <- t.applied :: id > 0) &&
    (if t.activity == 0 then t.started == 0 && t.ends == 0
     else t.activity > 0 && Lowest <= t.started < t.ends <= Highest)
  }

  // Each following timed step reserves its fixed duration or essential minimum.
  function Reserve(steps: seq<int>): int
    ensures Reserve(steps) == -1 <==> exists d <- steps :: d <= 0
    ensures (forall d <- steps :: d > 0) ==> Reserve(steps) >= 0
    ensures |steps| == 0 ==> Reserve(steps) == 0
    ensures |steps| > 0 && (forall d <- steps :: d > 0) ==>
      Reserve(steps) == steps[0] + Reserve(steps[1..])
    decreases |steps|
  {
    if |steps| == 0 then 0 else
      assert steps == [steps[0]] + steps[1..];
      var rest := Reserve(steps[1..]);
      if steps[0] <= 0 then
        assert steps[0] in steps;
        -1
      else if rest < 0 then
        assert exists d <- steps[1..] :: d <= 0;
        assert exists d <- steps :: d <= 0 by {
          var d :| d in steps[1..] && d <= 0;
          assert d in steps;
        }
        -1
      else steps[0] + rest
  }

  function Extension(t: Timer, now: int, extra: int, cutoff: int, steps: seq<int>): Decision
    ensures var r := Extension(t, now, extra, cutoff, steps);
      if !CanExtend(t, now, extra, cutoff, steps) then r == Decision(t, "invalid", 0)
      else if t.ends + extra + Reserve(steps) > cutoff then
        r == Decision(t, "offer", cutoff - Reserve(steps) - t.ends)
      else r == Decision(t.(ends := t.ends + extra), "applied", 0)
    ensures var r := Extension(t, now, extra, cutoff, steps);
      r.status == "offer" ==>
        0 <= r.offer < extra &&
        t.ends + r.offer + Reserve(steps) == cutoff && r.state == t
    ensures var r := Extension(t, now, extra, cutoff, steps);
      r.status == "applied" ==>
        ValidTimer(r.state) && r.state.ends + Reserve(steps) <= cutoff
  {
    if !CanExtend(t, now, extra, cutoff, steps) then Decision(t, "invalid", 0)
    else
      var room := cutoff - Reserve(steps) - t.ends;
      if extra > room then Decision(t, "offer", room)
      else Decision(t.(ends := t.ends + extra), "applied", 0)
  }

  predicate CanExtend(t: Timer, now: int, extra: int, cutoff: int, steps: seq<int>) {
    ValidTimer(t) && t.activity > 0 && t.started <= now < t.ends && extra > 0 &&
    Reserve(steps) >= 0 && t.ends + Reserve(steps) <= cutoff <= Highest
  }

  function Propose(t: Timer, now: int, request: Request, cutoff: int, steps: seq<int>): Decision
    requires ValidTimer(t)
    ensures var r := Propose(t, now, request, cutoff, steps);
      r.status == "applied" ==>
        ValidTimer(r.state) && now < r.state.ends &&
        r.state.ends + Reserve(steps) <= cutoff && Reserve(steps) >= 0
    ensures request.Extend? ==>
      Propose(t, now, request, cutoff, steps) ==
      Extension(t, now, request.extra, cutoff, steps)
    ensures request.Start? && t.activity != 0 && !request.confirmed ==>
      Propose(t, now, request, cutoff, steps) == Decision(t, "conflict", 0)
    ensures request.Start? && (t.activity == 0 || request.confirmed) ==>
      Propose(t, now, request, cutoff, steps) ==
        (if request.target > 0 && Lowest <= now < request.until &&
            Reserve(steps) >= 0 && request.until + Reserve(steps) <= cutoff <= Highest then
          Decision(Timer(request.target, now, request.until, t.revision, t.applied), "applied", 0)
         else Decision(t, "invalid", 0))
  {
    match request
    case Extend(extra) => Extension(t, now, extra, cutoff, steps)
    case Start(target, until, confirmed) =>
      if !CanReplace(t.activity != 0, confirmed) then Decision(t, "conflict", 0)
      else if target <= 0 || now < Lowest || until <= now || Reserve(steps) < 0 ||
              until + Reserve(steps) > cutoff || cutoff > Highest then Decision(t, "invalid", 0)
      else Decision(Timer(target, now, until, t.revision, t.applied), "applied", 0)
  }

  function Apply(t: Timer, now: int, command: int, expected: int, request: Request,
                 cutoff: int, steps: seq<int>): Decision
    ensures var r := Apply(t, now, command, expected, request, cutoff, steps);
      if !ValidTimer(t) || command <= 0 || expected < 0 then r == Decision(t, "invalid", 0)
      else if command in t.applied then r == Decision(t, "duplicate", 0)
      else if expected != t.revision then r == Decision(t, "stale", 0)
      else if t.revision == Highest then r == Decision(t, "invalid", 0)
      else
        var p := Propose(t, now, request, cutoff, steps);
        if p.status == "applied" then
          r == Decision(p.state.(revision := expected+1, applied := t.applied + [command]), "applied", 0)
        else r == p
    ensures var r := Apply(t, now, command, expected, request, cutoff, steps);
      (r.status != "applied" ==> r.state == t) &&
      (r.status == "applied" ==>
        ValidTimer(r.state) && command in r.state.applied &&
        r.state.revision == t.revision + 1 && now < r.state.ends &&
        r.state.ends + Reserve(steps) <= cutoff)
  {
    if !ValidTimer(t) || command <= 0 || expected < 0 then Decision(t, "invalid", 0)
    else if command in t.applied then Decision(t, "duplicate", 0)
    else if expected != t.revision then Decision(t, "stale", 0)
    else if t.revision == Highest then Decision(t, "invalid", 0)
    else
      var p := Propose(t, now, request, cutoff, steps);
      if p.status != "applied" then p
      else p.(state := p.state.(revision := t.revision + 1, applied := t.applied + [command]))
  }

  lemma Replay(t: Timer, now: int, command: int, expected: int, request: Request,
               cutoff: int, steps: seq<int>)
    ensures var first := Apply(t, now, command, expected, request, cutoff, steps);
      Apply(first.state, now, command, expected, request, cutoff, steps).state == first.state
  {}
}
