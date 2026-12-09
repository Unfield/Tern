// FilterBar's value: the chosen values of each filter, by its key. It posts
// as one field per value under the key, so ?status=failed&status=error&region=fra.

/** A field FilterBar filters by, such as a status, with the values it can take. */
export type Filter = {
	/** The query parameter it posts under. */
	key: string;
	label: string;
	options: { value: string; label: string }[];
	/** Whether several values can be chosen at once. */
	multiple?: boolean;
};

/** The chosen values of each filter, by key. A filter without values is left out. */
export type FilterValue = Record<string, string[]>;

/** Reads a FilterValue from a query string, keeping only known keys and values, in the options' order. */
export function filtersFromQuery(query: URLSearchParams | string, filters: Filter[]): FilterValue {
	const params = typeof query === 'string' ? new URLSearchParams(query) : query;
	const out: FilterValue = {};
	for (const f of filters) {
		const got = params.getAll(f.key);
		let values = f.options.map((o) => o.value).filter((v) => got.includes(v));
		if (!f.multiple) values = values.slice(0, 1);
		if (values.length) out[f.key] = values;
	}
	return out;
}

/** Writes a FilterValue into a query string, replacing the filters' keys and keeping other parameters. */
export function filtersToQuery(value: FilterValue, filters: Filter[], base?: URLSearchParams | string): URLSearchParams {
	const params = new URLSearchParams(base);
	for (const f of filters) {
		params.delete(f.key);
		for (const v of value[f.key] ?? []) params.append(f.key, v);
	}
	return params;
}

/** Turns a value on or off. A single-choice filter swaps its value; choosing it again clears it. */
export function toggleFilter(value: FilterValue, filter: Filter, option: string): FilterValue {
	const now = value[filter.key] ?? [];
	let next: string[];
	if (now.includes(option)) next = now.filter((v) => v !== option);
	else if (filter.multiple) next = filter.options.map((o) => o.value).filter((v) => v === option || now.includes(v));
	else next = [option];
	const out = { ...value };
	if (next.length) out[filter.key] = next;
	else delete out[filter.key];
	return out;
}

/** The labels of a filter's chosen values. */
export function filterLabels(filter: Filter, values: string[]): string[] {
	return values.map((v) => filter.options.find((o) => o.value === v)?.label ?? v);
}
