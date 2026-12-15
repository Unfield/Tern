<script>
	// An ordinary Svelte 5 component: HTML elements and CSS. It runs in a
	// browser (src/web.js) and, unchanged, as a native iOS app (src/native.js).
	let { todos: initial = [], rows: rowCount = 1000, tab: startTab = 'todos', remote = '' } = $props();

	// svelte-ignore state_referenced_locally
	let tab = $state(startTab);

	// svelte-ignore state_referenced_locally
	let todos = $state(initial.map((t) => ({ ...t })));
	let draft = $state('');
	let filter = $state('all');
	// svelte-ignore state_referenced_locally
	let nextId = initial.length + 1;

	const left = $derived(todos.filter((t) => !t.done).length);
	const shown = $derived(filter === 'all' ? todos : todos.filter((t) => (filter === 'done' ? t.done : !t.done)));
	const filters = [
		{ id: 'all', label: 'Alle' },
		{ id: 'open', label: 'Offen' },
		{ id: 'done', label: 'Erledigt' },
	];

	function add() {
		const title = draft.trim();
		if (!title) return;
		todos.push({ id: nextId++, title, done: false });
		draft = '';
	}

	function remove(todo) {
		todos.splice(todos.indexOf(todo), 1);
	}

	// With a remote (a URL of todos as JSON), Laden adds its todos: fetch
	// in the browser, the app's HTTP client natively. The note that it
	// worked goes away after a second.
	let status = $state('');
	async function load() {
		status = 'Lädt …';
		try {
			const res = await fetch(remote);
			if (!res.ok) throw new Error(`HTTP ${res.status}`);
			const list = await res.json();
			for (const t of list) todos.push({ id: nextId++, title: t.title, done: !!t.done });
			status = `${list.length} geladen`;
			setTimeout(() => (status = ''), 1000);
		} catch (e) {
			status = `Fehler: ${e.message}`;
		}
	}

	// The long list: rows with a checkbox each, and a note field above it.
	// svelte-ignore state_referenced_locally
	let rows = $state(Array.from({ length: rowCount }, (_, i) => ({ id: i + 1, title: `Zeile ${i + 1}`, done: i % 7 === 0 })));
	let note = $state('');
	const ticked = $derived(rows.filter((r) => r.done).length);
</script>

