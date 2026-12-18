// Deep $state arrays: Svelte's proxies, which the array built-ins must
// see as arrays (flatMap, flat, concat, Array.isArray, spread).
export const docs = $state([{ tags: [] as string[] }, { tags: ['a', 'b'] }, { tags: [['c']] as unknown as string[] }]);
