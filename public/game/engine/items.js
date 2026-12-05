// ZenDrift — items: what the hero can carry, and what it does.
//
// Four slots, so the lobby reads like a loadout: a weapon in the hand, a second
// weapon in the bag, a shirt and a pair of pants. Each slot has its own shape
// and its own colour, so a glance at the hero says what they are wearing.
//
// `outfit` is the old two-slot name for the top half. Saves written before the
// split still load: `outfit` is read as `shirt` (see migrateEquipped).

export const SLOTS = ['weapon', 'bag', 'shirt', 'pants'];

export const SLOT_LABEL = {
  weapon: 'Hand weapon',
  bag: 'Bag weapon',
  shirt: 'Shirt',
  pants: 'Pants',
};

/** Older saves used one `outfit` slot. It is the shirt now. */
const SLOT_ALIAS = { outfit: 'shirt' };

/** Items that were renamed when the outfit split in two. */
const LEGACY_IDS = {
  cloth_rags: 'shirt_rags',
  cloth_leather: 'shirt_leather',
  cloth_plate: 'shirt_plate',
};

export function migrateId(id) {
  return LEGACY_IDS[id] || id;
}

export function slotOf(name) {
  return SLOT_ALIAS[name] || name;
}

export const ITEMS = {
  // ---------------------------------------------------------- hand weapons
  blade_rusty: {
    id: 'blade_rusty',
    price: 0,
    name: 'Rusty Blade',
    slot: 'weapon',
    atk: 0,
    shape: 'blade',
    colour: '#c9d3e0',
    desc: 'The one you started with.',
  },
  blade_iron: {
    id: 'blade_iron',
    price: 120,
    name: 'Iron Sword',
    slot: 'weapon',
    atk: 4,
    shape: 'blade',
    colour: '#dfe8f5',
    desc: 'Heavier, and it shows.',
  },
  blade_ember: {
    id: 'blade_ember',
    price: 300,
    name: 'Ember Edge',
    slot: 'weapon',
    atk: 9,
    shape: 'blade',
    colour: '#ff9a5c',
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
    shape: 'pistol',
    colour: '#8d99ad',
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
    shape: 'shotgun',
    colour: '#a98b5e',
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
    shape: 'rifle',
    colour: '#6ee08a',
    desc: 'One hard shot that carries through two bodies.',
  },

  // ----------------------------------------------------------- bag weapons
  blade_dirk: {
    id: 'blade_dirk',
    price: 0,
    name: 'Belt Dirk',
    slot: 'bag',
    atk: 2,
    shape: 'dirk',
    colour: '#e0b34a',
    desc: 'Short, quick, and always on the belt.',
  },
  blade_cleaver: {
    id: 'blade_cleaver',
    price: 200,
    name: 'Pack Cleaver',
    slot: 'bag',
    atk: 3,
    shape: 'cleaver',
    colour: '#c05a3c',
    desc: 'Wide and mean. It rides across the back.',
  },
  blade_twin: {
    id: 'blade_twin',
    price: 340,
    name: 'Twin Fang',
    slot: 'bag',
    atk: 4,
    shape: 'twin',
    colour: '#7ad8e0',
    desc: 'A matched pair, crossed behind the shoulders.',
  },

  // ---------------------------------------------------------------- shirts
  shirt_rags: {
    id: 'shirt_rags',
    price: 0,
    name: 'Rag Shirt',
    slot: 'shirt',
    hp: 0,
    colour: '#7a7466',
    desc: 'Better than nothing.',
  },
  shirt_leather: {
    id: 'shirt_leather',
    price: 150,
    name: 'Leather Vest',
    slot: 'shirt',
    hp: 12,
    colour: '#8a5a3c',
    desc: 'Stops a claw or two.',
  },
  shirt_plate: {
    id: 'shirt_plate',
    price: 260,
    name: 'Warden Cuirass',
    slot: 'shirt',
    hp: 26,
    colour: '#8e9bb3',
    desc: 'Salvaged from the arena floor.',
  },

  // ----------------------------------------------------------------- pants
  pants_rags: {
    id: 'pants_rags',
    price: 0,
    name: 'Rag Trousers',
    slot: 'pants',
    hp: 0,
    colour: '#5b5648',
    desc: 'Held up by hope.',
  },
  pants_leather: {
    id: 'pants_leather',
    price: 110,
    name: 'Leather Legs',
    slot: 'pants',
    hp: 8,
    colour: '#6d452c',
    desc: 'Bramble-proof.',
  },
  pants_plate: {
    id: 'pants_plate',
    price: 190,
    name: 'Warden Greaves',
    slot: 'pants',
    hp: 19,
    colour: '#6f7c93',
    desc: 'The arena’s floor gave these up.',
  },
};

