<script>
	// An ordinary Svelte 5 component: HTML elements and CSS. It runs in a
	// browser (src/web.js) and, unchanged, as a native iOS app (src/native.js).
	let { todos: initial = [] } = $props();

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
</script>

<div class="app">
	<h1>Todos</h1>
	<p class="sub">{left} offen · {todos.length} insgesamt</p>

	<div class="new">
		<input
			class="field"
			placeholder="Was ist zu tun?"
			value={draft}
			oninput={(e) => (draft = e.currentTarget.value)}
			onkeydown={(e) => e.key === 'Enter' && add()}
		/>
		<button class="add" onclick={add}>Hinzufügen</button>
	</div>

	<div class="filters">
		{#each filters as f (f.id)}
			<button class="filter" class:active={filter === f.id} onclick={() => (filter = f.id)}>{f.label}</button>
		{/each}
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
</div>

<style>
	:global(body) {
		margin: 0;
		background-color: #f4f5f7;
	}
	.app {
		padding: 16px 20px 32px;
		background-color: #f4f5f7;
		color: #1d2330;
		font-size: 16px;
	}
	h1 {
		font-size: 32px;
		font-weight: 700;
		margin: 8px 0 4px;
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
</style>
