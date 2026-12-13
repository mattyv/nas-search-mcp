(() => {
  "use strict";
  const $ = id => document.getElementById(id);
  const pretty = value => JSON.stringify(value, null, 2);
  const number = value => Number(value.toFixed(4));
  const percent = value => number(value * 100) + "%";
  const stamp = value => new Date(value).toLocaleString();
  let scope = $("scope").value, offset = 0, selected, baseline;

  function node(tag, text, cls) {
    const el = document.createElement(tag);
    if (text !== undefined) el.textContent = text;
    if (cls) el.className = cls;
    return el;
  }
  function group(title, ...children) {
    const el = node("details");
    el.append(node("summary", title), ...children);
    return el;
  }
  function action(fn) {
    return async event => {
      event?.preventDefault();
      if ($("hunch").inert) return;
      $("h-alert").hidden = true;
      $("h-status").textContent = "Loading…";
      $("hunch").inert = true;
      try {
        await fn();
      } catch (err) {
        $("h-alert").textContent = err.message;
        $("h-alert").hidden = false;
        $("h-alert").scrollIntoView({block:"nearest"});
      } finally {
        $("hunch").inert = false;
        $("h-status").textContent = "Scope · " + scope;
      }
    };
  }
  async function api(op, fields = {}) {
    const res = await fetch("/hunch/" + op, {
      method:"POST", headers:{"Content-Type":"application/json"},
      body:JSON.stringify({scope, ...fields}), cache:"no-store"
    });
    const body = await res.json().catch(() => null);
    if (!res.ok || !body) throw Error(body?.error || "Request failed. Check your connection and refresh.");
    return body;
  }
  function button(title, fn, cls = "secondary") {
    const b = node("button", title, cls);
    b.type = "button";
    b.onclick = action(fn);
    return b;
  }
  function tab(name) {
    document.querySelectorAll("[data-tab]").forEach(b => {
      b.setAttribute("aria-pressed", b.dataset.tab === name);
      $(b.dataset.tab).hidden = b.dataset.tab !== name;
    });
  }
  document.querySelectorAll("[data-tab]").forEach(b => b.onclick = action(() => tab(b.dataset.tab)));

  function mark() {
    for (const b of $("h-list").children) {
      if (b.dataset.key) b.setAttribute("aria-current", b.dataset.key === selected);
    }
  }
  function closeDetail() {
    selected = null;
    delete $("detail").dataset.open;
    $("detail").replaceChildren(node("h2", "Evidence and history"), node("p", "Choose a component to inspect its evidence."));
    mark();
  }
  function badge(item) {
    return node("small", "v" + item.version + " · " + item.origin + (item.stale ? " · Stale" : ""), item.stale ? "h-old" : "");
  }
  async function search(start = 0) {
    const page = await api("search", {offset:start, query:$("query").value, stale_only:$("stale").checked});
    offset = start;
    $("prev").disabled = !offset;
    $("next").disabled = !page.more;
    $("keys").replaceChildren();
    $("h-list").replaceChildren();
    if (!page.items?.length) $("h-list").append(node("p", "No matching components."));
    for (const item of page.items || []) {
      const b = button("", () => openDetail(item.key), "h-item");
      b.dataset.key = item.key;
      b.append(node("strong", item.key), badge(item), node("span", item.summary, "muted"));
      $("h-list").append(b);
      $("keys").append(new Option(item.key, item.key));
    }
    mark();
  }
  $("filter").onsubmit = $("stale").onchange = action(() => search());
  $("prev").onclick = action(() => search(offset - 10));
  $("next").onclick = action(() => search(offset + 10));
  $("scope-form").onsubmit = action(async () => {
    scope = $("scope").value.trim();
    if (!scope) { location.reload(); return; }
    closeDetail();
    $("filter").reset();
    $("pair").reset();
    $("simulate").hidden = true;
    $("simulate").reset();
    baseline = null;
    for (const id of ["h-list","keys","scenario","comparison","costs"]) $(id).replaceChildren();
    $("prev").disabled = $("next").disabled = true;
    tab("records");
    await search();
  });

  function beliefs(item) {
    const box = node("div");
    function bar(name, probability) {
      if (!Number.isFinite(probability)) return;
      const line = node("div", undefined, "h-prob");
      const meter = node("progress");
      meter.value = probability;
      meter.setAttribute("aria-label", name);
      line.append(node("b", percent(probability)), " · " + name, meter);
      box.append(line);
    }
    if (item.kind === "rate") {
      const d = item.data;
      bar("Beta(" + d.alpha + ", " + d.beta + ") · " + d.trials + " trials", d.mean);
      box.append(node("small", (item.successes || 0) + " successes · " + (item.failures || 0) + " failures"));
    } else if (Array.isArray(item.data.hypotheses)) {
      for (const h of item.data.hypotheses) {
        if (h?.status === "active" && typeof h.id === "string") bar(h.id, h.posterior);
      }
    }
    return box;
  }
  function links(item, children) {
    const box = node("div", undefined, "h-links");
    const left = node("div"), right = node("div");
    left.append(node("small", "Inputs"));
    right.append(node("small", "Used by"));
    for (const [key, version] of Object.entries(item.inputs || {})) {
      left.append(button(key + " · v" + version, () => openDetail(key)));
    }
    for (const key of children) right.append(button(key, () => openDetail(key)));
    if (!item.inputs || !Object.keys(item.inputs).length) left.append(node("p","None"));
    if (!children.length) right.append(node("p","None"));
    box.append(left, node("span","→ This key →"), right);
    return box;
  }
  function history(rows, target) {
    target.replaceChildren();
    rows.forEach((r, index) => {
      const entry = group("v" + r.version + " · " + stamp(r.updated_at), badge(r),
        node("p", r.summary), node("p", r.source + (r.event ? " · " + r.event : "")),
        beliefs(r), node("pre", pretty({inputs:r.inputs || {}, data:r.data})));
      const prior = rows[index + 1];
      if (r.kind === "rate" && prior) {
        const count = r.data.trials - prior.data.trials;
        const actual = ((r.successes || 0) - (prior.successes || 0)) / count;
        entry.append(node("p", "Previous estimate " + percent(prior.data.mean) +
          " · Observed in this batch " + percent(actual) + " (" + count + " trials)"));
      }
      entry.open = index === 0;
      target.append(entry);
    });
  }
  function field(form, label, name, value, rows) {
    const wrapper = node("label", label);
    const input = node(rows ? "textarea" : "input");
    if (rows) input.rows = rows;
    input.name = name;
    input.required = true;
    input.value = value;
    wrapper.append(input);
    form.append(wrapper);
    return input;
  }
  function correction(item) {
    const form = node("form");
    const summary = field(form,"Summary","summary",item.summary);
    const source = field(form,"Evidence source","source",item.source);
    const data = field(form,"Data (JSON object)","data",pretty(item.data),9);
    const inputs = field(form,"Input keys and versions (JSON object)","inputs",pretty(item.inputs || {}),3);
    const check = node("input");
    check.type = "checkbox";
    const label = node("label",undefined,"h-check");
    label.append(check,"I verified this revision");
    form.append(label,node("p","Saving makes downstream conclusions stale."),node("button","Save revision"));
    form.onsubmit = action(async () => {
      await api("edit",{key:item.key,expected:item.version,summary:summary.value,source:source.value,
        data:JSON.parse(data.value),inputs:JSON.parse(inputs.value),verified:check.checked});
      await openDetail(item.key);
      await search();
    });
    return group("Correct or verify",form);
  }
  function deletion(item) {
    const form = node("form");
    form.append(node("p","This removes every revision from the live store. Existing backups remain."));
    const confirm = field(form,"Type the exact key to confirm","confirm","");
    confirm.autocomplete = "off";
    form.append(node("button","Delete permanently","danger"));
    form.onsubmit = action(async () => {
      await api("delete",{key:item.key,expected:item.version,confirm:confirm.value});
      closeDetail();
      await search();
    });
    return group("Delete this component",form);
  }
  async function openDetail(key) {
    let page = await api("detail",{key});
    const rows = page.items;
    const current = rows[0], children = page.dependents || [];
    selected = key;
    mark();
    const el = $("detail");
    el.dataset.open = "true";
    const list = node("div");
    const more = button("Older revisions", async () => {
      await older();
      history(rows, list);
      more.hidden = !page.more;
    });
    async function older() {
      const next = await api("detail",{key, offset:rows.length});
      if (!next.items?.length || next.items[0].version >= rows.at(-1).version)
        throw Error("History changed. Reopen this component.");
      rows.push(...next.items);
      page = next;
    }
    more.hidden = !page.more;
    const download = button("Export JSON",async () => {
      while (page.more) await older();
      history(rows,list);
      more.hidden = true;
      const link = node("a");
      link.download = "hunch-v" + current.version + ".json";
      link.href = URL.createObjectURL(new Blob([pretty({scope,key,revisions:rows})],{type:"application/json"}));
      link.click();
      setTimeout(() => URL.revokeObjectURL(link.href),30000);
    });
    el.replaceChildren(button("← Back to list",closeDetail),node("h2",key),badge(current),node("p",current.summary));
    if (current.expires_at) el.append(node("p","Expires " + stamp(current.expires_at)));
    if (current.stale) el.append(node("p","Review the latest inputs before reusing this result.","h-old"));
    el.append(links(current,children),download);
    if (current.kind === "component") {
      for (const role of ["snapshot","design"]) el.append(button("Use as " + role, () => {
        clearPlan();
        $(role + "-key").value = key;
        tab("planner");
      }));
      el.append(correction(current));
    } else el.append(node("p","Rates come from observation events. Add new evidence through hunch_observe."));
    el.append(children.length ? node("p","Remove dependent links before deleting this component.") : deletion(current),
      node("h2","Evidence and history"),list,more);
    history(rows,list);
    el.scrollIntoView({block:"start"});
  }

  function renderPlan(target, result, caption) {
    const top = node("div",undefined,"h-result");
    top.append(node("small",caption),node("strong",result.recommendedTest || "Act now"),
      node("p","Act now · " + result.actNow + " · Expected loss " + number(result.expectedLoss)),
      node("span","Perfect information value " + number(result.perfectInformationValue)));
    target.replaceChildren(top);
    for (const t of result.tests) {
      const card = node("div",undefined,"card");
      card.append(node("b",t.test),node("p","Net benefit " + number(t.central.net) +
        " · Worst case " + number(t.robust.net)),node("small","Cost " + t.cost +
        " · " + number(t.bits) + " bits · Yes " + percent(t.yesProbability)),
        node("p","If yes → " + t.central.ifYes + " · If no → " + t.central.ifNo));
      if (t.robust.ifYes !== t.central.ifYes || t.robust.ifNo !== t.central.ifNo)
        card.append(node("p","Robust policy · Yes → " + t.robust.ifYes + " · No → " + t.robust.ifNo));
      target.append(card);
    }
  }
  function costs(design) {
    $("costs").replaceChildren();
    for (const [name,test] of Object.entries(design.tests)) {
      const input = field($("costs"),name + " · cost","cost",test.cost);
      input.type = "number";
      input.min = "0";
      input.step = "any";
      input.oninput = () => {
        $("scenario").replaceChildren();
        if (!input.validity.valid) return;
        design.tests[name].cost = input.valueAsNumber;
        $("design").value = pretty(design);
      };
    }
  }
  function reset() {
    $("snapshot").value = pretty(baseline.snapshot);
    $("design").value = pretty(baseline.design);
    costs(JSON.parse($("design").value));
    $("scenario").replaceChildren();
    $("simulate").hidden = false;
  }
  $("design").oninput = () => $("costs").replaceChildren();
  $("simulate").oninput = () => $("scenario").replaceChildren();
  $("reset").onclick = reset;
  $("simulate").onsubmit = action(async () => {
    const snapshot = JSON.parse($("snapshot").value), design = JSON.parse($("design").value);
    const {result} = await api("simulate",{snapshot,design});
    costs(design);
    renderPlan($("scenario"),result,"Simulation · unsaved");
    $("scenario").scrollIntoView({block:"nearest"});
  });
  function clearPlan() {
    $("comparison").replaceChildren();
    $("simulate").hidden = true;
    baseline = null;
  }
  $("pair").oninput = clearPlan;
  $("pair").onsubmit = action(async () => {
    clearPlan();
    baseline = await api("investigate",{key:$("snapshot-key").value,designKey:$("design-key").value});
    const versions = Object.entries(baseline.plan.inputs).map(([k,v]) => k + " v" + v);
    renderPlan($("comparison"),baseline.plan.result,versions.join(" · "));
    reset();
  });
  $("example").onclick = action(async () => {
    clearPlan();
    baseline = (await api("schema")).examples;
    const {result} = await api("simulate",baseline);
    renderPlan($("comparison"),result,"Deployment example");
    reset();
  });
  $("test").onclick = action(async () => {
    $("report").replaceChildren();
    const report = await api("self-test");
    renderPlan($("report"),report.result,report.ok ? "Passed · no writes" : "Failed · no writes");
    $("report").append(node("p",report.explanation),group("Expected results",node("pre",pretty(report.expected))));
  });
  $("schema").ontoggle = action(async () => {
    if ($("schema").open) $("schema").querySelector("pre").textContent = pretty(await api("schema"));
  });
  action(() => search())();
})();
