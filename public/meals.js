// Journal des repas (spec 001, E13 et E14). Calculs purs : valeurs d'un
// aliment pour une quantité, totaux d'un repas, repas proches d'une séance.
// Les apports du frigo restent à part : on ne les additionne jamais au
// journal, pour ne pas compter deux fois le même repas (D-36).
(function () {
  'use strict';
  const NUTRIENTS = ['kcal', 'prot', 'glu', 'suc', 'lip', 'fib'];
  const BASES = { pese: 'pesé', estime: 'estimé' };

  function round1(x) { return Math.round(x * 10) / 10; }

  function itemFromFood(food, grams, basis) {
    const g = +grams;
    if (!food || !(g > 0 && g <= 5000)) return null;
    const it = {
      src: food.source === 'off' ? 'off' : 'ciqual',
      code: String(food.code || ''),
      name: String(food.name || '').slice(0, 160),
      g: round1(g),
      basis: BASES[basis] ? basis : 'estime',
    };
    NUTRIENTS.forEach(k => {
      if (food[k] != null && Number.isFinite(+food[k])) it[k] = round1(+food[k] * g / 100);
    });
    return it;
  }

  function totals(meal) {
    const t = {};
    NUTRIENTS.forEach(k => { t[k] = 0; });
    (meal && meal.items || []).forEach(it => NUTRIENTS.forEach(k => { if (it[k] != null) t[k] += +it[k]; }));
    NUTRIENTS.forEach(k => { t[k] = round1(t[k]); });
    return t;
  }

  function mealsBetween(meals, from, to) {
    return (meals || []).filter(m => {
      const t = Date.parse(m && m.t);
      return Number.isFinite(t) && t >= from && t <= to;
    }).sort((a, b) => Date.parse(a.t) - Date.parse(b.t));
  }

  function dayKey(ms) {
    const d = new Date(ms);
    return d.getFullYear() + '-' + String(d.getMonth() + 1).padStart(2, '0') + '-' + String(d.getDate()).padStart(2, '0');
  }

  function mealsOfDay(meals, ms) {
    const k = dayKey(ms);
    return (meals || []).filter(m => Number.isFinite(Date.parse(m && m.t)) && dayKey(Date.parse(m.t)) === k)
      .sort((a, b) => Date.parse(a.t) - Date.parse(b.t));
  }

  const SOURCES = 'Valeurs pour 100 g : Ciqual 2025 (ANSES, Licence Ouverte Etalab 2.0) et Open Food Facts (ODbL).';

  const api = { itemFromFood, totals, mealsBetween, mealsOfDay, dayKey, BASES, SOURCES };
  if (typeof window !== 'undefined') window.Meals = api;
  if (typeof module !== 'undefined' && module.exports) module.exports = api;
})();
