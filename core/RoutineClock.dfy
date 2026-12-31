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

  predicate MayStart(running: bool, confirmed: bool, expected: int, current: int)
    ensures MayStart(running, confirmed, expected, current) <==>
      expected == current && (!running || confirmed)
  { expected == current && (!running || confirmed) }
}
