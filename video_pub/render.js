const { chromium } = require('playwright');
const fs = require('fs');
(async () => {
  const [,, out, fps, from, to, only] = process.argv;
  fs.mkdirSync(out, { recursive: true });
  const b = await chromium.launch();
  const p = await b.newPage({ viewport: { width: 1080, height: 1920 }, deviceScaleFactor: 1 });
  await p.goto('file://' + __dirname + '/' + (process.env.PAGE||'index.html'));
  await p.evaluate(() => document.fonts.ready);
  if (process.env.CALM) await p.evaluate(() => { window.CALM = true; });
  await p.waitForTimeout(800);
  const F = +fps;
  const frames = only ? only.split(',').map(Number) : null;
  const list = frames || [...Array(Math.round((+to - +from) * F)).keys()].map(i => +from + i / F);
  let n = 0;
  for (const t of list) {
    await p.evaluate(t => window.render(t), t / (+process.env.SCALE || 1));
    await p.waitForFunction(() => [...document.images].every(i => i.complete));
    const name = frames ? `t_${t}` : String(Math.round(t * F)).padStart(5, '0');
    await p.screenshot({ path: `${out}/${name}.jpg`, type: 'jpeg', quality: 92 });
    n++;
  }
  await b.close();
  console.log('frames', n);
})();
