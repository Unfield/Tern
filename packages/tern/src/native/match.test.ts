import { describe, expect, it } from 'vitest';
import { matchRoute, normalize, type NativeRoute } from './match.js';

// As tern gen writes them, in matching order (internal/codegen's golden).
const routes: NativeRoute[] = [
	{ id: '/api/ask', re: '^/api/ask$', params: [], server: true },
	{ id: '/notes/new', re: '^/notes/new$', params: [], server: false },
	{ id: '/notes/id.param.integer', re: '^/notes/([^/]+)$', params: [['id', 'param', 'integer']], server: false },
	{ id: '/notes/slug.param', re: '^/notes/([^/]+)$', params: [['slug', 'param', '']], server: true },
	{ id: '/c/code.param.custom', re: '^/c/([^/]+)$', params: [['code', 'param', 'custom']], server: false },
	{ id: '/docs/path.rest', re: '^/docs(?:/([^/]+(?:/[^/]+)*))?$', params: [['path', 'rest', '']], server: false },
	{ id: '/', re: '^$', params: [], server: false },
	{ id: '/lang.optional/about', re: '^(?:/([^/]+))?/about$', params: [['lang', 'optional', '']], server: false }
];

describe('matchRoute', () => {
	it('matches in order, with parameters and the built-in matchers', () => {
		expect(matchRoute(routes, '/')).toEqual({ id: '/', params: {}, server: false });
		expect(matchRoute(routes, '/notes/new')).toEqual({ id: '/notes/new', params: {}, server: false });
		expect(matchRoute(routes, '/notes/42/')).toEqual({ id: '/notes/id.param.integer', params: { id: '42' }, server: false });
		expect(matchRoute(routes, '/notes/hello')).toEqual({ id: '/notes/slug.param', params: { slug: 'hello' }, server: true });
		expect(matchRoute(routes, '/notes/99999999999999999999')?.id).toBe('/notes/slug.param');
		expect(matchRoute(routes, '/notes/-9223372036854775808')?.id).toBe('/notes/id.param.integer');
		expect(matchRoute(routes, '/api/ask')).toEqual({ id: '/api/ask', params: {}, server: true });
		expect(matchRoute(routes, '/nowhere')).toBeNull();
	});

	it('decodes parameters as the server does', () => {
		expect(matchRoute(routes, '/notes/a%2Fb')?.params).toEqual({ slug: 'a/b' });
		expect(matchRoute(routes, '/notes/gr%C3%BC%C3%9Fe')?.params).toEqual({ slug: 'grüße' });
		expect(matchRoute(routes, '/docs')).toEqual({ id: '/docs/path.rest', params: { path: '' }, server: false });
		expect(matchRoute(routes, '/docs/a/b')?.params).toEqual({ path: 'a/b' });
		expect(matchRoute(routes, '/about')).toEqual({ id: '/lang.optional/about', params: {}, server: false });
		expect(matchRoute(routes, '/de/about')?.params).toEqual({ lang: 'de' });
		expect(matchRoute(routes, '/notes/%E0%A4%A')).toBeNull();
	});

	it("marks a route with the app's own matcher unsure", () => {
		expect(matchRoute(routes, '/c/x1')).toEqual({ id: '/c/code.param.custom', params: { code: 'x1' }, server: false, unsure: true });
	});
});

describe('normalize', () => {
	it('drops the trailing slash and keeps an escaped slash in its segment', () => {
		expect(normalize('/')).toBe('');
		expect(normalize('/a/')).toBe('/a');
		expect(normalize('/a%2Fb/%25')).toBe('/a%2Fb/%25');
		expect(normalize('a')).toBeNull();
	});
});
