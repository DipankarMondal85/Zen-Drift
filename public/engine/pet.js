// ZenDrift — the companion and the heals.
//
// The pet is a small ally that follows the hero, bites whatever the hero is
// fighting, and comes back when it is hurt. Heals are three separate items so
// the player has a real choice: cheap and quick, steady, or the big one.

export const PETS = {
  fox: {
    id: 'fox',
    name: 'Ember Fox',
    hp: 45,
    damage: 7,
    speed: 168,
    reach: 26,
    cooldown: 1.1,
    reviveAfter: 20,
    colour: '#e07a3c',
    belly: '#f6d3a8',
    desc: 'Small, quick, and always first into a fight.',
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

/** A fresh pet for a new run. */
export function makePet(id = 'fox', x = 0, y = 0) {
  const def = petById(id) || PETS.fox;
  return {
    id: def.id,
    r: 8,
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
