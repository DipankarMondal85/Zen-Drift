// ZenDrift — items: what the hero can carry, and what it does.
//
// Two slots only (weapon, outfit) so the choice stays readable: a blade for
// damage, a coat for health. Everything here is pure data plus small helpers;
// the engine decides when they matter.

export const SLOTS = ['weapon', 'outfit'];

export const ITEMS = {
  blade_rusty: {
    id: 'blade_rusty',
    price: 0,
    name: 'Rusty Blade',
    slot: 'weapon',
    atk: 0,
    desc: 'The one you started with.',
  },
  blade_iron: {
    id: 'blade_iron',
    price: 120,
    name: 'Iron Sword',
    slot: 'weapon',
    atk: 4,
    desc: 'Heavier, and it shows.',
  },
  blade_ember: {
    id: 'blade_ember',
    price: 300,
    name: 'Ember Edge',
    slot: 'weapon',
    atk: 9,
    desc: 'Warm to the touch. The Warden’s own steel.',
  },
  // ---- guns: each one behaves differently, not just a bigger number
  gun_pistol: {
    id: 'gun_pistol',
    name: 'Drift Pistol',
    slot: 'weapon',
    kind: 'gun',
    atk: 7,
    cd: 0.3,
    speed: 520,
    spread: 0.03,
    pellets: 1,
    price: 240,
    desc: 'Quick and straight. Never runs dry.',
  },
  gun_shotgun: {
    id: 'gun_shotgun',
    name: 'Ember Scatter',
    slot: 'weapon',
    kind: 'gun',
    atk: 5,
    cd: 0.95,
    speed: 420,
    spread: 0.24,
    pellets: 5,
    price: 420,
    desc: 'Five pellets, wide cone. Nothing survives at arm’s length.',
  },
  gun_rifle: {
    id: 'gun_rifle',
    name: 'Longshot Rifle',
    slot: 'weapon',
    kind: 'gun',
    atk: 17,
    cd: 0.85,
    speed: 900,
    spread: 0.01,
    pellets: 1,
    pierce: 2,
    price: 520,
    desc: 'One hard shot that carries through two bodies.',
  },
  cloth_rags: {
    id: 'cloth_rags',
    price: 0,
    name: 'Travel Rags',
    slot: 'outfit',
    hp: 0,
    desc: 'Better than nothing.',
  },
  cloth_leather: {
    id: 'cloth_leather',
    price: 180,
    name: 'Leather Vest',
    slot: 'outfit',
    hp: 20,
    desc: 'Stops a claw or two.',
  },
  cloth_plate: {
    id: 'cloth_plate',
    price: 320,
    name: 'Warden Plate',
    slot: 'outfit',
    hp: 45,
    desc: 'Salvaged from the arena floor.',
  },
};

export const STARTER = { weapon: 'blade_rusty', outfit: 'cloth_rags' };

export function itemById(id) {
  return ITEMS[id] || null;
}

export function equippedItem(state, slot) {
  const id = state.player.equipped && state.player.equipped[slot];
  return id ? itemById(id) : null;
}

/** Extra damage from the equipped blade. */
export function weaponBonus(state) {
  const item = equippedItem(state, 'weapon');
  return item && item.atk ? item.atk : 0;
}

/** Extra max HP from the equipped outfit. */
export function outfitBonus(state) {
  const item = equippedItem(state, 'outfit');
  return item && item.hp ? item.hp : 0;
}

/** True when the hero owns this item. */
export function owns(state, id) {
  return (state.player.inventory || []).includes(id);
}

/** Add an item to the bag. Returns false when it was already there. */
export function grantItem(state, id) {
  const item = itemById(id);
  if (!item) return false;
  const bag = state.player.inventory;
  if (!Array.isArray(bag)) {
    state.player.inventory = [];
  }
  if (state.player.inventory.includes(id)) return false;
  state.player.inventory.push(id);
  return true;
}

/**
 * Wear an item. Outfits change max HP, so the hero keeps the same *missing*
 * health rather than being healed for free by changing clothes.
 */
export function equip(state, id) {
  const item = itemById(id);
  const p = state.player;
  if (!item) return { ok: false, message: 'No such item' };
  if (!owns(state, id)) return { ok: false, message: 'You do not own that' };

  p.equipped = p.equipped || {};
  if (p.equipped[item.slot] === id) return { ok: true, message: `${item.name} is already on` };

  if (item.slot === 'outfit') {
    const before = outfitBonus(state);
    p.equipped[item.slot] = id;
    const after = outfitBonus(state);
    const delta = after - before;
    if (delta !== 0) {
      p.maxHp = Math.max(1, p.maxHp + delta);
      // Keep the same absolute HP, clamped into the new range.
      p.hp = Math.min(p.maxHp, Math.max(1, p.hp + Math.max(0, delta)));
    }
  } else {
    p.equipped[item.slot] = id;
  }

  return { ok: true, message: `${item.name} equipped` };
}

/** What a chest or a monster hands over, by region. */
export const LOOT_TABLE = {
  forest: 'cloth_leather',
  marsh: 'blade_iron',
  ruins: 'blade_ember',
  ember: 'cloth_plate',
};

/** Items a monster can drop, so a lucky kill is worth something. */
export const MONSTER_DROPS = ['blade_iron', 'cloth_leather', 'blade_ember', 'cloth_plate'];
