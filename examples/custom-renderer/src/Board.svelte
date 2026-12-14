<script>
	let { title, tasks: initial } = $props();
	// svelte-ignore state_referenced_locally
	let tasks = $state(initial.map((t) => ({ ...t })));
	let filter = $state('all');
	const open = $derived(tasks.filter((t) => !t.done).length);
	const shown = $derived(filter === 'open' ? tasks.filter((t) => !t.done) : tasks);
	let added = 0;
	function clear() {
		for (let i = tasks.length - 1; i >= 0; i--) if (tasks[i].done) tasks.splice(i, 1);
	}
</script>

<box {title}>
	<text bold>{open} von {tasks.length} offen</text>
	{#each shown as task (task.id)}
		<row>
			<button id="t{task.id}" onclick={() => (task.done = !task.done)}>{task.done ? 'x' : ' '}</button>
			<text dim={task.done || undefined}>{task.title}</text>
		</row>
	{:else}
		<text>Nichts zu zeigen.</text>
	{/each}
	<row>
		<button id="filter" onclick={() => (filter = filter === 'all' ? 'open' : 'all')}>Filter: {filter}</button>
		<button id="add" onclick={() => tasks.push({ id: 100 + ++added, title: `Neu ${added}`, done: false })}>Neu</button>
		<button id="clear" onclick={clear}>Aufräumen</button>
	</row>
	{#if open === 0}
		<text>Alles erledigt.</text>
	{/if}
</box>
