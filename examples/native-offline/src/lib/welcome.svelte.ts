// The onboarding's state. Its names are those of globals on purpose: a
// module's top-level names must stay its own in the native bundle, in
// both engines, and never replace what Tern or the host use (the bundle
// once ran as one script in tern native dev, where `app` here replaced
// the global app the host calls).

export const app = $state({ phase: 'app' as 'app' | 'onboarding', done: 0 });

export const document = { title: 'the onboarding' };
export const navigator = { step: 'welcome' };
export const crypto = { kind: 'none' };
export const console = { lines: [] as string[] };
export function setTimeout(f: () => void): void {
	f();
}
export function queueMicrotask(f: () => void): void {
	f();
}

/** Ends the onboarding: the root layout shows its page again. */
export function finish(): void {
	queueMicrotask(() => console.lines.push('finished'));
	setTimeout(() => {
		app.done++;
		app.phase = 'app';
	});
}
