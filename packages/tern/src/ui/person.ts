// PersonCard's data and the pure helpers behind it.

/** HoverCard's context: what it shows is in its card, popover or sheet, which give it a frame. */
export const hoverCardKey = Symbol('tern-hovercard');

/**
 * Whether a person can be reached now: available, busy (in a call or a
 * meeting), do-not-disturb (notifications muted), away (idle or stepped
 * out), or offline.
 */
export type Presence = 'available' | 'busy' | 'do-not-disturb' | 'away' | 'offline';

/** The presences, in the order an app usually lists them. */
export const presences: readonly Presence[] = ['available', 'busy', 'do-not-disturb', 'away', 'offline'];

/** A person as PersonCard shows them. Only id and name are needed; a missing field leaves its row out. */
export type PersonCardData = {
	id: string | number;
	name: string;
	/** An image URL; the initials without it, or when it fails to load. */
	avatar?: string | null;
	presence?: Presence | null;
	/** The job title, such as "Engineering Manager". */
	title?: string | null;
	department?: string | null;
	company?: string | null;
	/** A line of their own, such as "In a meeting until 14:00". */
	status?: string | null;
	email?: string | null;
	/** The work phone. */
	phone?: string | null;
	mobile?: string | null;
	/** The office or location, such as "Berlin, 3rd floor". */
	office?: string | null;
	/** Who they report to: a row of its own, which calls onperson. */
	manager?: PersonCardData | null;
};

/** The StatusDot tone of a presence. Busy and do-not-disturb share red; the dot on the avatar tells them apart by a bar. */
export function presenceTone(p: Presence): 'success' | 'warning' | 'danger' | 'neutral' {
	switch (p) {
		case 'available':
			return 'success';
		case 'busy':
		case 'do-not-disturb':
			return 'danger';
		case 'away':
			return 'warning';
		default:
			return 'neutral';
	}
}

/** The key of a presence's text in Tern's texts: tern.ui.person.<key>. */
export function presenceKey(p: Presence): string {
	return p === 'do-not-disturb' ? 'doNotDisturb' : p;
}

/** "Title · Department", or whichever of the two there is; empty without either. */
export function personSubtitle(p: Pick<PersonCardData, 'title' | 'department'>): string {
	return [p.title, p.department]
		.map((s) => s?.trim())
		.filter(Boolean)
		.join(' · ');
}

/** A tel: link for a phone number as people write it: "+49 (30) 1234-567" dials +49301234567. */
export function telHref(number: string): string {
	const n = number.trim();
	const plus = n.startsWith('+') ? '+' : '';
	return `tel:${plus}${n.replace(/[^0-9*#,;]/g, '')}`;
}

/** A mailto: link for an address. */
export function mailHref(address: string): string {
	return `mailto:${address.trim()}`;
}

export type ContactRow = { kind: 'email' | 'phone' | 'mobile' | 'office'; value: string; href?: string };

/** The contact rows of a person, in order, without the fields they don't have. */
export function contactRows(p: PersonCardData): ContactRow[] {
	const out: ContactRow[] = [];
	const v = (s: string | null | undefined) => s?.trim() || '';
	if (v(p.email)) out.push({ kind: 'email', value: v(p.email), href: mailHref(v(p.email)) });
	if (v(p.phone)) out.push({ kind: 'phone', value: v(p.phone), href: telHref(v(p.phone)) });
	if (v(p.mobile)) out.push({ kind: 'mobile', value: v(p.mobile), href: telHref(v(p.mobile)) });
	if (v(p.office)) out.push({ kind: 'office', value: v(p.office) });
	return out;
}

/**
 * Whether a click on a HoverCard's trigger opens it, as a tap, rather than
 * doing what the trigger does: on a touch screen (the press's pointerType),
 * on a device without hover unless the press was a mouse's, and natively.
 */
export function opensOnTap(pointerType: string | undefined, hoverNone: boolean, native: boolean): boolean {
	if (native || pointerType === 'touch') return true;
	return hoverNone && pointerType !== 'mouse';
}

/**
 * Where a HoverCard's card goes above or below its trigger, and how tall it
 * may be there: the side asked for when the card fits, else the side with
 * more room, and the room it has, so a tall card scrolls rather than
 * covering its trigger. chrome is the card's padding and border.
 */
export function cardRoom(anchor: { top: number; bottom: number }, viewportHeight: number, side: 'top' | 'bottom', height: number, chrome = 0, gap = 16): { side: 'top' | 'bottom'; maxHeight: number } {
	const below = Math.max(0, viewportHeight - anchor.bottom - gap);
	const above = Math.max(0, anchor.top - gap);
	const want = side === 'bottom' ? below : above;
	const chosen = height + chrome <= want ? side : below >= above ? 'bottom' : 'top';
	return { side: chosen, maxHeight: Math.max(0, Math.floor((chosen === 'bottom' ? below : above) - chrome)) };
}
