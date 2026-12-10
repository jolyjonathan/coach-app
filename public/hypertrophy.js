/* Coach Adaptatif — séances orientées hypertrophie (spec 001, phase 1).
 *
 * Module pur, sans DOM : la série est l'unité (exercice, charge, reps, RIR),
 * chaque exercice sollicite des muscles avec un coefficient (direct 1,
 * indirect 0,5), le volume se compte en séries dures par muscle et par
 * semaine, la charge suit une double progression, l'e1RM est borné.
 */
(function () {
  'use strict';

  const MUSCLES = [
    { key: 'pecs',      label: 'Pectoraux' },
    { key: 'dos',       label: 'Dos (grand dorsal)' },
    { key: 'hautdos',   label: 'Haut du dos' },
    { key: 'delt',      label: 'Épaules' },
    { key: 'biceps',    label: 'Biceps' },
    { key: 'triceps',   label: 'Triceps' },
    { key: 'quads',     label: 'Quadriceps' },
    { key: 'ischios',   label: 'Ischios' },
    { key: 'fessiers',  label: 'Fessiers' },
    { key: 'mollets',   label: 'Mollets' },
    { key: 'abdos',     label: 'Abdos' },
    { key: 'lombaires', label: 'Lombaires' },
  ];

  const MUSCLE_MAP = {
    squat:     { quads: 1, fessiers: 1, lombaires: 0.5 },
    goblet:    { quads: 1, fessiers: 0.5 },
    fentes:    { quads: 1, fessiers: 1 },
    sdt:       { fessiers: 1, ischios: 1, lombaires: 1, quads: 0.5, hautdos: 0.5 },
    sdtrm:     { ischios: 1, fessiers: 1, lombaires: 0.5 },
    hipthrust: { fessiers: 1, ischios: 0.5 },
    dc:        { pecs: 1, triceps: 0.5, delt: 0.5 },
    pompes:    { pecs: 1, triceps: 0.5, delt: 0.5 },
    dip:       { pecs: 1, triceps: 1, delt: 0.5 },
    ecarte:    { pecs: 1 },
    tract:     { dos: 1, biceps: 0.5, hautdos: 0.5 },
    row:       { dos: 1, hautdos: 1, biceps: 0.5 },
    rowelast:  { dos: 1, hautdos: 0.5, biceps: 0.5 },
    tirage:    { hautdos: 1, delt: 0.5 },
    militaire: { delt: 1, triceps: 0.5 },
    lateraux:  { delt: 1 },
    curl:      { biceps: 1 },
    triceps:   { triceps: 1 },
    gainage:   { abdos: 1 },
    crunch:    { abdos: 1 },
    mountain:  { abdos: 1 },
    kbswing:   { fessiers: 1, ischios: 1, lombaires: 0.5 },
    kbgoblet:  { quads: 1, fessiers: 0.5 },
    trxrow:    { dos: 1, hautdos: 0.5, biceps: 0.5 },
    trxpush:   { pecs: 1, triceps: 0.5, delt: 0.5 },
    dcincline: { pecs: 1, delt: 0.5, triceps: 0.5 },
    bulgare:   { quads: 1, fessiers: 1 },
    pistol:    { quads: 1, fessiers: 0.5 },
    jumpsquat: { quads: 1, fessiers: 0.5 },
    boxjump:   { quads: 1, fessiers: 0.5 },
    stepup:    { quads: 1, fessiers: 1 },
    gluteb:    { fessiers: 1, ischios: 0.5 },
    wallsit:   { quads: 1 },
    mollet:    { mollets: 1 },
    pompediam: { triceps: 1, pecs: 0.5 },
    pikepush:  { delt: 1, triceps: 0.5 },
    invrow:    { dos: 1, hautdos: 0.5, biceps: 0.5 },
    superman:  { lombaires: 1 },
    hollow:    { abdos: 1 },
    sideplank: { abdos: 1 },
    birddog:   { lombaires: 0.5, abdos: 0.5 },
    deadbug:   { abdos: 1 },
    rustwist:  { abdos: 1 },
    hangleg:   { abdos: 1 },
    burpee:    { quads: 0.5, pecs: 0.5 },
    highknee:  {},
    legpress:  { quads: 1, fessiers: 0.5 },
    legext:    { quads: 1 },
    legcurl:   { ischios: 1 },
    latpull:   { dos: 1, biceps: 0.5 },
    cablerow:  { dos: 1, hautdos: 0.5, biceps: 0.5 },
    pecdeck:   { pecs: 1 },
    facepull:  { hautdos: 1, delt: 0.5 },
    tripush:   { triceps: 1 },
    cablecurl: { biceps: 1 },
    bandpa:    { hautdos: 1, delt: 0.5 },
    bandgm:    { ischios: 1, fessiers: 0.5, lombaires: 0.5 },
    bandwalk:  { fessiers: 1 },
    kbpress:   { delt: 1, triceps: 0.5 },
    kbtgu:     { abdos: 0.5, delt: 0.5, fessiers: 0.5 },
    nordic:    { ischios: 1 },
  };

  const HEAVY_COMPOUNDS = new Set(['squat', 'sdt', 'sdtrm', 'dc', 'dcincline', 'militaire',
    'row', 'tract', 'legpress', 'hipthrust', 'dip']);

  const DEFAULTS = {
    rangeLow: 10,
    rangeHigh: 20,
    alert: 30,
    restSec: 90,
    hardSetMaxRir: 4,
    progressionPct: 0.025,
  };

  const DAY = 86400000;

  function musclesFor(exoId) {
    return MUSCLE_MAP[exoId] || {};
  }

  function isHardSet(s) {
    if (!s) return false;
    const done = (+s.reps || 0) > 0 || (+s.heldSecs || 0) > 0;
    if (!done) return false;
    if (s.rir == null || s.rir === '') return true;
    return +s.rir <= DEFAULTS.hardSetMaxRir;
  }

  function hardSetsByMuscle(history, fromMs, toMs) {
    const out = {};
    MUSCLES.forEach(m => { out[m.key] = 0; });
    for (const h of (history || [])) {
      if (!h || h.kind === 'snack' || h.kind === 'external') continue;
      const t = Date.parse(h.date || '');
      if (Number.isNaN(t) || t < fromMs || t >= toMs) continue;
      for (const s of (h.sets || [])) {
        if (!isHardSet(s)) continue;
        const m = musclesFor(s.exoId);
        for (const k in m) out[k] = (out[k] || 0) + m[k];
      }
    }
    return out;
  }

  function weeklyHardSets(history, nowMs) {
    const now = nowMs == null ? Date.now() : nowMs;
    return {
      thisWeek: hardSetsByMuscle(history, now - 7 * DAY, now + 1),
      lastWeek: hardSetsByMuscle(history, now - 14 * DAY, now - 7 * DAY),
    };
  }

  function volumeStatus(sets, opts) {
    const o = Object.assign({}, DEFAULTS, opts || {});
    if (sets > o.alert) return 'alerte';
    if (sets > o.rangeHigh) return 'haut';
    if (sets >= o.rangeLow) return 'cible';
    return 'bas';
  }

  function mayhew(w, r) {
    return 100 * w / (52.2 + 41.9 * Math.exp(-0.055 * r));
  }

  function epley(w, r) {
    return w * (1 + r / 30);
  }

  function e1rm(weight, reps, rir, formula) {
    const w = +weight, r = +reps;
    if (!isFinite(w) || w <= 0 || !isFinite(r) || r < 1) return null;
    const extra = (rir == null || rir === '' || !isFinite(+rir)) ? 0 : Math.max(0, +rir);
    const eff = r + extra;
    if (eff > 10) return null;
    if (eff === 1) return w;
    return formula === 'epley' ? epley(w, eff) : mayhew(w, eff);
  }

  function repRange(exoId) {
    return HEAVY_COMPOUNDS.has(exoId) ? [6, 10] : [8, 12];
  }

  function rirTarget(exoId) {
    return HEAVY_COMPOUNDS.has(exoId) ? [1, 2] : [0, 2];
  }

  function roundTo(x, step) {
    return Math.round(x / step) * step;
  }

  function lastSessionSets(history, exoId) {
    for (let i = (history || []).length - 1; i >= 0; i--) {
      const h = history[i];
      if (!h || h.kind === 'snack' || h.kind === 'external') continue;
      const sets = (h.sets || []).filter(s => s.exoId === exoId && +s.weight > 0);
      if (sets.length) return sets;
    }
    return [];
  }

  function doubleProgression(exoId, lastSets, opts) {
    const o = Object.assign({ step: 2.5, pct: DEFAULTS.progressionPct }, opts || {});
    const [lo, hi] = repRange(exoId);
    if (!lastSets || lastSets.length === 0) {
      return { weight: null, reps: lo, range: [lo, hi], reason: 'Première fois : choisis une charge que tu tiens ' + lo + ' à ' + hi + ' reps.' };
    }
    const top = Math.max.apply(null, lastSets.map(s => +s.weight || 0));
    const working = lastSets.filter(s => (+s.weight || 0) === top);
    const allTop = working.every(s => (+s.reps || 0) >= hi);
    if (allTop) {
      let w = roundTo(top * (1 + o.pct), o.step);
      if (w <= top) w = top + o.step;
      return { weight: w, reps: lo, range: [lo, hi], reason: 'Haut de plage (' + hi + ' reps) atteint sur toutes les séries → +2,5 % : ' + w + ' kg' };
    }
    const minReps = Math.min.apply(null, working.map(s => +s.reps || 0));
    const target = Math.min(hi, Math.max(lo, minReps + 1));
    return { weight: top, reps: target, range: [lo, hi], reason: 'Même charge, vise ' + target + ' reps (plage ' + lo + '–' + hi + ')' };
  }

  function linearSlope(points) {
    const n = points.length;
    if (n < 2) return 0;
    let sx = 0, sy = 0, sxx = 0, sxy = 0;
    points.forEach(p => { sx += p.x; sy += p.y; sxx += p.x * p.x; sxy += p.x * p.y; });
    const den = n * sxx - sx * sx;
    return den === 0 ? 0 : (n * sxy - sx * sy) / den;
  }

  function dailyBestE1rm(history, exoId) {
    const byDay = {};
    for (const h of (history || [])) {
      if (!h || h.kind === 'snack' || h.kind === 'external') continue;
      const t = Date.parse(h.date || '');
      if (Number.isNaN(t)) continue;
      const day = new Date(t).toISOString().slice(0, 10);
      for (const s of (h.sets || [])) {
        if (s.exoId !== exoId) continue;
        const v = e1rm(s.weight, s.reps, s.rir != null ? s.rir : h.rir);
        if (v == null) continue;
        if (!byDay[day] || v > byDay[day].e1rm) byDay[day] = { t: Date.parse(day), e1rm: v };
      }
    }
    return Object.values(byDay).sort((a, b) => a.t - b.t);
  }

  function plateau(points, nowMs, opts) {
    const o = Object.assign({ windowDays: 28, minSpanDays: 21, minPoints: 3, maxPctPerWeek: 0.25 }, opts || {});
    const now = nowMs == null ? Date.now() : nowMs;
    const recent = (points || []).filter(p => p.t >= now - o.windowDays * DAY && p.t <= now);
    if (recent.length < o.minPoints) return { plateau: false, enough: false };
    const span = (recent[recent.length - 1].t - recent[0].t) / DAY;
    if (span < o.minSpanDays) return { plateau: false, enough: false };
    const mean = recent.reduce((a, p) => a + p.e1rm, 0) / recent.length;
    const slopePerDay = linearSlope(recent.map(p => ({ x: (p.t - recent[0].t) / DAY, y: p.e1rm })));
    const pctPerWeek = mean > 0 ? (slopePerDay * 7 / mean) * 100 : 0;
    return {
      plateau: pctPerWeek <= o.maxPctPerWeek,
      enough: true,
      weeks: Math.round(span / 7),
      pctPerWeek: Math.round(pctPerWeek * 100) / 100,
      kgPerWeek: Math.round(slopePerDay * 7 * 10) / 10,
    };
  }

  function srpeLoads(history, nowMs) {
    const now = nowMs == null ? Date.now() : nowMs;
    const load = (h) => {
      const rpe = +h.rpe, dur = +h.durationMin;
      return (isFinite(rpe) && isFinite(dur) && rpe > 0 && dur > 0) ? rpe * dur : 0;
    };
    let acute = 0, chronic = 0;
    for (const h of (history || [])) {
      const t = Date.parse(h && h.date || '');
      if (Number.isNaN(t) || t > now) continue;
      const age = (now - t) / DAY;
      if (age < 7) acute += load(h);
      if (age < 28) chronic += load(h);
    }
    return { acute7: Math.round(acute), chronicWeekly28: Math.round(chronic / 4) };
  }

  function deloadDue(history, lastDeloadIso, nowMs, opts) {
    const o = Object.assign({ minWeeks: 4, maxWeeks: 8, everyWeeks: 6 }, opts || {});
    const now = nowMs == null ? Date.now() : nowMs;
    let since = lastDeloadIso ? Date.parse(lastDeloadIso) : NaN;
    if (Number.isNaN(since)) {
      const dates = (history || []).map(h => Date.parse(h && h.date || '')).filter(t => !Number.isNaN(t));
      if (dates.length === 0) return { due: false, weeks: 0 };
      since = Math.min.apply(null, dates);
    }
    const weeks = Math.floor((now - since) / (7 * DAY));
    const every = Math.min(o.maxWeeks, Math.max(o.minWeeks, o.everyWeeks));
    return { due: weeks >= every, weeks, every };
  }

  function prudence(physio, nowMs, opts) {
    const o = Object.assign({ shortSleepH: 6, rhrDelta: 7, maxAgeH: 36 }, opts || {});
    const now = nowMs == null ? Date.now() : nowMs;
    const dayT = (p) => Date.parse(String(p.date).slice(0, 10) + 'T12:00:00');
    const rows = (physio || []).filter(p => p && p.date && !Number.isNaN(dayT(p)))
      .sort((a, b) => dayT(a) - dayT(b));
    const fresh = (p) => p && now - dayT(p) <= o.maxAgeH * 3600000;
    const latest = (key) => {
      for (let i = rows.length - 1; i >= 0; i--) if (+rows[i][key] > 0) return rows[i];
      return null;
    };
    const reasons = [];
    const s = latest('sleep');
    if (fresh(s) && +s.sleep < o.shortSleepH) {
      reasons.push('nuit courte (' + (Math.round(s.sleep * 10) / 10).toString().replace('.', ',') + ' h)');
    }
    const r = latest('rhr');
    if (fresh(r)) {
      const prev = rows.filter(p => p !== r && +p.rhr > 0 && dayT(p) < dayT(r) && dayT(p) >= dayT(r) - 28 * DAY);
      if (prev.length >= 5) {
        const mean = prev.reduce((a, p) => a + +p.rhr, 0) / prev.length;
        if (+r.rhr >= mean + o.rhrDelta) reasons.push('FC de repos haute (' + Math.round(r.rhr) + ' contre ' + Math.round(mean) + ' bpm en moyenne)');
      }
    }
    return reasons.length ? { reasons } : null;
  }

  const api = {
    MUSCLES, MUSCLE_MAP, DEFAULTS,
    musclesFor, isHardSet, hardSetsByMuscle, weeklyHardSets, volumeStatus,
    e1rm, mayhew, epley,
    repRange, rirTarget, lastSessionSets, doubleProgression,
    dailyBestE1rm, plateau, linearSlope,
    srpeLoads, deloadDue, prudence,
  };
  if (typeof window !== 'undefined') window.Hypertrophy = api;
  if (typeof module !== 'undefined' && module.exports) module.exports = api;
})();
