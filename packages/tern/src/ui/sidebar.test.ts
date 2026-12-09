import { describe, expect, test } from 'vitest';
import { sidebarCurrent, sidebarMatch } from './sidebar.js';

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
