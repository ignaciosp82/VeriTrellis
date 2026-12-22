(() => {
  "use strict";
  const el = (id) => document.getElementById(id);
  const { pilots = [], ...report } = JSON.parse(el("data").textContent);
  const requirements = report.requirements;
  const summary = report.summary;
  const criteria = requirements.flatMap((a) =>
    a.criteria.map((c) => {
      const evidence = [...c.evidence_history, ...c.manual_history];
      let reason = "";
      if (c.state === "PENDING") {
        if (c.manual) reason = "Revisión manual";
        else if (!c.checks?.length) reason = "Sin prueba vinculada";
        else if (c.missing_profile) reason = "Sin perfil configurado";
        else reason = "Revisar ejecución";
      }
      return { a, c, evidence, reason };
    }),
  );
  const evidence = criteria.flatMap((row) =>
    row.evidence.map((e) => ({ ...row, e })),
  );
  const labels = {
    test: "Test", analysis: "Análisis", documentation: "Documentación",
    infrastructure: "Infraestructura", artifact: "Artefacto", receipt: "Registro externo",
    manual: "Revisión manual", unclassified: "Sin clasificar", unknown: "Desconocido",
    local: "Local", docker: "Docker", "github-actions": "GitHub Actions",
    "gitlab-ci": "GitLab CI", external: "Externo", human: "Persona",
    direct: "Ejecución directa", recorded: "Validación de registro", review: "Revisión humana",
    current: "Actual", stale: "Obsoleta", historical: "Histórica", reused: "Reutilizada",
    RECORDED: "Registrado", COMPARED: "Comparado",
    VERIFIED: "Verificado",
    PENDING: "Pendiente",
    FAILED: "Fallido",
    PARTIALLY_VERIFIED: "Parcial",
    NEEDS_REVIEW: "Por revisar",
    PASSED: "Superado",
    INDETERMINATE: "Indeterminado",
    ERROR: "Error",
    SKIPPED: "Omitido",
    TIMEOUT: "Tiempo agotado",
  };
  const colors = {
    VERIFIED: "#11a389",
    PENDING: "#efa938",
    FAILED: "#da6175",
    NEEDS_REVIEW: "#ccd6e2",
    PARTIALLY_VERIFIED: "#6787c9",
  };
  const names = ["Resumen", "Requisitos", "Evidencias"];
  if (pilots.length) names.push("Pilotos CI");
  const titles = [
    "Informe de verificación",
    "Requisitos",
    "Evidencias de verificación",
    "Pilotos de integración continua",
  ];
  let tab = 0,
    visible = [],
    expanded = false;
  const escapeText = (value) =>
    String(value ?? "").replace(
      /[&<>"']/g,
      (x) =>
        ({
          "&": "&amp;",
          "<": "&lt;",
          ">": "&gt;",
          '"': "&quot;",
          "'": "&#39;",
        })[x],
    );
  // All substitutions are escaped unless they come from this tagged template.
  class Markup extends String {}
  function html(parts, ...values) {
    const safe = (value) =>
      value instanceof Markup
        ? value
        : Array.isArray(value)
          ? value.map(safe).join("")
          : escapeText(value);
    return new Markup(
      parts.reduce(
        (text, part, i) =>
          text + part + (i < values.length ? safe(values[i]) : ""),
        "",
      ),
    );
  }
  function badge(state) {
    const tone = ["VERIFIED", "PASSED"].includes(state)
      ? "ok"
      : ["FAILED", "ERROR", "TIMEOUT"].includes(state)
        ? "bad"
        : "warn";
    return html`<span class="pill ${tone}">${labels[state] || state}</span>`;
  }
  function options(id, label, values) {
    el(id).replaceChildren(
      new Option(label, ""),
      ...values.map((v) => new Option(labels[v] || v, v)),
    );
  }
  const facets = ["evidence_type", "origin", "method", "freshness"];
  const facetNames = ["Tipo", "Origen", "Método", "Vigencia"];
  facets.forEach((key, index) => {
    const values = [...new Set(evidence.map(({ e }) => e[key]))].sort();
    options(key, facetNames[index] + " · Todos", values);
  });
  const sources = [...new Set(requirements.map((a) => a.source))].sort();
  options("source", "Todas las especificaciones", sources);
  for (const option of [...el("source").options].slice(1))
    option.textContent = option.value
      .replace(/^openspec\/specs\//, "")
      .replace(/\/spec\.md$/, "");
  const pending = new Map();
  for (const { reason } of criteria)
    if (reason) pending.set(reason, (pending.get(reason) || 0) + 1);
  function dashboard() {
    const counts = summary.criterion_states,
      req = summary.requirement_states;
    const pct = (value) =>
      criteria.length ? (100 * value) / criteria.length : 0;
    const green = pct(counts.VERIFIED);
    const mixed = summary.mixed_support_criteria;
    const direct = summary.direct_test_criteria - mixed;
    const external = summary.external_or_manual_criteria - mixed;
    const other = counts.VERIFIED - direct - external - mixed;
    const support = (label, n) => n ? html`<div class="support">
      <strong>${n}</strong>
      <div>${label}<small>${(n / counts.VERIFIED).toLocaleString("es-ES", { style: "percent", maximumFractionDigits: 1 })} de los verificados</small></div></div>` : "";
    const fill = criteria.length
      ? `conic-gradient(#11a389 ${green}%,#efa938 0 ${green + pct(counts.PENDING)}%,#da6175 0)`
      : "#e8edf2";
    const states = ["VERIFIED", "PARTIALLY_VERIFIED", "NEEDS_REVIEW", "FAILED"];
    return html`<div class="cards">
      <section class="box">
        <h3>Criterios de aceptación</h3>
        <div class="flex" style="gap:22px">
          <div class="ring" style="background:${fill}">
            <div class="hole">
              <span class="big"
                >${criteria.length ? green.toLocaleString("es-ES", { maximumFractionDigits: 1 }) + "%" : "—"}</span
              ><small>de ${criteria.length}</small>
            </div>
          </div>
          <div class="legend">
            ${["VERIFIED", "PENDING", "FAILED"].map((s) => html`<button data-state="${s}"><span class="dot" style="--color:${colors[s]}"></span>${labels[s]}s<b>${counts[s]}</b></button>`)}
          </div>
        </div>
      </section>
      <section class="box">
        <h3>Requisitos verificados</h3>
        <span class="big">${req.VERIFIED}</span> de ${requirements.length}
        <div class="bar">
          ${states.map((s) => html`<i style="width:${(100 * req[s]) / (requirements.length || 1)}%;--color:${colors[s]}"></i>`)}
        </div>
        ${states
          .slice(1)
          .filter((s) => s !== "FAILED" || req[s])
          .map(
            (s) =>
              html`<div class="line">
                <span class="dot" style="--color:${colors[s]}"></span
                >${s === "NEEDS_REVIEW" ? labels[s] : labels[s] === "Parcial" ? "Parcialmente verificados" : "Fallidos"}<b
                  >${req[s]}</b
                >
              </div>`,
          )}
      </section>
      <section class="box legend action">
        <h3>
          Acciones pendientes <span class="pill warn">${counts.PENDING}</span>
        </h3>
        ${pending.size ? [...pending].sort((a, b) => b[1] - a[1]).map(([why, count]) => html`<button data-kind="${why}">${why}<b>${count}</b></button>`) : "Sin criterios pendientes"}
      </section>
    </div>
    ${counts.VERIFIED ? html`<section class="box coverage">
      <h3>Criterios verificados · ${counts.VERIFIED} en total</h3>
      <div class="support-grid">
        ${support("Con tests directos", direct)}
        ${support("Con evidencia externa o manual", external)}
        ${support("Con tests y evidencia externa o manual", mixed)}
        ${support("Con otras comprobaciones", other)}
      </div>
    </section>` : ""}`;
  }
  function distribution() {
    const types = Object.entries(summary.current_evidence_types);
    const total = types.reduce((sum, [, count]) => sum + count, 0);
    return html`<section class="box coverage">
      <h3>Registros de evidencia vigentes · ${total}</h3>
      <p>Un criterio puede tener varios registros. Selecciona un tipo para ver sus evidencias vigentes.</p>
      <div class="flex distribution">
        ${types.sort((a,b) => b[1]-a[1]).map(([key,n]) =>
          html`<button data-type="${key}">${labels[key] || key} · ${n}</button>`)}
      </div>
    </section>`;
  }
  function scanDetail(scan) {
    if (scan.error) return html`<p>Escaneo incompleto · ${scan.error}</p>`;
    const count = (n, one, many) => n + " " + (n === 1 ? one : many);
    if (scan.go) {
      const uncalled = scan.go.not_called || [];
      return html`<p>govulncheck ${scan.go.scanner_version} · ${scan.go.module} · ${count(scan.packages, "módulo", "módulos")} · ${count(scan.violations, "símbolo vulnerable llamado", "símbolos vulnerables llamados")} · base de datos del ${scan.go.db_last_modified}</p>
      <ul>${scan.findings.map((f) => html`<li>${f.package} ${f.version} · ${f.advisory} · ${f.symbol} llamado desde ${f.caller}${f.fixed_version ? " · corregido en " + f.fixed_version : ""}</li>`)}</ul>
      ${uncalled.length ? html`<p>Sin llamadas · ${uncalled.join(", ")}</p>` : ""}`;
    }
    return html`<p>Escaneo · ${count(scan.packages, "paquete", "paquetes")} · ${count(scan.findings.length, "hallazgo", "hallazgos")} · ${scan.violations} desde ${scan.minimum_severity}</p>
      <ul>${scan.findings.map((f) => html`<li>${f.package} ${f.version} · ${f.advisory} · ${f.severity}</li>`)}</ul>`;
  }
  function mutationDetail(m) {
    const names = { Survived: "Sobrevive", NoCoverage: "Sin cobertura", RuntimeError: "Error de ejecución", Pending: "Pendiente", Timeout: "Tiempo agotado" };
    const more = (mutant) => mutant.test_count > mutant.tests.length ? " y " + (mutant.test_count - mutant.tests.length) + " más" : "";
    const others = [[m.timeout, "con tiempo agotado"], [m.runtime_error, "con error de ejecución"], [m.compile_error, "con error de compilación"], [m.ignored, "ignoradas"], [m.pending, "pendientes"]].filter(([n]) => n).map(([n, label]) => " · " + label + " " + n).join("");
    return html`${m.files ? html`<p>Mutaciones · ${m.score === null ? "puntuación desconocida" : m.score.toFixed(2) + "%"} (mínimo ${m.minimum_score}%) · eliminadas ${m.killed} · supervivientes ${m.survived} · sin cobertura ${m.no_coverage}${others}${m.tool ? " · " + m.tool + " " + (m.tool_version || "") : ""}</p>` : ""}
      ${m.error ? html`<p>Informe de mutación no concluyente · ${m.error}</p>` : ""}
      <ul>${m.mutants.map((x) => html`<li>${names[x.status] || x.status} · ${x.file}:${x.line}:${x.column} · ${x.mutator}${x.replacement ? " → " + x.replacement : ""}${x.tests ? " · cubierta por " + x.tests.join(", ") + more(x) : ""}</li>`)}</ul>
      ${m.omitted ? html`<p>${m.omitted} mutaciones más sin listar</p>` : ""}`;
  }
  function details({ a, c, evidence, reason, e }) {
    const tasks = [...(a.tasks || []), ...(c.tasks || [])];
    return html`<div class="detail">
      <code>${a.source}#L${c.line}</code>
      <p class="description">${c.body}</p>
      ${tasks.map((t) => html`<p>Tarea · ${t.id} · ${t.title} · ${t.files?.join(", ")}</p>`)}
      <p>${[...(a.files || []), ...(c.files || [])].join(", ")}</p>
      <strong>${reason}</strong>
      ${(c.checks || []).map((t) => html`<p><code>${t.selector}</code></p>`)}
      ${(e ? [e] : evidence).map(
        (item) =>
          html`<h3>
              <a href="#${item.anchor}">Evidencia #${item.id}</a> ·
              ${badge(item.result)}${item.failure_kind ? " (" + item.failure_kind + ")" : ""} · ${facets.map((key) => labels[item[key]] || item[key]).join(" · ")}
            </h3>
            <p>
              ${item.author ? item.author + " · " + item.description : item.profile + " · " + item.duration_ms + " ms · Salida " + (item.exit_code ?? "—")}
            </p>
            <p>${item.recorded_at || item.recorded} · ${item.revision}</p>
            ${item.scan ? scanDetail(item.scan) : ""}
            ${item.mutation ? mutationDetail(item.mutation) : ""}`,
      )}
    </div>`;
  }
  function row(item) {
    const { a, c, e, children, state, reason } = item;
    const localID = a.id.startsWith(a.source + "#") ? a.id.slice(a.source.length + 1) : a.id;
    const id = e ? "#" + e.id : c ? c.id : localID;
    const title = e ? e.selector || e.author : c ? c.title : a.title;
    const sub = e
      ? c.id + " · " + labels[e.evidence_type] + " · " + labels[e.origin] + " · " + labels[e.freshness] +
        (e.imported_from ? " · Importada de " + e.imported_from : "") + " · " + c.title
      : c
        ? localID + " · " + a.title
        : a.source;
    const info = e
      ? e.author
        ? "Manual"
        : e.duration_ms + " ms"
      : c
        ? reason || (item.evidence.length === 1 ? "1 registro" : item.evidence.length + " registros")
        : !a.criteria.length ? "Sin criterios" : a.criteria.filter((y) => y.state === "VERIFIED").length +
          " de " +
          a.criteria.length;
    return html`<details ${expanded ? "open" : ""}>
      <summary class="row">
        <span class="id" title="${a.id}">${id}</span
        ><span class="title">${title}<small>${sub}</small></span
        ><span class="sub">${info}</span><span>${badge(state)}</span>
      </summary>
      ${
        children ? html`<div class="detail">
            <code>${a.id} · ${a.source}#L${a.line}</code>
            ${a.body ? html`<p class="description">${a.body}</p>` : ""}
            ${!a.criteria.length ? "El documento no vincula criterios explícitos a este requisito." : ""}
          </div>` : ""
      }
      ${
        children
          ? children.map(
              (y) =>
                html`<div class="section">
                    ${y.c.id} · ${y.c.title}${badge(y.c.state)}
                  </div>
                  ${details(y)}`,
            )
          : details(item)
      }
    </details>`;
  }

  function render() {
    if (tab === 3) return;
    const term = el("q").value.trim().toLowerCase(),
      state = el("state").value,
      source = el("source").value,
      kind = el("kind").value;
    const active = facets.filter((key) => el(key).value);
    const accepts = (item) => active.every((key) =>
      key === "freshness" && el(key).value === "selected" ? item.current : item[key] === el(key).value);
    const matches = (tab === 2 ? evidence : criteria).filter(
      ({ a, c, e, evidence, reason }) => {
        if (source && a.source !== source) return false;
        if (active.length && !(e ? accepts(e) : evidence.some(accepts))) return false;
        if (kind === "with" ? !evidence.length : kind && kind !== reason)
          return false;
        return (
          !term ||
          JSON.stringify([
            a.id,
            a.title,
            a.body,
            a.source,
            a.tasks,
            a.files,
            c.id,
            c.title,
            c.body,
            c.files,
            c.tasks,
            e || c,
          ])
            .toLowerCase()
            .includes(term)
        );
      },
    ).map((item) => active.length ? { ...item, evidence: item.evidence.filter(accepts) } : item);
    if (tab === 1) {
      const groups = new Map();
      for (const item of matches) {
        if (!groups.has(item.a)) groups.set(item.a, []);
        groups.get(item.a).push(item);
      }
      visible = requirements
        .filter(
          (a) =>
            groups.has(a) ||
            (!a.criteria.length &&
              !active.length &&
              (!term || JSON.stringify([a.id, a.title, a.source, a.body]).toLowerCase().includes(term)) &&
              !kind &&
              (!source || source === a.source)),
        )
        .map((a) => ({ a, children: groups.get(a) || [], state: a.state }));
    } else
      visible = matches.map((item) => ({
        ...item,
        state: item.e?.result || item.c.state,
      }));
    if (state) visible = visible.filter((x) => x.state === state);
    el("count").textContent =
      visible.length + " de " + [criteria, requirements, evidence][tab].length;
    el("expand").textContent = expanded ? "Contraer todo" : "Desplegar todo";
    el("rows").innerHTML = html`<div class="row labels">
        <span>${["ID", "ID", "Evidencia"][tab]}</span
        ><span
          >${["Criterio / Requisito", "Requisito", "Prueba / Criterio"][tab]}</span
        ><span>${["Evidencia", "Criterios verificados", "Duración"][tab]}</span
        ><span>Estado</span>
      </div>
      ${visible.length ? visible.map(row) : html`<div class="section">Sin resultados. Prueba a cambiar los filtros.</div>`}`;
  }
  function reset() {
    for (const key of ["q", "source", "state", "kind", ...facets]) el(key).value = "";
  }
  function show(index) {
    tab = index;
    expanded = false;
    el("heading").textContent = titles[index];
    el("nav").innerHTML =
      html`${names.map((name, i) => html`<button data-tab="${i}" aria-current="${index === i}">${name}</button>`)}`;
    el("dash").innerHTML =
      index === 0
        ? dashboard()
        : index === 3
          ? html`<p>
                Resultados independientes de la verificación del proyecto.
              </p>
              <div class="pilot">
                ${pilots.map(
                  (p) =>
                    html`<section class="box">
                      <h3>${p.title} ${badge(p.result)}</h3>
                      <p>${p.detail}</p>
                    </section>`,
                )}
              </div>`
          : index === 2 ? distribution() : "";
    el("sheet").hidden = el("csv").hidden = index === 3;
    // The server renders the trend chart, so it needs no data handling here.
    if (el("trendBox")) el("trendBox").hidden = index !== 0;
    el("caption").textContent = [
      "Criterios",
      "Requisitos por especificación",
      "Evidencias",
      "",
    ][index];
    options(
      "state",
      "Todos los estados",
      index === 2
        ? [...new Set(evidence.map((x) => x.e.result))]
        : Object.keys(
            index === 1 ? summary.requirement_states : summary.criterion_states,
          ),
    );
    options("kind", "Toda la evidencia", ["with", ...pending.keys()]);
    el("kind").options[1].textContent = "Con evidencia";
    el("kind").hidden = index === 2;
    reset();
    render();
  }
  el("dashboard").addEventListener("click", (ev) => {
    const b = ev.target.closest("button");
    if (!b) return;
    if (b.dataset.tab) show(Number(b.dataset.tab));
    if (b.dataset.type) {
      show(2);
      el("evidence_type").value = b.dataset.type;
      el("freshness").value = "selected";
      render();
    }
    if (b.dataset.kind || b.dataset.state) {
      reset();
      el("kind").value = b.dataset.kind || "";
      el("state").value = b.dataset.state || "";
      render();
      el("sheet").scrollIntoView();
    }
  });
  el("q").oninput = render;
  el("freshness").add(new Option("Vigentes (incluye reutilizadas)", "selected"));
  for (const key of ["state", "source", "kind", ...facets]) el(key).onchange = render;
  el("clear").onclick = () => {
    reset();
    render();
  };
  el("expand").onclick = () => {
    expanded = !expanded;
    render();
  };
  function download(name, type, content) {
    const a = document.createElement("a");
    a.href = URL.createObjectURL(new Blob([content], { type }));
    a.download = name;
    a.click();
    setTimeout(() => URL.revokeObjectURL(a.href), 1000);
  }
  el("json").onclick = () =>
    download(
      tab === 3 ? "pilots.json" : "report.json",
      "application/json",
      JSON.stringify(tab === 3 ? pilots : report, null, 2),
    );
  function csvCell(value) {
    const text = String(value ?? "")
      .replace(/^(?=\s*[=+@-])/, "'")
      .replaceAll('"', '""');
    return '"' + text + '"';
  }
  el("csv").onclick = () => {
    const rows = [
      [
        "Requisito",
        "Título",
        "Especificación",
        "Criterio",
        "Escenario",
        "Estado",
        "Prueba",
        "Evidencia",
        "Duración ms",
        "Pendiente",
        ...facetNames,
      ],
    ];
    for (const { a, c, e, state, reason, evidence } of visible)
      rows.push([
        a.id,
        a.title,
        a.source,
        c?.id,
        c?.title,
        state,
        e?.selector || c?.checks?.map((t) => t.selector).join(", "),
        e?.id || evidence?.map((t) => t.id).join(", "),
        e?.duration_ms,
        reason,
        ...facets.map((key) => [...new Set((e ? [e] : evidence || []).map((item) => labels[item[key]] || item[key]))].join(", ")),
      ]);
    download(
      names[tab] + ".csv",
      "text/csv;charset=utf-8",
      "\ufeff" + rows.map((row) => row.map(csvCell).join(";")).join("\r\n"),
    );
  };
  function navigate() {
    const target = document.getElementById(location.hash.slice(1));
    const full =
      target && (target === el("full") || el("full").contains(target));
    el("dashboard").hidden = !!full;
    el("full").hidden = !full;
    el("back").hidden = false;
    if (full) target.scrollIntoView();
    else window.scrollTo(0, 0);
  }
  el("fullButton").onclick = () => (location.hash = "full");
  el("back").onclick = () => (location.hash = "");
  window.addEventListener("hashchange", navigate);
  show(0);
  navigate();
})();
