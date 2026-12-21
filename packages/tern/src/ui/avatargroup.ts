// AvatarGroup's pure helpers: which people get a circle, and where.

/** A person in an AvatarGroup. Without src, or when it fails to load, the circle shows the initials. */
export type AvatarPerson = { name: string; src?: string | null };

/** The initials Avatar shows for a name: the first letters of its first two words. */
export function initials(name: string): string {
	return name
		.split(/\s+/)
		.filter(Boolean)
		.slice(0, 2)
		.map((w) => [...w][0]!.toUpperCase())
		.join('');
}

/**
 * The circles of a group of people: at most max (1 to 4), in the people's
 * order. With more people than circles and more set, the last circle is
 * "+N" for the rest instead of a face; without more, the rest are left out.
 */
export function avatarSlots(people: readonly AvatarPerson[], max = 2, more = false): { shown: AvatarPerson[]; rest: number } {
	const m = Math.min(4, Math.max(1, Math.floor(max) || 1));
	if (people.length <= m) return { shown: people.slice(), rest: 0 };
	const faces = more && m > 1 ? m - 1 : m;
	return { shown: people.slice(0, faces), rest: people.length - faces };
}

/** Where circle i of n sits, as fractions of the group's size: its left and top edge, and its diameter. */
export function avatarPlace(i: number, n: number): { x: number; y: number; d: number } {
	switch (n) {
		case 1:
			return { x: 0, y: 0, d: 1 };
		case 2:
			return i === 0 ? { x: 0, y: 0, d: 0.66 } : { x: 0.34, y: 0.34, d: 0.66 };
		case 3:
			return [
				{ x: 0.22, y: 0, d: 0.56 },
				{ x: 0, y: 0.44, d: 0.56 },
				{ x: 0.44, y: 0.44, d: 0.56 }
			][i]!;
		default:
			return { x: (i % 2) * 0.5, y: Math.floor(i / 2) * 0.5, d: 0.5 };
	}
}