<div class="app">
	<header>
		<h1>{tab === 'todos' ? 'Todos' : 'Liste'}</h1>
		<nav class="tabs">
			<button class="tab" class:active={tab === 'todos'} onclick={() => (tab = 'todos')}>Todos</button>
			<button class="tab" class:active={tab === 'rows'} onclick={() => (tab = 'rows')}>{rows.length} Zeilen</button>
		</nav>
	</header>

	{#if tab === 'todos'}
		<main class="scroll">
			<p class="sub">{left} offen · {todos.length} insgesamt{status ? ` · ${status}` : ''}</p>

			<div class="new">
				<input class="field" placeholder="Was ist zu tun?" bind:value={draft} onkeydown={(e) => e.key === 'Enter' && add()} />
				<button class="add" onclick={add}>Hinzufügen</button>
			</div>

			<div class="filters">
				{#each filters as f (f.id)}
					<button class="filter" class:active={filter === f.id} onclick={() => (filter = f.id)}>{f.label}</button>
				{/each}
				{#if remote}<button class="filter" onclick={load}>Laden</button>{/if}
			</div>

			<ul>
				{#each shown as todo (todo.id)}
					<li class:done={todo.done}>
						<button class="check" onclick={() => (todo.done = !todo.done)}>{todo.done ? '✓' : ''}</button>
						<span class="title">{todo.title}</span>
						<button class="del" onclick={() => remove(todo)}>×</button>
					</li>
				{:else}
					<li class="empty">Nichts zu tun.</li>
				{/each}
			</ul>
		</main>
	{:else}
		<div class="bar">
			<input class="field" placeholder="Notiz" bind:value={note} />
			<span class="count">{note.length} Zeichen · {ticked} ✓</span>
		</div>
		<main class="scroll rows">
			{#each rows as row (row.id)}
				<div class="row" class:ticked={row.done}>
					<input type="checkbox" bind:checked={row.done} />
					<span class="name">{row.title}</span>
					<span class="num">#{row.id}</span>
				</div>
			{/each}
		</main>
	{/if}
</div>

<style>
	:global(body) {
		margin: 0;
		background-color: #f4f5f7;
	}
	.app {
		display: flex;
		flex-direction: column;
		height: 100vh;
		background-color: #f4f5f7;
		color: #1d2330;
		font-family: system-ui, -apple-system, sans-serif;
		font-size: 16px;
	}
	header {
		padding: 8px 20px 0;
	}
	h1 {
		font-size: 32px;
		font-weight: 700;
		margin: 8px 0 8px;
	}
	.tabs {
		display: flex;
		gap: 6px;
		padding-bottom: 12px;
		border-bottom: 1px solid #e5e7eb;
	}
	.tab {
		padding: 6px 12px;
		border-radius: 8px;
		background-color: transparent;
		color: #4f46e5;
		font-size: 15px;
		font-weight: 600;
	}
	.tab.active {
		background-color: #4f46e5;
		color: #ffffff;
	}
	.scroll {
		flex: 1;
		overflow-y: auto;
		padding: 12px 20px 32px;
	}
	.sub {
		margin: 0 0 16px;
		color: #6b7280;
		font-size: 14px;
	}
	.new {
		display: flex;
		gap: 8px;
		margin-bottom: 12px;
	}
	.field {
		flex: 1;
		padding: 10px 12px;
		font-size: 16px;
		color: #1d2330;
		background-color: #ffffff;
		border: 1px solid #d0d5dd;
		border-radius: 10px;
	}
	button {
		font-size: 16px;
		border: none;
		cursor: pointer;
	}
	.add {
		padding: 10px 14px;
		border-radius: 10px;
		background-color: #4f46e5;
		color: #ffffff;
		font-weight: 700;
	}
	.filters {
		display: flex;
		gap: 6px;
		margin-bottom: 12px;
	}
	.filter {
		padding: 6px 12px;
		border-radius: 999px;
		background-color: #e5e7eb;
		color: #374151;
		font-size: 14px;
	}
	.filter.active {
		background-color: #1d2330;
		color: #ffffff;
	}
	ul {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	li {
		display: flex;
		align-items: center;
		gap: 12px;
		padding: 12px;
		margin-bottom: 8px;
		background-color: #ffffff;
		border-radius: 12px;
	}
	.check {
		width: 26px;
		height: 26px;
		padding: 0;
		border-radius: 13px;
		border: 2px solid #9ca3af;
		background-color: #ffffff;
		color: #ffffff;
		font-size: 14px;
		font-weight: 700;
		line-height: 22px;
	}
	.done .check {
		background-color: #16a34a;
		border-color: #16a34a;
	}
	.title {
		flex: 1;
	}
	.done .title {
		color: #9ca3af;
		text-decoration: line-through;
	}
	.del {
		padding: 0 6px;
		background-color: transparent;
		color: #9ca3af;
		font-size: 22px;
	}
	.empty {
		color: #6b7280;
		justify-content: center;
	}
	.bar {
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 12px 20px;
		border-bottom: 1px solid #e5e7eb;
	}
	.count {
		color: #6b7280;
		font-size: 13px;
	}
	.rows {
		padding: 0;
	}
	.row {
		display: flex;
		align-items: center;
		gap: 12px;
		padding: 10px 20px;
		background-color: #ffffff;
		border-bottom: 1px solid #eef0f3;
	}
	.row input {
		width: 20px;
		height: 20px;
		margin: 0;
	}
	.name {
		flex: 1;
	}
	.ticked .name {
		color: #6b7280;
	}
	.num {
		color: #9ca3af;
		font-size: 13px;
	}
</style>
