import { readFileSync, writeFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';

export const root = fileURLToPath(new URL('../', import.meta.url));
const semver = /^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)$/;
const metadata = [
  'internal/buildinfo/version.go',
  'build/darwin/Info.plist', 'build/darwin/Info.dev.plist',
  'build/ios/Info.plist', 'build/ios/Info.dev.plist',
  'build/windows/info.json', 'build/windows/wails.exe.manifest',
  'build/windows/msix/template.xml', 'build/windows/msix/app_manifest.xml',
  'build/windows/nsis/wails_tools.nsh', 'build/linux/nfpm/nfpm.yaml',
];
const read = (base, path) => readFileSync(resolve(base, path), 'utf8');

export function readVersion(base = root) {
  const match = read(base, 'build/config.yml').match(/^  version: "([^"]+)"/m);
  if (!match || !semver.test(match[1])) throw new Error('Expected a stable X.Y.Z version in build/config.yml');
  return match[1];
}

export function checkVersion(base = root, tag = '') {
  const version = readVersion(base);
  if (tag && tag !== `v${version}`) throw new Error(`Tag ${tag} does not match v${version}`);
  const pkg = JSON.parse(read(base, 'frontend/package.json'));
  const lock = JSON.parse(read(base, 'frontend/package-lock.json'));
  if ([pkg.version, lock.version, lock.packages[''].version].some(v => v !== version)) {
    throw new Error('Frontend package versions do not match build/config.yml');
  }
  for (const path of metadata) {
    // All generated platform metadata must contain the configured release version.
    if (!read(base, path).includes(version)) throw new Error(`Version mismatch in ${path}`);
  }
  if(read(base,'internal/buildinfo/version.go').match(/^const Version = "([^"]+)"/m)?.[1]!==version) throw new Error('Embedded updater version mismatch');
  const win = JSON.parse(read(base, 'build/windows/info.json'));
  if (win.fixed.file_version !== version || win.info['0409'].ProductVersion !== version) {
    throw new Error('Windows executable version mismatch');
  }
  for (const path of ['build/darwin/Info.plist', 'build/darwin/Info.dev.plist']) {
    const xml = read(base, path);
    for (const key of ['CFBundleVersion', 'CFBundleShortVersionString']) {
      const value = xml.match(new RegExp(`<key>${key}</key>\\s*<string>([^<]+)</string>`))?.[1];
      if (value !== version) throw new Error(`${key} mismatch in ${path}`);
    }
  }
  return version;
}

export function setVersion(version, base = root) {
  if (!semver.test(version) || version.split('.').some(n => Number(n) > 65535)) {
    throw new Error('Use X.Y.Z with components between 0 and 65535');
  }
  const old = readVersion(base);
  const escaped = old.replaceAll('.', '\\.');
  const updates = new Map();
  for (const path of ['build/config.yml', ...metadata]) {
    updates.set(path, read(base, path).replace(new RegExp(`(?<![\\d.])${escaped}(?!\\d)`, 'g'), version));
  }
  for (const path of ['frontend/package.json', 'frontend/package-lock.json']) {
    const data = JSON.parse(read(base, path));
    data.version = version;
    if (data.packages) data.packages[''].version = version;
    updates.set(path, `${JSON.stringify(data, null, 2)}\n`);
  }
  for (const [path, content] of updates) writeFileSync(resolve(base, path), content);
  return checkVersion(base);
}

if (process.argv[1] && import.meta.url === pathToFileURL(resolve(process.argv[1])).href) {
  try {
    const [command, value] = process.argv.slice(2);
    if (command === 'check') console.log(checkVersion(root, value));
    else if (command === 'set' && value) console.log(setVersion(value));
    else throw new Error('Usage: node scripts/version.mjs check [vX.Y.Z] | set X.Y.Z');
  } catch (error) {
    console.error(error.message);
    process.exitCode = 1;
  }
}
