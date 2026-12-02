"use strict";
const el = (id) => document.getElementById(id);
let run,
  step = 0,
  selected = null,
  timer = null,
  version = 0,
  parents = new Map();
const colours = ["#78e2ca", "#ffba81", "#cbcaf6"];
const family = (n) => (n === 0 ? "A" : n === 1 ? "B" : "F" + (n + 1));
const colour = (p) => colours[Math.min(p.family, 2)];
const format = (n) => (n == null ? "—" : n.toFixed(3));

function surface(id) {
  const c = el(id),
    w = c.clientWidth,
    h = c.clientHeight,
    d = window.devicePixelRatio || 1;
  if (c.width !== Math.round(w * d) || c.height !== Math.round(h * d)) {
    c.width = Math.round(w * d);
    c.height = Math.round(h * d);
  }
  const ctx = c.getContext("2d");
  ctx.setTransform(d, 0, 0, d, 0, 0);
  ctx.clearRect(0, 0, w, h);
  return { ctx, w, h };
}
const radius = (mass, w, h) => Math.max(4, Math.min(w, h) * 0.041 * Math.sqrt(mass / 5));
function field(frame) {
  const { ctx: g, w, h } = surface("field");
  const light = g.createRadialGradient(w * 0.48, h * 0.5, 0, w * 0.48, h * 0.5, w * 0.8);
  light.addColorStop(0, "#204750");
  light.addColorStop(1, "#091d24");
  g.fillStyle = light;
  g.fillRect(0, 0, w, h);
  if (run.inputs.profile >= 3) {
    const sign = run.inputs.profile === 4 && step >= 80 ? -1 : 1;
    for (let i = 0; i < 80; i++) {
      const shift = sign * Math.sin((2 * Math.PI * (i + 0.5)) / 80);
      g.fillStyle =
        shift > 0 ? "rgba(91,192,168," + shift * 0.32 + ")" : "rgba(0,12,22," + -shift * 0.62 + ")";
      g.fillRect((i * w) / 80, 0, w / 80 + 1, h);
    }
  }
  g.strokeStyle = "#86b9ae20";
  g.lineWidth = 1;
  for (let i = 1; i < 10; i++) {
    g.beginPath();
    g.moveTo((w * i) / 10, 0);
    g.lineTo((w * i) / 10, h);
    g.stroke();
    g.beginPath();
    g.moveTo(0, (h * i) / 10);
    g.lineTo(w, (h * i) / 10);
    g.stroke();
  }
  // Fine specks indicate the soluble pool. Only the outlined gels are tracked particles.
  g.fillStyle = "#a6e2d670";
  for (let i = 0; i < Math.round(2 * frame.free); i++) {
    const x = (i * 0.618034 + 0.0014 * step * Math.sin(i + 1) + 2) % 1;
    const y = (i * 0.754878 + 0.0009 * step * Math.cos(i + 1) + 2) % 1;
    g.fillRect(x * w, y * h, 1.4, 1.4);
  }
  if (selected !== null) {
    g.strokeStyle = "#eaf7ed9c";
    g.lineWidth = 1.2;
    g.setLineDash([3, 3]);
    g.beginPath();
    let last = null;
    for (let i = Math.max(0, step - 40); i <= step; i++) {
      const p = run.frames[i].particles.find((p) => p.id === selected);
      if (!p) {
        last = null;
        continue;
      }
      if (!last || Math.abs(last.x - p.x) > 0.5 || Math.abs(last.y - p.y) > 0.5) g.moveTo(p.x * w, p.y * h);
      else g.lineTo(p.x * w, p.y * h);
      last = p;
    }
    g.stroke();
    g.setLineDash([]);
  }
  for (const p of frame.particles) {
    const x = p.x * w,
      y = p.y * h,
      r = radius(p.mass, w, h),
      ink = colour(p);
    g.save();
    g.translate(x, y);
    g.beginPath();
    for (let i = 0; i <= 60; i++) {
      const a = (i / 60) * 2 * Math.PI;
      const shape = r * (1 + 0.11 * Math.cos(3 * a + p.id) + 0.07 * Math.sin(5 * a + p.id * 0.7));
      const px = shape * Math.cos(a),
        py = shape * Math.sin(a);
      if (i) g.lineTo(px, py);
      else g.moveTo(px, py);
    }
    g.closePath();
    const glow = g.createRadialGradient(-r * 0.25, -r * 0.25, 0, 0, 0, r * 1.25);
    glow.addColorStop(0, ink + "a8");
    glow.addColorStop(0.68, ink + "45");
    glow.addColorStop(1, ink + "08");
    g.fillStyle = glow;
    g.fill();
    g.strokeStyle = ink;
    g.lineWidth = 1.4;
    g.stroke();
    g.fillStyle = ink;
    for (let i = 0; i < 2 + Math.round(10 * p.packing); i++) {
      const a = i * 2.39996 + p.id,
        rad = r * 0.72 * Math.sqrt((i + 0.5) / (2 + Math.round(10 * p.packing)));
      g.beginPath();
      g.arc(Math.cos(a) * rad, Math.sin(a) * rad, 1.05, 0, 2 * Math.PI);
      g.fill();
    }
    if (p.id === selected) {
      g.strokeStyle = "#f8fff8";
      g.beginPath();
      g.arc(0, 0, r * 1.38, 0, 2 * Math.PI);
      g.stroke();
      g.fillStyle = "#f4fff4";
      g.font = "12px Consolas, monospace";
      g.fillText("#" + p.id, r + 5, -r);
    }
    g.restore();
  }
}
function chart() {
  const { ctx: g, w, h } = surface("chart"),
    left = 32,
    right = w - 8,
    top = 8,
    bottom = h - 17;
  const px = (i) => left + ((right - left) * i) / run.steps,
    py = (q) => top + ((bottom - top) * (1 - q)) / 2;
  g.font = "10px Consolas, monospace";
  g.fillStyle = "#496463";
  g.strokeStyle = "#d6ddd4";
  for (const v of [-1, 0, 1]) {
    g.beginPath();
    g.moveTo(left, py(v));
    g.lineTo(right, py(v));
    g.stroke();
    g.fillText(v, 8, Math.min(h - 15, py(v) + 4));
  }
  g.fillText("0", left, h - 2);
  g.fillText(run.steps, right - 18, h - 2);
  for (const [key, c, dash] of [
    ["contrast", "#007564", []],
    ["passive", "#835b36", [5, 4]],
  ]) {
    g.beginPath();
    g.strokeStyle = c;
    g.lineWidth = 2;
    g.setLineDash(dash);
    let open = false;
    for (const f of run.frames) {
      if (f.excess == null) {
        open = false;
        continue;
      }
      if (open) g.lineTo(px(f.step), py(f[key]));
      else g.moveTo(px(f.step), py(f[key]));
      open = true;
    }
    g.stroke();
  }
  g.setLineDash([]);
  g.strokeStyle = "#62797a";
  g.lineWidth = 1;
  g.beginPath();
  g.moveTo(px(step), top);
  g.lineTo(px(step), bottom);
  g.stroke();
}
function cameraField(frame) {
  const { ctx: g, w, h } = surface("field");
  g.fillStyle = "#091d24";
  g.fillRect(0, 0, w, h);
  const [width, height] = run.observation.field_um;
  const scale = Math.min((w - 26) / width, (h - 46) / height);
  const x = (w - width * scale) / 2,
    y = (h - height * scale) / 2;
  g.strokeStyle = "#678686";
  g.strokeRect(x, y, width * scale, height * scale);
  if (frame.spots === null) {
    g.fillStyle = "#d2e3dc";
    g.textAlign = "center";
    g.font = "14px sans-serif";
    g.fillText("No exposure at this step", w / 2, h / 2);
    g.textAlign = "left";
    return;
  }
  for (const spot of frame.spots) {
    g.beginPath();
    g.arc(x + scale * spot.x_um, y + scale * spot.y_um, (scale * spot.diameter_um) / 2, 0, 2 * Math.PI);
    g.fillStyle = "#b6d2cb";
    g.fill();
  }
  g.fillStyle = "#d2e3dc";
  g.fillRect(x + 5, y + height * scale - 8, 5 * scale, 2);
  g.font = "11px sans-serif";
  g.fillText("5 µm", x + 5, y + height * scale - 12);
}
function render() {
  if (!run) return;
  const f = run.frames[step],
    pick = el("particle");
  if (!f.particles.some((p) => p.id === selected)) selected = null;
  pick.replaceChildren(
    new Option("Choose a particle", ""),
    ...f.particles.map((p) => new Option(family(p.family) + " · #" + p.id, p.id)),
  );
  pick.value = selected === null ? "" : selected;
  const p = f.particles.find((p) => p.id === selected);
  if (p) {
    const path = [];
    for (let id = p.id; id != null; id = parents.get(id)) path.unshift("#" + id);
    el("detail").textContent =
      path.join(" → ") +
      " · founder material " +
      ((100 * p.tracer) / p.mass).toFixed(1) +
      "% · packing " +
      p.packing.toFixed(2);
  } else el("detail").textContent = "Select a gel to inspect its track.";
  el("stamp").textContent =
    f.particles.length +
    " gels · " +
    (100 - f.free).toFixed(1) +
    "% bound · ions " +
    f.ions.toFixed(2) +
    " · shear " +
    f.shear.toFixed(2);
  el("clock").textContent = step + " / " + run.steps;
  el("time").value = step;
  const useCamera = el("view-mode").value === "camera";
  el("family-key").hidden = el("inspector").hidden = useCamera;
  if (useCamera) {
    const camera = run.observation.frames[step];
    el("stamp").textContent =
      camera.spots === null ? "Between exposures" : camera.spots.length + " resolved detections";
    cameraField(camera);
  } else field(f);
  chart();
}
function stop() {
  if (timer !== null) clearInterval(timer);
  timer = null;
  el("play").textContent = "▶ Play";
}
function endpoint() {
  const s = run.summary,
    eligible = Boolean(s.eligible);
  const [a, b] = run.founder_packing;
  el("verdict").textContent = eligible
    ? s.qualified_excess >= run.target
      ? "The family difference exceeds the passive control in its original direction."
      : "The family difference falls short of the 0.20 excess target."
    : a != null && a === b
      ? "Both founders had the same initial packing. No difference to follow."
      : "Insufficient history for a two-family comparison.";
  el("observed").textContent = format(eligible ? s.qualified_contrast : null);
  el("control").textContent = format(eligible ? s.passive_reference : null);
  const obs = run.observation,
    audit = obs.frames[run.steps].readout;
  el("audit-bulk").textContent = format(audit.bulk);
  el("audit-core").textContent = format(audit.core);
  el("audit-fresh").textContent = format(audit.fresh_excess);
  el("audit-count").textContent =
    "Eligible in both worlds: A " +
    audit.counts[0] +
    ", B " +
    audit.counts[1] +
    ". Signal weight of protected material: " +
    obs.conditions.core_weight +
    "×.";
  el("camera-result").textContent =
    obs.bracketed +
    " of " +
    obs.splits +
    " simulated breakups bracketed. " +
    obs.resolved +
    " of " +
    obs.possible +
    " particle appearances resolved across " +
    obs.exposures +
    " exposures.";
  el("size-reference").textContent =
    "Equilibrium reference diameter " +
    obs.reference_um.toFixed(1) +
    " µm at " +
    obs.conditions.temperature +
    " °C, pH " +
    obs.conditions.ph +
    ". Within-study held-out error: mean " + obs.size_check.mae_um.toFixed(2) +
    " µm, largest " + obs.size_check.worst.error.toFixed(2) + " µm.";
  el("excess").textContent = format(eligible ? s.qualified_excess : null);
  el("sample").textContent =
    "Founder packing: A " +
    format(a) +
    ", B " +
    format(b) +
    " · At step " +
    run.steps +
    ": eligible A " +
    s.eligible_a +
    ", B " +
    s.eligible_b +
    " · " +
    s.splits +
    " splits";
}
async function loadRun() {
  const request = ++version,
    params = new URLSearchParams(new FormData(el("settings")));
  stop();
  el("status").textContent = "Computing…";
  el("export").disabled = true;
  try {
    const response = await fetch("/run?" + params);
    if (!response.ok) throw Error("Check the controls and run again.");
    const data = await response.json();
    if (request !== version) return;
    const first = !run;
    run = data;
    if (el("view-mode").value === "camera") params.set("view", "camera");
    history.replaceState(null, "", "?" + params.toString());
    step = first ? 80 : Math.min(step, run.steps);
    selected = null;
    parents = new Map();
    for (const event of run.events)
      if (event.kind === "split") for (const child of event.children) parents.set(child, event.id);
    el("time").disabled = el("play").disabled = el("export").disabled = false;
    el("export-camera").disabled = false;
    el("status").textContent = "Showing seed " + run.inputs.seed + " · " + run.profiles[run.inputs.profile];
    render();
    endpoint();
  } catch (error) {
    if (request === version) {
      el("status").textContent = "Run failed. " + error.message;
      el("export").disabled = !run;
    }
  }
}
el("settings").addEventListener("submit", (e) => {
  e.preventDefault();
  loadRun();
});
el("settings").addEventListener("input", (e) => {
  if (e.target.type === "range")
    e.target.parentElement.querySelector("output").value = Number(e.target.value).toFixed(2);
  version++;
  el("export").disabled = !run;
  el("status").textContent = "Changed conditions · run to apply.";
});
el("time").addEventListener("input", (e) => {
  stop();
  step = Number(e.target.value);
  render();
});
el("play").addEventListener("click", () => {
  if (timer !== null) {
    stop();
    return;
  }
  if (step >= run.steps) step = 0;
  el("play").textContent = "Ⅱ Pause";
  render();
  timer = setInterval(() => {
    step++;
    render();
    if (step >= run.steps) stop();
  }, 110);
});
el("particle").addEventListener("change", (e) => {
  selected = e.target.value ? Number(e.target.value) : null;
  render();
});
el("field").addEventListener("click", (e) => {
  if (!run || el("view-mode").value === "camera") return;
  const r = e.target.getBoundingClientRect(),
    x = e.clientX - r.left,
    y = e.clientY - r.top;
  let distance = Infinity;
  selected = null;
  for (const p of run.frames[step].particles) {
    const d = Math.hypot(x - p.x * r.width, y - p.y * r.height);
    if (d <= radius(p.mass, r.width, r.height) + 5 && d < distance) {
      distance = d;
      selected = p.id;
    }
  }
  render();
});
function download(data, name) {
  const url = URL.createObjectURL(new Blob([JSON.stringify(data)], { type: "application/json" }));
  const a = document.createElement("a");
  a.href = url;
  a.download = name;
  a.click();
  setTimeout(() => URL.revokeObjectURL(url), 2000);
}
el("export").addEventListener("click", () => {
  if (run) download(run, "microgel-chamber-seed-" + run.inputs.seed + ".json");
});
el("export-camera").addEventListener("click", () => {
  if (!run) return;
  const o = run.observation;
  const frames = o.frames.flatMap((f, step) => (f.spots === null ? [] : [{ step, spots: f.spots }]));
  download(
    {
      field_um: o.field_um,
      cadence: o.conditions.cadence,
      diameter_floor_um: o.conditions.diameter_floor,
      frames,
    },
    "camera-detections.json",
  );
});
window.addEventListener("resize", render);
el("view-mode").addEventListener("change", () => {
  const url = new URL(location.href);
  if (el("view-mode").value === "camera") url.searchParams.set("view", "camera");
  else url.searchParams.delete("view");
  history.replaceState(null, "", url);
  render();
});
// A local run URL restores the controls after a reload or when opened in another tab.
const requested = new URLSearchParams(location.search);
if (requested.get("view") === "camera") el("view-mode").value = "camera";
for (const input of el("settings").elements) {
  if (!input.name || !requested.has(input.name)) continue;
  const prior = input.value;
  input.value = requested.get(input.name);
  if (!input.value || !input.checkValidity()) input.value = prior;
  if (input.type === "range")
    input.parentElement.querySelector("output").value = Number(input.value).toFixed(2);
}
loadRun();
