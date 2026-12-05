import { test } from 'node:test';
import assert from 'node:assert/strict';
import { cpSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { checkVersion, readVersion, root, setVersion } from './version.mjs';

function fixture(t) {
  const dir = mkdtempSync(join(tmpdir(), 'fluxus-version-'));
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  cpSync(join(root, 'internal/buildinfo'), join(dir, 'internal/buildinfo'), { recursive: true });
  cpSync(join(root, 'build'), join(dir, 'build'), { recursive: true });
  cpSync(join(root, 'frontend/package.json'), join(dir, 'frontend/package.json'), { recursive: true });
  cpSync(join(root, 'frontend/package-lock.json'), join(dir, 'frontend/package-lock.json'));
  return dir;
}

test('release tag must match the configured version', () => {
  assert.throws(() => checkVersion(root, 'v999.999.999'), /does not match/);
});

test('version bump updates package, lockfile and platform metadata together', t => {
  const dir = fixture(t);
  assert.equal(setVersion('12.34.56', dir), '12.34.56');
  assert.equal(checkVersion(dir, 'v12.34.56'), '12.34.56');
  assert.match(readFileSync(join(dir,'internal/buildinfo/version.go'),'utf8'), /const Version = "12\.34\.56"/);
  assert.match(readFileSync(join(dir, 'build/windows/msix/template.xml'), 'utf8'), /Version="12\.34\.56\.0"/);
});

test('rejects stale lockfile and mixed macOS bundle versions', t => {
  const dir = fixture(t);
  setVersion('1.2.3', dir);
  const path = join(dir, 'frontend/package-lock.json');
  const lock = JSON.parse(readFileSync(path, 'utf8'));
  lock.packages[''].version = '0.0.0';
  writeFileSync(path, JSON.stringify(lock));
  assert.throws(() => checkVersion(dir), /Frontend package versions/);
  setVersion('1.2.3', dir);
  const plist = join(dir, 'build/darwin/Info.plist');
  writeFileSync(plist, readFileSync(plist, 'utf8').replace('<string>1.2.3</string>', '<string>1.2.2</string>'));
  assert.throws(() => checkVersion(dir), /mismatch/);
});

test('invalid versions fail before changing metadata', t => {
  const dir = fixture(t);
  const before = readVersion(dir);
  for (const version of ['v1.0.0', '01.0.0', '1.0.0-rc.1', '65536.0.0', '../1']) {
    assert.throws(() => setVersion(version, dir));
    assert.equal(readVersion(dir), before);
  }
});