export const STARTER = {
  weapon: 'blade_rusty',
  bag: 'blade_dirk',
  shirt: 'shirt_rags',
  pants: 'pants_rags',
};

export function itemById(id) {
  return ITEMS[id] || null;
}

/** True when the item belongs in `slot` (with the old `outfit` name folded in). */
export function fitsSlot(item, slot) {
  return !!item && item.slot === slotOf(slot);
}

export function equippedItem(state, slot) {
  const id = state.player.equipped && state.player.equipped[slotOf(slot)];
  return id ? itemById(id) : null;
}

/** Extra damage from the blade in the hand. */
export function weaponBonus(state) {
  const item = equippedItem(state, 'weapon');
  return item && item.atk ? item.atk : 0;
}

/** Extra damage from the weapon in the bag — lighter than the hand weapon. */
export function bagBonus(state) {
  const item = equippedItem(state, 'bag');
  return item && item.atk ? item.atk : 0;
}

/** Extra max HP from the shirt. */
export function shirtBonus(state) {
  const item = equippedItem(state, 'shirt');
  return item && item.hp ? item.hp : 0;
}

/** Extra max HP from the pants. */
export function pantsBonus(state) {
  const item = equippedItem(state, 'pants');
  return item && item.hp ? item.hp : 0;
}

/** Extra max HP from both halves of the outfit (the old name still works). */
export function outfitBonus(state) {
  return shirtBonus(state) + pantsBonus(state);
}

/** True when the hero owns this item. */
export function owns(state, id) {
  return (state.player.inventory || []).includes(id);
}

/** Add an item to the bag. Returns false when it was already there. */
export function grantItem(state, id) {
  const item = itemById(id);
  if (!item) return false;
  if (!Array.isArray(state.player.inventory)) {
    state.player.inventory = [];
  }
  if (state.player.inventory.includes(id)) return false;
  state.player.inventory.push(id);
  return true;
}

/**
 * Turn whatever an old save stored into today's four slots. Unknown ids fall
 * back to the starter piece, and a missing slot is filled from STARTER.
 */
export function migrateEquipped(saved) {
  const raw = saved && typeof saved === 'object' ? saved : {};
  const out = {};
  for (const slot of SLOTS) {
    const wanted = migrateId(slot === 'shirt' ? raw.shirt || raw.outfit : raw[slot]);
    const item = itemById(wanted);
    out[slot] = item && item.slot === slot ? item.id : STARTER[slot];
  }
  return out;
}

/**
 * Wear an item. Shirts and pants change max HP, so the hero keeps the same
 * *missing* health rather than being healed for free by changing clothes.
 */
export function equip(state, id) {
  const item = itemById(id);
  const p = state.player;
  if (!item) return { ok: false, message: 'No such item' };
  if (!owns(state, id)) return { ok: false, message: 'You do not own that' };

  p.equipped = p.equipped || {};
  const slot = item.slot;
  if (p.equipped[slot] === id) return { ok: true, message: `${item.name} is already on` };

  if (slot === 'shirt' || slot === 'pants') {
    const before = outfitBonus(state);
    p.equipped[slot] = id;
    const after = outfitBonus(state);
    const delta = after - before;
    if (delta !== 0) {
      p.maxHp = Math.max(1, p.maxHp + delta);
      // Keep the same absolute HP, clamped into the new range.
      p.hp = Math.min(p.maxHp, Math.max(1, p.hp + Math.max(0, delta)));
    }
  } else {
    p.equipped[slot] = id;
  }

  return { ok: true, message: `${item.name} equipped` };
}

/** What a chest or a monster hands over, by region. */
export const LOOT_TABLE = {
  forest: 'shirt_leather',
  marsh: 'blade_iron',
  ruins: 'blade_ember',
  ember: 'shirt_plate',
};

/** Items a monster can drop, so a lucky kill is worth something. */
export const MONSTER_DROPS = [
  'blade_iron',
  'blade_cleaver',
  'shirt_leather',
  'pants_leather',
  'blade_ember',
  'shirt_plate',
  'pants_plate',
];
