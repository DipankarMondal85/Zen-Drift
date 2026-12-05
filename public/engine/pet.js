// ZenDrift — the companions and the heals.
//
// Two very different companions: a quick fox that darts in and out, and a heavy
// pup that stands its ground. They do not share a silhouette or a colour, so a
// glance at the screen tells you which one is with you.

export const PETS = {
  fox: {
    id: 'fox',
    name: 'Ember Fox',
    hp: 45,
    damage: 7,
    speed: 168,
    reach: 34,
    cooldown: 1.1,
    reviveAfter: 20,
    colour: '#e07a3c',
    trim: '#f6d3a8',
    shape: 'fox',
    desc: 'Quick and light. Bites often, cannot take a beating.',
  },
  pup: {
    id: 'pup',
    name: 'Stone Pup',
    hp: 80,
    damage: 13,
    speed: 96,
    reach: 40,
    cooldown: 1.8,
    reviveAfter: 26,
    colour: '#6c7a8f',
    trim: '#c8d3e2',
    shape: 'pup',
    desc: 'Slow and heavy. Bites hard, and stays standing.',
  },
};

export const HEALS = {
  bandage: { id: 'bandage', name: 'Bandage', heal: 18, cooldown: 5, glyph: '+' },
  potion: { id: 'potion', name: 'Potion', heal: 45, cooldown: 12, glyph: 'o' },
  elixir: { id: 'elixir', name: 'Elixir', heal: 120, cooldown: 30, glyph: '*' },
};

export const HEAL_ORDER = ['bandage', 'potion', 'elixir'];

export function petById(id) {
  return PETS[id] || null;
}

export function petIds() {
  return Object.keys(PETS);
}

/** A fresh pet for a new run. */
export function makePet(id = 'fox', x = 0, y = 0) {
  const def = petById(id) || PETS.fox;
  return {
    id: def.id,
    r: def.shape === 'pup' ? 10 : 8,
    x,
    y,
    hp: def.hp,
    maxHp: def.hp,
    cd: 0,
    down: 0,
    facing: { x: 0, y: 1 },
  };
}

/** Which heal would be used right now, or null when none can be. */
export function pickHeal(state) {
  const p = state.player;
  const bag = p.heals || {};
  const cds = p.healCd || {};
  const hurtHero = p.hp < p.maxHp;
  const hurtPet = state.pet && state.pet.down <= 0 && state.pet.hp < state.pet.maxHp;
  if (!hurtHero && !hurtPet) return null;
  for (const id of HEAL_ORDER) {
    if ((bag[id] || 0) > 0 && (cds[id] || 0) <= 0) return id;
  }
  return null;
}
