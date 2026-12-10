// Glycémie en contexte (spec 001, E9 à E11). Lecture seule : l'app superpose
// les mesures aux séances et compare aux seuils saisis par l'utilisateur.
// Aucune valeur en direct, aucun conseil de traitement.
(function () {
  'use strict';
  const MIN = 60000;
  const H = 60 * MIN;
  const GAP = 30 * MIN;
  const CAP = 15 * MIN;
  const BEFORE = 60 * MIN;
  const DISCLAIMER = 'Ceci n\'est pas un avis médical.';

  const ts = (x) => (x instanceof Date ? x.getTime() : Date.parse(x));

  function sessionWindow(h) {
    const times = (h.sets || []).map(s => ts(s.t)).filter(Number.isFinite);
    const end = ts(h.date);
    if (times.length >= 2) {
      return { start: Math.min.apply(null, times) - 5 * MIN, end: Math.max.apply(null, times) };
    }
    const dur = (+h.durationMin || 60) * MIN;
    return { start: end - dur, end };
  }

  // La nuit suivante : de 23 h le jour de la fin de séance à 7 h le lendemain
  // (heure locale), ou la nuit en cours si la séance finit après minuit.
  function nightAfter(endMs) {
    const d = new Date(endMs);
    const start = new Date(d.getFullYear(), d.getMonth(), d.getDate(), 23, 0, 0).getTime();
    if (d.getHours() < 7) {
      return { start: endMs, end: new Date(d.getFullYear(), d.getMonth(), d.getDate(), 7, 0, 0).getTime() };
    }
    return { start: Math.max(start, endMs), end: start + 8 * H };
  }

  function windowsFor(h) {
    const s = sessionWindow(h);
    return {
      before: { start: s.start - BEFORE, end: s.start },
      session: { start: s.start, end: s.end },
      after24: { start: s.end, end: s.end + 24 * H },
      night: nightAfter(s.end),
    };
  }

  function inRange(samples, from, to) {
    return samples.filter(x => x.t >= from && x.t < to);
  }

  function gaps(samples, from, to) {
    const out = [];
    let prev = from;
    for (const x of samples) {
      if (x.t < from || x.t >= to) continue;
      if (x.t - prev > GAP) out.push({ from: prev, to: x.t });
      prev = x.t;
    }
    if (to - prev > GAP) out.push({ from: prev, to });
    return out;
  }

  function summarize(samples, from, to, low, high) {
    const s = inRange(samples, from, to);
    const r = { coveredMin: 0, belowMin: 0, aboveMin: 0 };
    s.forEach((x, i) => {
      const next = i + 1 < s.length ? s[i + 1].t : to;
      const d = Math.min(next - x.t, CAP);
      if (d <= 0) return;
      const m = d / MIN;
      r.coveredMin += m;
      if (low > 0 && x.v < low) r.belowMin += m;
      if (high > 0 && x.v > high) r.aboveMin += m;
    });
    for (const k of Object.keys(r)) r[k] = Math.round(r[k]);
    return r;
  }

  function thresholds(profile) {
    const p = profile || {};
    const ok = (v) => (+v >= 20 && +v <= 600 ? +v : 0);
    return { low: ok(p.glucoseLow), high: ok(p.glucoseHigh) };
  }

  const fmtMin = (m) => (m >= 60 ? Math.floor(m / 60) + ' h ' + String(m % 60).padStart(2, '0') : m + ' min');
  const fmtTime = (ms) => new Date(ms).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });

  function mealMarks(meals, from, to) {
    return (meals || []).map(m => ({ t: Date.parse(m && m.t), items: (m && m.items) || [] }))
      .filter(m => Number.isFinite(m.t) && m.t >= from && m.t <= to)
      .map(m => ({ t: m.t, glu: Math.round(m.items.reduce((a, it) => a + (Number.isFinite(+it.glu) ? +it.glu : 0), 0) * 10) / 10 }))
      .sort((a, b) => a.t - b.t);
  }

  function chartSvg(samples, from, to, w, th, marks) {
    const W = 320, Hh = 140, P = 22;
    const vmax = Math.max(250, ...samples.map(x => x.v), th.high || 0) + 10;
    const vmin = 40;
    const x = (t) => P + (t - from) / (to - from) * (W - 2 * P);
    const y = (v) => Hh - P - (v - vmin) / (vmax - vmin) * (Hh - 2 * P);
    const band = (a, b, cls) => `<rect class="${cls}" x="${x(Math.max(a, from)).toFixed(1)}" y="${P / 2}" width="${Math.max(0, x(Math.min(b, to)) - x(Math.max(a, from))).toFixed(1)}" height="${Hh - 1.5 * P}"/>`;
    let path = '';
    let prev = null;
    for (const s of samples) {
      const cmd = prev !== null && s.t - prev <= GAP ? 'L' : 'M';
      path += cmd + x(s.t).toFixed(1) + ' ' + y(s.v).toFixed(1) + ' ';
      prev = s.t;
    }
    const line = (v, cls) => v > 0 ? `<line class="${cls}" x1="${P}" x2="${W - P}" y1="${y(v).toFixed(1)}" y2="${y(v).toFixed(1)}"/>` : '';
    const gapMarks = gaps(samples, from, to).map(g => band(g.from, g.to, 'g-gap')).join('');
    return `<svg class="glucose-chart" viewBox="0 0 ${W} ${Hh}" role="img" aria-label="Courbe de glycémie de l'heure précédant la séance, de la séance et des 24 heures suivantes">
      ${band(w.before.start, w.before.end, 'g-before')}${band(w.session.start, w.session.end, 'g-session')}${band(w.night.start, w.night.end, 'g-night')}${gapMarks}
      ${line(th.low, 'g-th')}${line(th.high, 'g-th')}
      <path class="g-line" d="${path}"/>
      ${(marks || []).map(m => `<line class="g-meal" x1="${x(m.t).toFixed(1)}" x2="${x(m.t).toFixed(1)}" y1="${P / 2}" y2="${Hh - P}"/><text class="g-lab g-meal-lab" x="${x(m.t).toFixed(1)}" y="${P / 2 - 2}" text-anchor="middle">${m.glu > 0 ? Math.round(m.glu) + ' g' : '🍽'}</text>`).join('')}
      <text class="g-lab" x="${P}" y="${Hh - 4}">${fmtTime(from)}</text>
      <text class="g-lab" x="${W - P}" y="${Hh - 4}" text-anchor="end">${fmtTime(to)}</text>
    </svg>`;
  }

  function summaryHtml(samples, w, th) {
    if (!th.low && !th.high) {
      return '<p class="mut">Pour un bilan, saisis tes seuils bas et haut dans Coach → Glycémie et séances.</p>';
    }
    const rows = [['Séance', w.session], ['24 h suivantes', w.after24], ['Nuit suivante', w.night]].map(([label, r]) => {
      const stop = Math.min(r.end, Date.now());
      const s = summarize(samples, r.start, stop, th.low, th.high);
      const total = Math.max(0, Math.round((stop - r.start) / MIN));
      return `<tr><td>${label}</td><td>${th.low ? fmtMin(s.belowMin) : '—'}</td><td>${th.high ? fmtMin(s.aboveMin) : '—'}</td><td>${fmtMin(s.coveredMin)} / ${fmtMin(total)}</td></tr>`;
    }).join('');
    return `<table class="glucose-sum"><tr><th></th><th>Sous ${th.low || '—'}</th><th>Au-dessus de ${th.high || '—'}</th><th>Temps mesuré</th></tr>${rows}</table>`;
  }

  async function renderForSession(el, h, profile, fetcher, meals) {
    const w = windowsFor(h);
    const from = w.before.start;
    const to = Math.min(w.after24.end, Date.now());
    if (!(to > from)) { el.innerHTML = '<p class="mut">Séance sans horodatage exploitable.</p>'; return; }
    el.innerHTML = '<p class="mut">Chargement…</p>';
    let data;
    try {
      data = await fetcher('/api/glucose?from=' + encodeURIComponent(new Date(from).toISOString().replace(/\.\d{3}Z$/, 'Z')) +
        '&to=' + encodeURIComponent(new Date(to).toISOString().replace(/\.\d{3}Z$/, 'Z')));
    } catch (e) {
      el.innerHTML = '<p class="mut">Glycémie indisponible pour le moment.</p>';
      return;
    }
    const samples = (data.samples || []).map(s => ({ t: Date.parse(s.t), v: +s.v })).filter(s => Number.isFinite(s.t));
    if (samples.length === 0) {
      el.innerHTML = '<p class="mut">Aucune mesure de glycémie reçue pour cette période.</p>';
      return;
    }
    const th = thresholds(profile);
    const g = gaps(samples, from, to);
    const gapTxt = g.length
      ? `<p class="mut" style="font-size:12px">${g.length} trou${g.length > 1 ? 's' : ''} de plus de 30 min sans mesure (zones hachurées).</p>`
      : '';
    const marks = mealMarks(meals, from, to);
    const mealTxt = marks.length ? ' Traits verticaux : tes repas, avec leurs glucides.' : '';
    el.innerHTML = chartSvg(samples, from, to, w, th, marks) +
      '<p class="mut" style="font-size:12px">Bande grise : l\'heure avant la séance. Bande claire : séance. Bande sombre : nuit suivante. Lignes : tes seuils.' + mealTxt + '</p>' +
      gapTxt + summaryHtml(samples, w, th) +
      `<p class="mut" style="font-size:12px;margin-top:6px">${DISCLAIMER}</p>`;
  }

  const api = { sessionWindow, nightAfter, windowsFor, gaps, summarize, thresholds, mealMarks, renderForSession, DISCLAIMER };
  if (typeof window !== 'undefined') window.Glucose = api;
  if (typeof module !== 'undefined' && module.exports) module.exports = api;
})();
