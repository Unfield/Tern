// queueMicrotask runs after the current job, in order with promise jobs.
const log = [];
queueMicrotask(() => log.push('a'));
Promise.resolve().then(() => log.push('b'));
queueMicrotask(() => log.push('c'));
log.push('sync');
let threw = false;
try {
	queueMicrotask(1);
} catch (e) {
	threw = e instanceof TypeError;
}
Promise.resolve().then(() => {
	globalThis.out = { log, threw };
});
