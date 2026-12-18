import assert from 'node:assert/strict';


export async function pickRepository(page, key, route, report) {
  const org = key.split('/')[0];
  const canvas = page.locator('.mesh-gl-canvas:visible');
  const point = async (kind, id) => {
    const target = await page.waitForFunction(({kind,id}) => {
      const view = window.__DARKMATTER_WORKSPACE__;
      const hit = view.getGalaxyTarget?.('pane_1', kind, id);
      if (!hit?.settled || hit.obscured) return false;
      const element = document.elementFromPoint(hit.x, hit.y);
      return element?.matches('.mesh-gl-canvas') && hit;
    }, {kind,id});
    return target.jsonValue();
  };
  assert.equal(await page.evaluate(() => typeof window.__DARKMATTER_WORKSPACE__.getGalaxyTarget), 'function');


  if (report.profile === 'large') {
    await page.locator('[data-lens-stat="galaxy_orgs"]:visible').click();
    const menu = page.locator('#popover-lens-explorer');
    await menu.getByText(org, {exact:true}).click();
    await menu.waitFor({state:'hidden'});
  }
  const label = await point('organization', org);
  if (report.profile === 'large') assert.equal(label.focused, true, 'Organizations focused a different cluster');
  report.pick = { route, label };
  await page.mouse.click(label.x, label.y);
  const focus = await page.waitForFunction(org => {
    const view = window.__DARKMATTER_WORKSPACE__;
    const hit = view.getGalaxyTarget('pane_1','organization',org);
    return hit?.focused && hit;
  }, org);
  report.pick.focus = await focus.jsonValue();
  const beacon = await point('repository', key);
  report.pick.beacon = beacon;
  assert.equal(beacon.org, org);
  assert.equal(beacon.obscured, false);
  assert.equal(await canvas.count(), 1);
  await page.mouse.move(beacon.x, beacon.y);
  const hover = await page.waitForFunction(key => {
    const hit = window.__DARKMATTER_WORKSPACE__.getGalaxyTarget('pane_1','repository',key);
    return hit?.hovered && !hit.obscured && hit;
  }, key);
  report.pick.hover = await hover.jsonValue();
  if (route === 'wheel') {
    await page.mouse.wheel(0, -Math.ceil(Math.log(beacon.distance / 2.8) / 0.00125));
  } else {
    await page.mouse.click(beacon.x, beacon.y);
  }
}
