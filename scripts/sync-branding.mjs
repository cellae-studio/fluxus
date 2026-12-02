import { copyFileSync, mkdirSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

// build/fluxus.* are the source assets; keep framework-specific copies in sync.
const root = new URL('../', import.meta.url);
const files = [
  ['build/fluxus.png', 'build/appicon.png'],
  ['build/fluxus.png', 'build/ios/icon.png'],
  ['build/fluxus.svg', 'frontend/src/lib/assets/fluxus.svg'],
];
for (const [source, target] of files) {
  const destination = new URL(target, root);
  mkdirSync(fileURLToPath(new URL('.', destination)), { recursive: true });
  copyFileSync(new URL(source, root), destination);
}
