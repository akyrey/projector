import { expect, test } from './fixture';

const API = `commands:
  start:
    description: Start the server
    cmd: "echo '\\u001b[32mready\\u001b[0m'; sleep 60"
    depends_on: ["^lib:start"]
  greet:
    description: Say hello
    cmd: echo hello
    aliases: [hi]
  broken:
    cmd: "echo about to fail; exit 3"
info:
  - name: Where
    cmd: echo over here
`;
const LIB = `commands:
  start:
    cmd: echo lib started
`;

test('runs a command with arguments and shows its output', async ({ page, server }) => {
  server.folder('api', API);
  const problems: string[] = [];
  let streams = 0;
  page.on('request', (r) => r.url().endsWith('/stream') && streams++);
  page.on('console', (m) => m.type() === 'error' && problems.push(m.text()));
  await page.goto(await server.start(['api']));

  const greet = page.getByTestId('command-greet');
  await expect(greet).toContainText('Say hello');
  await expect(page).not.toHaveURL(/token/);
  await greet.getByRole('button', { name: 'Run greet' }).click();
  await expect(page.getByTestId('output')).toHaveText('hello\n');

  await greet.getByText('Details').click();
  await expect(greet).toContainText('hi');
  await greet.getByLabel('Extra arguments').fill(`"a  b" $HOME`);
  await greet.getByLabel('Extra arguments').press('Enter');
  await expect(page.getByTestId('output')).toHaveText('hello a  b $HOME\n');
  await expect(page.getByLabel('Activity').getByText('done')).toHaveCount(2);
  expect(problems).toEqual([]);
  expect(streams).toBe(2); // one per run, also once it has finished
});

test('stops a long-running command, after its dependency in another project', async ({ page, server }) => {
  server.folder('api', API);
  server.folder('lib', LIB);
  await page.goto(await server.start(['api', 'lib']));

  const start = page.getByTestId('command-start');
  await expect(start).toContainText('start in lib');
  await start.getByRole('button', { name: 'Run start' }).click();
  await expect(page.getByTestId('output')).toContainText('lib started');
  await expect(page.getByTestId('output')).toContainText('ready');
  await expect(page.getByTestId('output')).not.toContainText('[32m');
  await start.getByRole('button', { name: 'Stop start' }).click();
  await expect(start.getByRole('button', { name: 'Run start' })).toBeVisible();
  await expect(page.getByLabel('Activity')).toContainText('stopped');
});

test('explains a failure', async ({ page, server }) => {
  server.folder('api', API);
  await page.goto(await server.start(['api']));
  await page.getByRole('button', { name: 'Run broken' }).click();
  await expect(page.getByLabel('Activity').getByRole('alert')).toContainText('broken failed (code 3)');
  await expect(page.getByTestId('output')).toContainText('about to fail');
});

test('adds the first project, then removes it', async ({ page, server }) => {
  const path = server.folder('my-api', API);
  await page.goto(await server.start([]));
  await expect(page.getByRole('heading', { name: 'Add your first project' })).toBeVisible();

  await page.getByRole('main').getByRole('button', { name: 'Add project' }).click();
  const dialog = page.getByRole('dialog');
  await dialog.getByLabel('Folder').fill(`${path}-typo`);
  await dialog.getByRole('button', { name: 'Add project' }).click();
  await expect(dialog.getByRole('alert')).toContainText('does not exist');
  await dialog.getByLabel('Folder').fill(path);
  await expect(dialog.getByLabel('Name')).toHaveValue('my-api');
  await dialog.getByRole('button', { name: 'Add project' }).click();
  await expect(dialog).toBeHidden();
  await expect(page.getByTestId('command-greet')).toBeVisible();

  await page.getByRole('button', { name: 'Remove…' }).click();
  await page.getByRole('dialog').getByRole('button', { name: 'Remove' }).click();
  await expect(page.getByRole('heading', { name: 'Add your first project' })).toBeVisible();
});

