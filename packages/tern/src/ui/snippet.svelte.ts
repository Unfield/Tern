// The variant each Snippet group shows, such as which package manager:
// shared by every Snippet on the page, kept in localStorage across visits,
// and followed in other tabs through the storage event.

const prefix = 'tern.snippet.';

/** The chosen variant's label, per group. Written only in the browser. */
export const choices = $state<Record<string, string>>({});

let listening = false;

/** Reads a group's saved choice, and starts following other tabs. Call it in the browser. */
export function loadChoice(group: string) {
	if (typeof window === 'undefined') return;
	if (!listening) {
		listening = true;
		window.addEventListener('storage', (e) => {
			if (!e.key?.startsWith(prefix)) return;
			const g = e.key.slice(prefix.length);
			if (e.newValue) choices[g] = e.newValue;
			else delete choices[g];
		});
	}
	try {
		const saved = localStorage.getItem(prefix + group);
		if (saved && choices[group] !== saved) choices[group] = saved;
	} catch {
		// Storage can be off, as in some private windows: the choice lasts for the page.
	}
}

/** Chooses a group's variant on every Snippet, and remembers it. */
export function choose(group: string, label: string) {
	choices[group] = label;
	try {
		localStorage.setItem(prefix + group, label);
	} catch {
		// See loadChoice.
	}
}
