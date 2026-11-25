const { test } = require('node:test');
const assert = require('node:assert/strict');
const child = require('node:child_process');
const hook = require.resolve('../bootstrap/packs/core/overlay/per-provider/pi/.pi/extensions/gc-hooks.js');

for (const prime of ['', 'startup handoff']) {
  test(`four prompts, startup=${JSON.stringify(prime)}`, t => {
    t.mock.method(process, 'cwd', () => '/work');
    const oldClock = process.env.GC_INJECT_CLOCK;
    process.env.GC_INJECT_CLOCK = '0';
    t.after(() => {
      if (oldClock === undefined) delete process.env.GC_INJECT_CLOCK;
      else process.env.GC_INJECT_CLOCK = oldClock;
    });
    let turn = 0;
    t.mock.method(child, 'execFileSync', (bin, args, options) => {
      assert.equal(bin, 'gc');
      assert.equal(options.env.GC_INJECT_CLOCK, '0');
      return {prime, hook: 'work', nudge: turn === 2 ? 'nudge' : '', mail: `mail ${turn}`}[args[0]];
    });
    delete require.cache[hook];
    const handlers = {};
    require(hook)({on(name, fn) { handlers[name] = fn; }});
    const ctx = {cwd: '/work'};
    handlers.session_start({}, ctx);
    for (turn = 1; turn <= 4; turn++) {
      const result = handlers.before_agent_start({systemPrompt: 'base'}, ctx);
      assert.equal(result.systemPrompt, turn === 1 && prime ? `base\n\n${prime}` : undefined);
      assert.deepEqual(result.message, {customType: 'gc-context', display: false,
        content: ['work', turn === 2 ? 'nudge' : '', `mail ${turn}`].filter(Boolean).join('\n\n')});
    }
    handlers.session_start({reason: 'resume'}, ctx);
    assert.equal(handlers.before_agent_start({systemPrompt: 'base'}, ctx).systemPrompt,
      prime ? `base\n\n${prime}` : undefined);
  });
}
