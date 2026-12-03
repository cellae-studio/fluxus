import test from 'node:test';
import assert from 'node:assert/strict';
import { createReaderSession } from '../src/lib/reader/session.ts';

function deferred() {
 let resolve, reject;
 const promise = new Promise((yes, no) => { resolve = yes; reject = no; });
 return { promise, resolve, reject };
}

test('restore waits for dispatched writes and blocks destroy-time saves from the old reader', async () => {
 const session = createReaderSession();
 const old = session.capture();
 const pending = deferred();
 const order = [];
 const write = session.write(old, async () => { order.push('write started'); await pending.promise; order.push('write finished'); });
 const drain = session.suspend().then(() => order.push('restore may begin'));
 assert.equal(session.current(old), false);
 assert.equal(await session.write(old, async () => assert.fail('old reader wrote during restore')), undefined);
 await Promise.resolve();
 assert.deepEqual(order, ['write started']);
 pending.resolve();
 await Promise.all([write, drain]);
 assert.deepEqual(order, ['write started', 'write finished', 'restore may begin']);
 session.resume();
 assert.equal(session.current(old), false);
 await session.write(session.capture(), async () => order.push('new library write'));
 assert.equal(order.at(-1), 'new library write');
});

test('a full-text request finishing after restore cannot cache into reused article IDs', async () => {
 const session = createReaderSession();
 const old = session.capture();
 const fetch = deferred();
 const writes = [];
 const request = (async () => {
  const text = await fetch.promise;
  await session.write(old, async () => writes.push({ id: 1, text }));
 })();
 await session.suspend();
 session.resume();
 fetch.resolve('text from the old library');
 await request;
 assert.deepEqual(writes, []);
 await session.write(session.capture(), async () => writes.push({ id: 1, text: 'restored article' }));
 assert.deepEqual(writes, [{ id: 1, text: 'restored article' }]);
});

test('failed writes are drained without leaving the session permanently suspended', async () => {
 const session = createReaderSession();
 const pending = deferred();
 const write = session.write(session.capture(), () => pending.promise);
 const rejected = assert.rejects(write, /disk full/);
 const drain = session.suspend();
 pending.reject(new Error('disk full'));
 await Promise.all([rejected, drain]);
 session.resume();
 assert.equal(await session.write(session.capture(), async () => 'ok'), 'ok');
});