test('shows a broken config in the project, not as a blank page', async ({ page, server }) => {
  server.folder('api', 'commands: [nope');
  await page.goto(await server.start(['api']));
  await expect(page.getByRole('main').getByRole('alert')).toContainText('cannot be read');
});

test('shows info items and opens projects from the dependencies', async ({ page, server }) => {
  server.folder('api', API);
  server.folder('lib', LIB);
  const link = await server.start(['api', 'lib']);
  await page.goto(link);
  await page.getByRole('button', { name: 'Show', exact: true }).click();
  await expect(page.getByText('over here')).toBeVisible();

  await page.getByRole('button', { name: 'Dependencies' }).click();
  await page.getByRole('button', { name: 'Open lib' }).click();
  await expect(page.getByRole('heading', { name: 'lib', level: 1 })).toBeVisible();
  await page.reload();
  await expect(page.getByRole('heading', { name: 'lib', level: 1 })).toBeVisible();
});

test('asks for the link when the token is missing or old', async ({ page, server }) => {
  const link = await server.start([]);
  await page.goto(link.split('#')[0]);
  await expect(page.getByRole('heading', { name: 'Not signed in' })).toBeVisible();
  await page.goto(`${link.split('#')[0]}?again#token=abc123`);
  await expect(page.getByRole('heading', { name: 'Not signed in' })).toBeVisible();
});

test('explains a missing program and copies a report', async ({ page, context, server }) => {
  server.folder('api', 'commands:\n  build:\n    cmd: no-such-program --now\n');
  await context.grantPermissions(['clipboard-read', 'clipboard-write']);
  await page.goto(await server.start(['api']));
  await page.getByRole('button', { name: 'Run build' }).click();
  await expect(page.getByLabel('Activity').getByRole('alert')).toContainText('"no-such-program" is not installed');
  await page.getByRole('button', { name: 'Copy output' }).click();
  await expect(page.getByRole('button', { name: 'Copied' })).toBeVisible();
  expect(await page.evaluate(() => navigator.clipboard.readText())).toMatch(/^Command: api build\nResult: failed: /);
});

test('keeps favourites, which run from any project', async ({ page, server }) => {
  server.folder('api', API);
  server.folder('lib', LIB);
  await page.goto(await server.start(['api', 'lib']));
  await page.getByRole('button', { name: 'Favourite greet' }).click();
  await expect(page.getByRole('main').getByRole('listitem').first()).toContainText('greet');

  await page.getByRole('navigation').getByRole('button', { name: 'lib' }).click();
  await page.reload();
  const favourites = page.getByTestId('favourites');
  await favourites.getByRole('button', { name: 'Run greet in api' }).click();
  await expect(page.getByTestId('output')).toHaveText('hello\n');

  await favourites.getByRole('button', { name: 'greet api' }).click();
  await page.getByRole('button', { name: 'Favourite greet' }).click();
  await expect(favourites).toBeHidden();
});

test('finds and runs a command from the keyboard', async ({ page, server }) => {
  server.folder('api', API);
  server.folder('lib', LIB);
  await page.goto(await server.start(['api', 'lib']));
  await expect(page.getByTestId('command-greet')).toBeVisible();

  await page.keyboard.press('ControlOrMeta+k');
  const input = page.getByRole('combobox', { name: 'Search projects' });
  await expect(input).toBeFocused();
  await input.fill('start');
  await expect(page.getByRole('option')).toHaveCount(2);
  await input.press('ArrowDown');
  await input.press('Enter');
  await expect(page.getByRole('dialog')).toBeHidden();
  await expect(page.getByRole('heading', { name: 'lib', level: 1 })).toBeVisible();
  await expect(page.getByTestId('output')).toHaveText('lib started\n');

  await page.keyboard.press('ControlOrMeta+k');
  await input.fill('zzz');
  await expect(page.getByText('Nothing matches.')).toBeVisible();
  await page.keyboard.press('Escape');
  await expect(page.getByRole('dialog')).toBeHidden();
});
