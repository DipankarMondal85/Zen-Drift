import test from 'node:test';
import assert from 'node:assert/strict';
import { createGame } from '../public/game/engine/game.js';

test('a run starts somewhere new each time', () => {
  const spots = new Set();
  for (let seed = 1; seed <= 12; seed += 1) {
    const s = createGame({ seed });
    spots.add(`${Math.round(s.player.x / 64)}:${Math.round(s.player.y / 64)}`);
  }
  assert.ok(spots.size >= 6, `spawns should vary, saw ${spots.size} of 12`);
});

test('the hero wakes on open ground, never inside rock', () => {
  for (let seed = 1; seed <= 10; seed += 1) {
    const s = createGame({ seed });
    const p = s.player;
    assert.ok(p.x > 0 && p.y > 0, 'the hero has a position');
    const tile = Math.floor(p.x / 32) + Math.floor(p.y / 32) * 96;
    assert.equal(s.world.solid[tile], 0, `seed ${seed} spawned inside a wall`);
  }
});

test('nothing is waiting within reach when the run begins', () => {
  for (let seed = 1; seed <= 8; seed += 1) {
    const s = createGame({ seed });
    for (const m of s.monsters) {
      const d = Math.hypot(m.x - s.player.x, m.y - s.player.y);
      assert.ok(d > 150, `seed ${seed}: a monster started ${Math.round(d)}px away`);
    }
  }
});
