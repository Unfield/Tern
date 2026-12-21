import { describe, expect, it } from 'vitest';
import { cardRoom, contactRows, mailHref, opensOnTap, personSubtitle, presenceKey, presences, presenceTone, telHref } from './person.js';

describe('person', () => {
	it('maps presences to tones and text keys', () => {
		expect(presences.map(presenceTone)).toEqual(['success', 'danger', 'danger', 'warning', 'neutral']);
		expect(presences.map(presenceKey)).toEqual(['available', 'busy', 'doNotDisturb', 'away', 'offline']);
	});

	it('joins title and department', () => {
		expect(personSubtitle({ title: 'Engineer', department: 'Platform' })).toBe('Engineer · Platform');
		expect(personSubtitle({ title: 'Engineer' })).toBe('Engineer');
		expect(personSubtitle({ department: ' Platform ' })).toBe('Platform');
		expect(personSubtitle({ title: '', department: null })).toBe('');
	});

	it('makes tel: and mailto: links', () => {
		expect(telHref('+49 (30) 1234-567')).toBe('tel:+49301234567');
		expect(telHref('030 / 12 34 56')).toBe('tel:030123456');
		expect(telHref(' 555.0100 ext. 12')).toBe('tel:555010012');
		expect(telHref('+1 555 0100,,42#')).toBe('tel:+15550100,,42#');
		expect(mailHref(' ada@example.com ')).toBe('mailto:ada@example.com');
	});

	it('lists the contact rows a person has', () => {
		expect(contactRows({ id: 1, name: 'Ada' })).toEqual([]);
		expect(contactRows({ id: 1, name: 'Ada', email: 'ada@example.com', mobile: '+49 170 1', office: 'Berlin', phone: '  ' })).toEqual([
			{ kind: 'email', value: 'ada@example.com', href: 'mailto:ada@example.com' },
			{ kind: 'mobile', value: '+49 170 1', href: 'tel:+491701' },
			{ kind: 'office', value: 'Berlin' }
		]);
	});

	it('opens a hover card on a tap on touch screens and natively', () => {
		expect(opensOnTap('touch', false, false)).toBe(true);
		expect(opensOnTap('mouse', false, false)).toBe(false);
		// A keyboard's click on a desktop does what the trigger does.
		expect(opensOnTap('', false, false)).toBe(false);
		expect(opensOnTap(undefined, true, false)).toBe(true);
		// A mouse on a tablet that reports no hover still hovers.
		expect(opensOnTap('mouse', true, false)).toBe(false);
		expect(opensOnTap(undefined, false, true)).toBe(true);
	});
});

describe('cardRoom', () => {
	it('keeps the side a card fits on, else takes the roomier one and caps the height', () => {
		expect(cardRoom({ top: 100, bottom: 120 }, 800, 'bottom', 300, 34)).toEqual({ side: 'bottom', maxHeight: 630 });
		expect(cardRoom({ top: 600, bottom: 620 }, 800, 'bottom', 300, 34)).toEqual({ side: 'top', maxHeight: 550 });
		expect(cardRoom({ top: 350, bottom: 370 }, 720, 'bottom', 500, 34)).toEqual({ side: 'bottom', maxHeight: 300 });
		expect(cardRoom({ top: 300, bottom: 320 }, 720, 'top', 200, 34)).toEqual({ side: 'top', maxHeight: 250 });
	});
});
