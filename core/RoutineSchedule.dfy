module RoutineSchedule {
  // All times are instants in milliseconds. The NAS resolves civil dates first.
  datatype Entry = Entry(id: int, begin: int, finish: int, priority: int)
  datatype Choice = Idle | Active(source: Entry)
  datatype Segment = Segment(begin: int, finish: int, choice: Choice)

  const Weekday := 1
  const Weekend := 2
  const PublicHoliday := 3
  const SchoolHoliday := 4
  const CustomWeek := 5
  const SpecificDate := 6
  const Intervention := 7

  function CalendarPriority(allDay: bool): (priority: int)
    ensures Weekday < priority < SpecificDate
    ensures priority == (if allDay then SchoolHoliday else CustomWeek)
  { if allDay then SchoolHoliday else CustomWeek }

  predicate Covers(e: Entry, t: int) {
    e.begin <= t < e.finish
  }

  predicate Valid(entries: seq<Entry>) {
    (forall e <- entries :: e.id > 0 && e.begin < e.finish && Weekday <= e.priority <= Intervention) &&
    (forall i, j | 0 <= i < j < |entries| ::
      entries[i].priority != entries[j].priority ||
      entries[i].finish <= entries[j].begin || entries[j].finish <= entries[i].begin)
  }

  function Priority(c: Choice): int {
    if c.Active? then c.source.priority else 0
  }

  ghost predicate Best(entries: seq<Entry>, t: int, c: Choice) {
    (c.Active? ==> c.source in entries && Covers(c.source,t)) &&
    (forall e <- entries | Covers(e,t) :: e.priority <= Priority(c))
  }

  ghost predicate Partition(entries: seq<Entry>, start: int, stop: int, parts: seq<Segment>) {
    (if |parts| == 0 then start == stop
     else parts[0].begin == start && parts[|parts|-1].finish == stop) &&
    (forall i | 0 <= i < |parts| ::
      parts[i].begin < parts[i].finish &&
      (i > 0 ==> parts[i-1].finish == parts[i].begin) &&
      (forall t | parts[i].begin <= t < parts[i].finish :: Best(entries, t, parts[i].choice)))
  }

  method Resolve(entries: seq<Entry>, start: int, stop: int) returns (ok: bool, parts: seq<Segment>)
    ensures ok <==> start < stop && Valid(entries)
    ensures !ok ==> parts == []
    ensures ok ==> Partition(entries, start, stop, parts)
  {
    ok, parts := start < stop && Valid(entries), [];
    if !ok { return; }
    var cursor := start;
    while cursor < stop
      invariant start <= cursor <= stop
      invariant Partition(entries, start, cursor, parts)
      decreases stop - cursor
    {
      var c := Winner(entries, cursor);
      var end := Until(entries, cursor, stop, c);
      parts := parts + [Segment(cursor, end, c)];
      cursor := end;
    }
  }

  method Winner(entries: seq<Entry>, t: int) returns (c: Choice)
    requires Valid(entries)
    ensures Best(entries,t,c)
  {
    c := Idle;
    var i := 0;
    while i < |entries|
      invariant 0 <= i <= |entries|
      invariant Best(entries[..i], t, c)
      decreases |entries| - i
    {
      var e := entries[i];
      if Covers(e,t) && e.priority > Priority(c) {
        c := Active(e);
      }
      assert entries[..i+1] == entries[..i] + [e];
      i := i + 1;
    }
    assert entries[..i] == entries;
  }

  method Until(entries: seq<Entry>, t: int, stop: int, c: Choice) returns (end: int)
    requires t < stop && Valid(entries) && Best(entries,t,c)
    ensures t < end <= stop
    ensures forall u | t <= u < end :: Best(entries,u,c)
    ensures end < stop ==> !Best(entries,end,c)
  {
    end := if c.Active? && c.source.finish < stop then c.source.finish else stop;
    var i := 0;
    while i < |entries|
      invariant 0 <= i <= |entries|
      invariant t < end <= stop
      invariant c.Active? ==> end <= c.source.finish
      invariant end < stop ==> !Best(entries,end,c)
      invariant forall e <- entries[..i] | e.priority > Priority(c) :: e.finish <= t || end <= e.begin
      decreases |entries| - i
    {
      var e := entries[i];
      if e.priority > Priority(c) && t < e.begin < end {
        end := e.begin;
        assert Covers(e,end);
      }
      assert entries[..i+1] == entries[..i] + [e];
      i := i + 1;
    }
    assert entries[..i] == entries;
  }

  // Uniqueness holds even if callers supply the entries in a different order.
  lemma UniqueWinner(entries: seq<Entry>, other: seq<Entry>, t: int, a: Choice, b: Choice)
    requires Valid(entries) && Valid(other)
    requires forall e :: e in entries <==> e in other
    requires Best(entries,t,a) && Best(other,t,b)
    ensures a == b
  {
  }

  lemma OverrideIsolation(entries: seq<Entry>, extra: Entry, t: int, c: Choice)
    requires Valid(entries) && Valid(entries + [extra])
    requires !Covers(extra,t)
    ensures Best(entries,t,c) <==> Best(entries + [extra],t,c)
  {
  }

  lemma NoOverlap(entries: seq<Entry>, start: int, stop: int, parts: seq<Segment>, i: int, j: int)
    requires Partition(entries, start, stop, parts)
    requires 0 <= i < j < |parts|
    ensures parts[i].finish <= parts[j].begin
    decreases j - i
  {
    if i + 1 < j {
      NoOverlap(entries, start, stop, parts, i, j-1);
    }
  }
}
