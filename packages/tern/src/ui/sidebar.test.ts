import { describe, expect, test } from 'vitest';
import { sidebarCurrent, sidebarGroupId, sidebarHere, sidebarMatch } from './sidebar.js';

const hrefs = ['/', '/projects', '/projects/prj_x', '/projects/prj_y', '/audit', '/settings', '/settings/team'];

describe('sidebarMatch', () => {
	test('an exact URL wins', () => {
		expect(sidebarMatch(hrefs, '/audit')).toBe('/audit');
		expect(sidebarMatch(hrefs, '/')).toBe('/');
	});
	test('a page under a link marks it', () => {
		expect(sidebarMatch(hrefs, '/audit/xyz')).toBe('/audit');
		expect(sidebarMatch(hrefs, '/support/tkt_1')).toBe('');
	});
	test('the most specific link wins', () => {
		expect(sidebarMatch(hrefs, '/projects/prj_x/deployments')).toBe('/projects/prj_x');
		expect(sidebarMatch(hrefs, '/settings/team/invite')).toBe('/settings/team');
		expect(sidebarMatch(hrefs, '/projects/new')).toBe('/projects');
	});
	test('only whole segments match, and trailing slashes do not count', () => {
		expect(sidebarMatch(hrefs, '/auditing')).toBe('');
		expect(sidebarMatch(hrefs, '/audit/')).toBe('/audit');
		expect(sidebarMatch(['/audit/'], '/audit/x')).toBe('/audit');
	});
	test('the root matches only itself', () => {
		expect(sidebarMatch(['/'], '/elsewhere')).toBe('');
	});
});

describe('sidebarCurrent', () => {
	test('page on the page itself, true on its section', () => {
		expect(sidebarCurrent('/audit', '/audit', '/audit')).toBe('page');
		expect(sidebarCurrent('/audit', '/audit', '/audit/xyz')).toBe('true');
		expect(sidebarCurrent('/settings', '/audit', '/audit')).toBeUndefined();
	});
	test('an override marks the link as the section, not the page', () => {
		const match = sidebarMatch(hrefs, '/projects/prj_x');
		expect(sidebarCurrent('/projects/prj_x', match, '/services/svc_y')).toBe('true');
		expect(sidebarCurrent('/projects', match, '/services/svc_y')).toBeUndefined();
	});
	test('nothing is current when nothing matches', () => {
		expect(sidebarCurrent('/', '', '/x')).toBeUndefined();
	});
});

describe('sidebarHere', () => {
	const groups = [
		{ label: 'Home', items: [{ href: '/' }] },
		{ label: 'Services', id: 'services', collapsible: true, items: [{ href: '/email' }, { href: '/projects', items: [{ href: '/projects/x' }] }] },
		{ label: 'Access', collapsible: true, items: [{ href: '/team' }] },
		{ collapsible: true, items: [{ href: '/plain' }] }
	];
	test('names the foldable group with the link, by id or label', () => {
		expect(sidebarHere(groups, '/email')).toEqual(['services']);
		expect(sidebarHere(groups, '/projects/x')).toEqual(['services']);
		expect(sidebarHere(groups, '/team')).toEqual(['Access']);
	});
	test('leaves out groups that cannot be folded, and nothing matches no link', () => {
		expect(sidebarHere(groups, '/')).toEqual([]);
		expect(sidebarHere(groups, '/plain')).toEqual([]);
		expect(sidebarHere(groups, '')).toEqual([]);
	});
	test('a group without id and label has an empty id', () => {
		expect(sidebarGroupId(groups[3]!)).toBe('');
	});
});
