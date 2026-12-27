<script>
	// An ordinary Svelte 5 component: HTML elements and CSS. It runs in a
	// browser (src/web.js) and, unchanged, as a native iOS app (src/native.js).
	import { crashes, haptics, nativeModule, notifications, pan, pushManager, secureStorage } from '@ternkit/tern/device';
	import { hotkey } from '@ternkit/tern/ui';
	import { photo as landscape } from './photo.js';

	let { todos: initial = [], rows: rowCount = 1000, tab: startTab = 'todos', remote = '', upload = '' } = $props();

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

	function toggle(todo) {
		todo.done = !todo.done;
		if (todo.done) haptics.notification('success');
	}

	// A Mac's keyboard and pointer (and a browser's): / goes to the new
	// todo's field, ⌘K says it heard; the row under the pointer shows in
	// the line above the list. The menu bar's Todos menu is below
	// (data-native-menu).
	let newField = $state();
	let pointed = $state('');
	function newTodo() {
		tab = 'todos';
		newField?.focus();
	}
	$effect(() => hotkey('/', newTodo));
	$effect(() =>
		hotkey('mod+k', () => {
			status = '⌘K';
			setTimeout(() => (status = ''), 1500);
		}),
	);

	function toTop(todo) {
		todos.splice(todos.indexOf(todo), 1);
		todos.unshift(todo);
	}

	// Pull to refresh (natively; browsers never fire refresh): load the
	// remote todos if there are some. The spinner stays until the
	// promise settles.
	async function refresh() {
		if (remote) await load();
		else await new Promise((done) => setTimeout(done, 600));
		status = 'aktualisiert';
		setTimeout(() => (status = ''), 1500);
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

	// The form: native controls with bind:.
	let prio = $state('mittel');
	let text = $state('');
	let level = $state(40);
	let alerts = $state(true);
	let done = $state(false);
	let due = $state('2026-12-24');

	// The device tab: web standards only, so it works in a browser too.
	// Natively the host implements them with the platform's APIs.
	let where = $state('');
	let watchId = $state(null);
	let fixes = $state(0);
	function place(p) {
		const c = p.coords;
		return `${c.latitude.toFixed(5)}, ${c.longitude.toFixed(5)} ± ${Math.round(c.accuracy)} m`;
	}
	function failed(e) {
		where = e.code === 1 ? 'Kein Zugriff auf den Standort' : e.code === 3 ? 'Zeitüberschreitung' : `Fehler: ${e.message}`;
	}
	function locate() {
		where = 'Sucht …';
		navigator.geolocation.getCurrentPosition((p) => (where = place(p)), failed, { enableHighAccuracy: true, timeout: 15000 });
	}
	function follow() {
		if (watchId !== null) {
			navigator.geolocation.clearWatch(watchId);
			watchId = null;
			return;
		}
		fixes = 0;
		watchId = navigator.geolocation.watchPosition((p) => {
			fixes++;
			where = `${place(p)} · ${fixes}×`;
		}, failed);
	}

	let clip = $state('Hallo aus Tern Native');
	let clipNote = $state('');
	async function copy() {
		try {
			await navigator.clipboard.writeText(clip);
			clipNote = 'Kopiert';
		} catch (e) {
			clipNote = `${e.name}: ${e.message}`;
		}
	}
	async function paste() {
		try {
			clip = await navigator.clipboard.readText();
			clipNote = 'Eingefügt';
		} catch (e) {
			clipNote = `${e.name}: ${e.message}`;
		}
	}

	const shareData = { title: 'Tern Native', text: 'Svelte als native App, ohne Web View', url: 'https://tern.land' };
	let shareNote = $state('');
	async function shareIt() {
		try {
			await navigator.share(shareData);
			shareNote = 'Geteilt';
		} catch (e) {
			shareNote = e.name === 'AbortError' ? 'Abgebrochen' : `${e.name}: ${e.message}`;
		}
	}

	let photoInput = $state();
	let cameraInput = $state();
	let photo = $state(null);
	let uploadNote = $state('');
	function picked(e) {
		const file = e.currentTarget.files?.[0];
		if (!file) return;
		if (photo) URL.revokeObjectURL(photo.url);
		photo = { file, url: URL.createObjectURL(file), name: file.name, kb: Math.round(file.size / 1024) };
		uploadNote = '';
	}
	async function send() {
		const body = new FormData();
		body.append('photo', photo.file);
		uploadNote = 'Lädt hoch …';
		try {
			const res = await fetch(upload, { method: 'POST', body });
			uploadNote = res.ok ? `Hochgeladen: ${await res.text()}` : `HTTP ${res.status}`;
		} catch (e) {
			uploadNote = `Fehler: ${e.message}`;
		}
	}

	// A counter that survives a restart: localStorage.
	let count = $state(Number(localStorage.getItem('native-todo.count') ?? 0));
	function bump(by) {
		count = by === 0 ? 0 : count + by;
		localStorage.setItem('native-todo.count', String(count));
	}

	let online = $state(navigator.onLine);
	const reduced = matchMedia('(prefers-reduced-motion: reduce)').matches;
	$effect(() => {
		const update = () => (online = navigator.onLine);
		addEventListener('online', update);
		addEventListener('offline', update);
		return () => {
			removeEventListener('online', update);
			removeEventListener('offline', update);
		};
	});

	// Native modules: secure storage (Tern's, in @ternkit/tern/device) and
	// the app's own battery module (native/battery: Go, Swift and Java).
	// In a browser their calls reject with NotSupportedError.
	let secret = $state('geheim-123');
	let secretNote = $state('');
	let lastChange = $state('');
	async function secure(what) {
		try {
			if (what === 'set') {
				await secureStorage.set('token', secret);
				secretNote = 'Gespeichert';
			} else if (what === 'get') {
				const v = await secureStorage.get('token');
				secretNote = v === null ? 'Nichts gespeichert' : `Gelesen: ${v}`;
			} else {
				await secureStorage.remove('token');
				secretNote = 'Gelöscht';
			}
		} catch (e) {
			secretNote = e.name === 'NotSupportedError' ? 'Nur in der App' : `${e.name}: ${e.message}`;
		}
	}
	$effect(() => secureStorage.on('change', (c) => (lastChange = `${c.op} ${c.key}`.trim())));

	// crypto.getRandomValues and crypto.randomUUID: from the system's
	// secure source, in the browser and natively. The card shows checks,
	// not the values, so that every run shows the same.
	let randomNote = $state('');
	function random() {
		const uuid = crypto.randomUUID();
		const a = crypto.getRandomValues(new Uint8Array(16));
		const b = crypto.getRandomValues(new Uint8Array(16));
		const errorName = (f) => {
			try {
				f();
				return 'kein Fehler';
			} catch (e) {
				return e.name;
			}
		};
		randomNote = [
			/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/.test(uuid) ? 'UUID v4 ✓' : `UUID? ${uuid}`,
			a.join() !== b.join() ? '16 Bytes ✓' : '16 Bytes gleich',
			errorName(() => crypto.getRandomValues(new Uint8Array(65537))),
			errorName(() => crypto.getRandomValues(new Float64Array(2)))
		].join(' · ');
	}

	const battery = nativeModule('battery');
	let power = $state(null);
	let powerNote = $state('');
	let powerEvents = $state(0);
	async function readPower() {
		try {
			power = await battery.state();
			powerNote = '';
		} catch (e) {
			powerNote = e.name === 'NotSupportedError' ? 'Nur in der App' : `${e.name}: ${e.message}`;
		}
	}
	$effect(() => {
		if (tab !== 'device') return;
		void readPower();
		return battery.on('change', (s) => {
			power = s;
			powerEvents++;
		});
	});
	const powerText = $derived(
		!power ? '–' : `${power.percent < 0 ? '? %' : `${power.percent} %`} · ${{ charging: 'lädt', full: 'voll', unplugged: 'entlädt' }[power.status] ?? 'unbekannt'}${power.low ? ' · niedrig' : ''}`,
	);

	// Notifications: the web's Notification API; push through
	// @ternkit/tern/device's pushManager (APNs on iOS, UnifiedPush on
	// Android, the service worker's in a browser). A tap on a notification
	// opens the tab its data names.
	const hasNotifications = typeof Notification !== 'undefined';
	let permission = $state(hasNotifications ? Notification.permission : 'unsupported');
	let notifyNote = $state('');
	let endpoint = $state('');
	async function allow() {
		permission = await Notification.requestPermission();
	}
	function notifyNow() {
		const n = new Notification('Todos', { body: `${left} offen`, tag: 'todos', data: { tab: 'todos' } });
		n.onerror = () => (notifyNote = 'Nicht erlaubt');
		n.onshow = () => (notifyNote = 'Gezeigt');
	}
	// Actions: Erledigt runs in the background (the app stays where it is,
	// or starts without its screens); Antworten is a text field whose text
	// comes as e.reply.
	function notifyActions() {
		new Notification('Neue Nachricht', {
			body: 'Kommst du heute zum Treffen?',
			tag: 'chat',
			data: { tab: 'device' },
			actions: [
				{ action: 'done', title: 'Erledigt' },
				{ action: 'reply', title: 'Antworten', type: 'text', placeholder: 'Nachricht' },
			],
		});
	}
	// An image: shown large when the notification is expanded (iOS: as a
	// thumbnail before). On Android, icon is the large icon beside the text.
	function notifyImage() {
		new Notification('Ausflug', { body: 'Die Fotos vom Wochenende sind da', tag: 'photo', image: landscape, icon: landscape, data: { tab: 'device' } });
	}
	// The app icon's badge (the Badging API). On Android the count goes on
	// the notifications shown after it; launchers show a dot or the count.
	let badge = $state(0);
	async function setBadge(n) {
		try {
			if (n > 0) await navigator.setAppBadge(n);
			else await navigator.clearAppBadge();
			badge = n;
			notifyNote = n > 0 ? `Badge ${n}` : 'Badge gelöscht';
		} catch (e) {
			notifyNote = `${e.name}: ${e.message}`;
		}
	}
	// Scheduled: shown even if the app isn't running then, and on Android
	// after a reboot (try "In 2 min" and restart the phone).
	async function notifyLater(seconds = 5) {
		try {
			const body = seconds < 60 ? `${seconds} Sekunden sind um` : `${seconds / 60} Minuten sind um`;
			await notifications.schedule({ at: Date.now() + seconds * 1000, title: 'Erinnerung', body, tag: `later-${seconds}`, data: { tab: 'device' } });
			notifyNote = seconds < 60 ? `In ${seconds} s` : `In ${seconds / 60} min`;
		} catch (e) {
			notifyNote = e.name === 'NotSupportedError' ? 'Nur in der App' : `${e.name}: ${e.message}`;
		}
	}
	async function subscribe() {
		try {
			notifyNote = 'Abonniert …';
			const sub = await pushManager.subscribe({ userVisibleOnly: true });
			endpoint = sub.endpoint;
			notifyNote = 'Abonniert';
			if (hasNotifications) permission = Notification.permission;
		} catch (e) {
			notifyNote = `${e.name}: ${e.message}`;
		}
	}
	// The APNs device token, or the endpoint, in groups that wrap.
	const token = $derived((endpoint.includes('/3/device/') ? endpoint.slice(endpoint.lastIndexOf('/') + 1) : endpoint).match(/.{1,16}/g)?.join(' ') ?? '');
	$effect(() =>
		notifications.on('notificationclick', (e) => {
			if (e.action) {
				// An action, maybe while the app runs in the background: keep
				// it, and confirm it with a notification.
				const what = e.reply !== null ? `Antwort „${e.reply}“` : `Aktion ${e.action}`;
				localStorage.setItem('lastAction', what);
				notifyNote = what;
				new Notification('Erledigt', { body: `${what} angekommen`, tag: 'action-done', silent: true });
				return;
			}
			const to = e.notification.data?.tab;
			if (['todos', 'rows', 'form', 'device'].includes(to)) tab = to;
			notifyNote = `Getippt: ${e.notification.title}`;
		}),
	);
	$effect(() => {
		const last = localStorage.getItem('lastAction');
		if (last && !notifyNote) notifyNote = `Zuletzt: ${last}`;
	});
	// Pushes: while the app runs, and a data-only (background) push also
	// when it doesn't: the app starts without its screens to run this.
	$effect(() =>
		notifications.on('push', (e) => {
			const msg = e.data?.json() ?? {};
			const what = msg.title ?? `Daten ${JSON.stringify(msg.data ?? {})}`;
			localStorage.setItem('lastAction', `Push: ${what}`);
			notifyNote = `Push: ${what}`;
			if (!e.shown && Notification.permission === 'granted') {
				// The app may stop once this promise settles: a real app
				// would sync with its server here.
				e.waitUntil(
					new Promise((done) => setTimeout(done, 1500)).then(() => {
						new Notification('Im Hintergrund', { body: `Push angekommen: ${what}`, tag: 'background-push', silent: true });
					}),
				);
			}
		}),
	);
	$effect(() => {
		if (tab === 'device' && hasNotifications) permission = Notification.permission;
	});
	// Whether "In 5 s" is on time: Android 14 and later ask the user for
	// exact alarms; without them Android may show it minutes late.
	let exact = $state(null);
	$effect(() => {
		if (tab === 'device') notifications.canScheduleExact().then((v) => (exact = v));
	});
	async function allowExact() {
		exact = await notifications.requestScheduleExact();
	}

	// Crash reports of earlier runs (a Go panic, a crash in the host): an
	// app would send them to its own server and remove them.
	let crashReports = $state([]);
	async function loadCrashes() {
		crashReports = await crashes.pending();
	}
	async function clearCrashes() {
		for (const r of crashReports) await crashes.remove(r.id);
		await loadCrashes();
	}
	$effect(() => {
		if (tab === 'device') loadCrashes();
	});

	// A card to drag around (Pointer Events, through pan): it follows the
	// finger and springs back when let go.
	let drag = $state({ x: 0, y: 0, v: 0, moving: false });
	function dragged(e) {
		if (e.phase === 'start' || e.phase === 'move') {
			drag = { x: e.dx, y: e.dy, v: drag.v, moving: true };
			return;
		}
		drag = { x: 0, y: 0, v: Math.round(Math.hypot(e.vx, e.vy)), moving: false };
		haptics.impact('light');
	}
</script>

<div class="app">
	<!-- The menu bar on a Mac (natively; hidden in a browser). -->
	<div hidden data-native-menu="Todos">
		<button data-native-shortcut="mod+n" onclick={newTodo}>Neues Todo</button>
		{#each filters as f, i (f.id)}
			<button data-native-shortcut="mod+{i + 1}" onclick={() => ((tab = 'todos'), (filter = f.id))}>{f.label} zeigen</button>
		{/each}
	</div>
	<header>
		<h1>{tab === 'todos' ? 'Todos' : tab === 'rows' ? 'Liste' : tab === 'device' ? 'Gerät' : 'Formular'}</h1>
		<nav class="tabs">
			<button class={['tab', { active: tab === 'todos' }]} onclick={() => (tab = 'todos')}>Todos</button>
			<button class={['tab', { active: tab === 'rows' }]} onclick={() => (tab = 'rows')}>{rows.length} Zeilen</button>
			<button class={['tab', { active: tab === 'form' }]} onclick={() => (tab = 'form')}>Formular</button>
			<button class={['tab', { active: tab === 'device' }]} onclick={() => (tab = 'device')}>Gerät</button>
		</nav>
	</header>

	{#if tab === 'todos'}
		<main class="scroll" onrefresh={refresh}>
			<p class="sub">{left} offen · {todos.length} insgesamt{status ? ` · ${status}` : ''}{pointed ? ` · zeigt auf ${pointed}` : ''}</p>

			<div class="new">
				<input class="field" placeholder="Was ist zu tun?" bind:this={newField} bind:value={draft} onkeydown={(e) => e.key === 'Enter' && add()} />
				<button class="add" title="Todo hinzufügen (Return)" onclick={add}>Hinzufügen</button>
			</div>

			<div class="filters">
				{#each filters as f (f.id)}
					<button class={['filter', { active: filter === f.id }]} onclick={() => (filter = f.id)}>{f.label}</button>
				{/each}
				{#if remote}<button class="filter" onclick={load}>Laden</button>{/if}
			</div>

			<ul>
				{#each shown as todo (todo.id)}
					<li class={{ done: todo.done }} onpointerenter={() => (pointed = todo.title)} onpointerleave={() => pointed === todo.title && (pointed = '')}>
						<button class="check" onclick={() => toggle(todo)}>{todo.done ? '✓' : ''}</button>
						<span class="title">{todo.title}</span>
						<!-- In a browser the × button; natively a swipe action. -->
						<span class="swipe" data-native-swipe>
							<button class="del" aria-label="Löschen" data-native-icon="trash" data-native-role="destructive" onclick={() => remove(todo)}>×</button>
						</span>
						<!-- Native only (hidden in a browser): a leading swipe and a long press menu. -->
						<span hidden data-native-swipe="leading">
							<button data-native-icon={todo.done ? 'arrow.uturn.backward' : 'checkmark'} data-native-color="#16a34a" onclick={() => toggle(todo)}>{todo.done ? 'Offen' : 'Erledigt'}</button>
						</span>
						<menu hidden data-native-contextmenu>
							<button data-native-icon={todo.done ? 'circle' : 'checkmark.circle'} onclick={() => toggle(todo)}>{todo.done ? 'Als offen markieren' : 'Erledigt'}</button>
							<button data-native-icon="arrow.up.to.line" onclick={() => toTop(todo)}>Nach oben</button>
							<button data-native-icon="trash" data-native-role="destructive" onclick={() => remove(todo)}>Löschen</button>
						</menu>
					</li>
				{:else}
					<li class="empty">Nichts zu tun.</li>
				{/each}
			</ul>
		</main>
	{:else if tab === 'form'}
		<main class="scroll form">
			<label>Priorität
				<select bind:value={prio}>
					<option value="hoch">Hoch</option>
					<option value="mittel">Mittel</option>
					<option value="niedrig">Niedrig</option>
				</select>
			</label>
			<label>Notiz
				<textarea placeholder="Mehrere Zeilen …" bind:value={text}></textarea>
			</label>
			<label>Lautstärke {level}
				<input type="range" min="0" max="100" step="5" bind:value={level} />
			</label>
			<label class="line">Erinnerungen <input type="checkbox" switch bind:checked={alerts} /></label>
			<label class="line">Erledigt <input type="checkbox" bind:checked={done} /></label>
			<label class="line">Fällig <input type="date" bind:value={due} /></label>
			<div class={['drag', { moving: drag.moving }]} style="left: {drag.x}px; top: {drag.y}px" {@attach pan(dragged)}>
				{drag.moving ? `${Math.round(drag.x)}, ${Math.round(drag.y)}` : drag.v ? `Zieh mich · ${drag.v} px/s` : 'Zieh mich'}
			</div>
			<p class="sub">{prio} · {text.split('\n').length} Zeilen · {level} · {alerts ? 'an' : 'aus'} · {done ? 'erledigt' : 'offen'} · {due}</p>
		</main>
	{:else if tab === 'device'}
		<main class="scroll device">
			<section class="card">
				<h2>Absturzberichte</h2>
				<p class="value">{crashReports.length} gespeichert</p>
				{#each crashReports as r (r.id)}
					<p class="sub">{r.kind}: {r.message}</p>
				{/each}
				{#if crashReports.length}
					<div class="buttons"><button class="action quiet" onclick={clearCrashes}>Berichte löschen</button></div>
				{/if}
			</section>
			<section class="card">
				<h2>Standort</h2>
				<p class="value">{where || '–'}</p>
				<div class="buttons">
					<button class="action" onclick={locate}>Position</button>
					<button class="action quiet" onclick={follow}>{watchId === null ? 'Verfolgen' : 'Stopp'}</button>
				</div>
			</section>
			<section class="card">
				<h2>Zwischenablage</h2>
				<input class="field" bind:value={clip} />
				<div class="buttons">
					<button class="action" onclick={copy}>Kopieren</button>
					<button class="action quiet" onclick={paste}>Einfügen</button>
					<span class="note">{clipNote}</span>
				</div>
			</section>
			<section class="card">
				<h2>Teilen</h2>
				<div class="buttons">
					<button class="action" disabled={!navigator.canShare?.(shareData)} onclick={shareIt}>Teilen …</button>
					<span class="note">{shareNote}</span>
				</div>
			</section>
			<section class="card">
				<h2>Foto</h2>
				<input bind:this={photoInput} type="file" accept="image/*" hidden onchange={picked} />
				<input bind:this={cameraInput} type="file" accept="image/*" capture="environment" hidden onchange={picked} />
				<div class="buttons">
					<button class="action" onclick={() => photoInput.click()}>Foto wählen</button>
					<button class="action quiet" onclick={() => cameraInput.click()}>Kamera</button>
				</div>
				{#if photo}
					<img class="photo" src={photo.url} alt={photo.name} width="320" height="200" />
					<p class="note">{photo.name} · {photo.kb} KB{uploadNote ? ` · ${uploadNote}` : ''}</p>
					{#if upload}<button class="action quiet" onclick={send}>Hochladen</button>{/if}
				{/if}
			</section>
			<section class="card">
				<h2>Speicher</h2>
				<div class="buttons">
					<span class="value counter">{count}</span>
					<button class="action" onclick={() => bump(1)}>+1</button>
					<button class="action quiet" onclick={() => bump(0)}>Zurücksetzen</button>
				</div>
			</section>
			<section class="card">
				<h2>Sicherer Speicher</h2>
				<div class="buttons"><input class="field" bind:value={secret} /></div>
				<div class="buttons">
					<button class="action" onclick={() => secure('set')}>Speichern</button>
					<button class="action quiet" onclick={() => secure('get')}>Lesen</button>
					<button class="action quiet" onclick={() => secure('remove')}>Löschen</button>
				</div>
				<p class="note">{secretNote}{lastChange ? ` · Ereignis: ${lastChange}` : ''}</p>
			</section>
			<section class="card">
				<h2>Zufall</h2>
				<div class="buttons">
					<button class="action quiet" onclick={random}>Zufall prüfen</button>
				</div>
				<p class="note">{randomNote}</p>
			</section>
			<section class="card">
				<h2>Mitteilungen</h2>
				<p class="note">Berechtigung: {{ granted: 'erlaubt', denied: 'abgelehnt', default: 'nicht gefragt', unsupported: 'nicht verfügbar' }[permission]}{exact === null ? '' : exact ? ' · pünktlich' : ' · ungefähr pünktlich'}</p>
				<div class="buttons">
					<button class="action" disabled={permission !== 'default'} onclick={allow}>Erlauben</button>
					<button class="action quiet" disabled={permission !== 'granted'} onclick={notifyNow}>Jetzt</button>
					<button class="action quiet" disabled={permission !== 'granted'} onclick={() => notifyLater(5)}>In 5 s</button>
					<button class="action quiet" disabled={permission !== 'granted'} onclick={() => notifyLater(120)}>In 2 min</button>
				</div>
				<div class="buttons">
					<button class="action quiet" disabled={permission !== 'granted'} onclick={notifyActions}>Mit Knöpfen</button>
					<button class="action quiet" disabled={permission !== 'granted'} onclick={notifyImage}>Mit Bild</button>
				</div>
				<div class="buttons">
					<button class="action quiet" disabled={permission !== 'granted'} onclick={() => setBadge(badge + 1)}>Badge +1</button>
					<button class="action quiet" disabled={permission !== 'granted' || badge === 0} onclick={() => setBadge(0)}>Badge löschen</button>
				</div>
				{#if exact === false && notifications.available}
					<div class="buttons">
						<button class="action quiet" onclick={allowExact}>Pünktlich erlauben</button>
					</div>
				{/if}
				<div class="buttons">
					<button class="action quiet" onclick={subscribe}>Push abonnieren</button>
				</div>
				{#if token}<p class="note token">{token}</p>{/if}
				<p class="note">{notifyNote}</p>
			</section>
			<section class="card">
				<h2>Akku</h2>
				<div class="buttons">
					<span class="value">{powerText}</span>
					<button class="action quiet" onclick={readPower}>Abfragen</button>
				</div>
				<p class="note">{powerNote || `Modul battery · ${powerEvents} Ereignisse`}</p>
			</section>
			<p class="sub">{navigator.language} · {online ? 'online' : 'offline'} · Bewegung {reduced ? 'reduziert' : 'normal'}</p>
		</main>
	{:else}
		<div class="bar">
			<input class="field" placeholder="Notiz" bind:value={note} />
			<span class="count">{note.length} Zeichen · {ticked} ✓</span>
		</div>
		<main class="scroll rows">
			{#each rows as row (row.id)}
				<div class={['row', { ticked: row.done }]}>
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
	.swipe {
		display: contents;
	}
	.drag {
		position: relative;
		width: 220px;
		margin-top: 8px;
		padding: 14px 18px;
		text-align: center;
		border-radius: 14px;
		background-color: #4f46e5;
		color: #ffffff;
		font-weight: 600;
		cursor: grab;
		user-select: none;
	}
	.drag.moving {
		background-color: #4338ca;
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
	.form label {
		display: flex;
		flex-direction: column;
		gap: 6px;
		margin-bottom: 16px;
		font-size: 15px;
		font-weight: 600;
	}
	.form label.line {
		flex-direction: row;
		align-items: center;
		justify-content: space-between;
	}
	.form select,
	.form textarea {
		padding: 8px 10px;
		font-size: 16px;
		font-weight: 400;
		color: #1d2330;
		background-color: #ffffff;
		border: 1px solid #d0d5dd;
		border-radius: 10px;
	}
	.form select {
		padding-right: 30px;
		align-self: flex-start;
	}
	.form input[type='range'] {
		width: 100%;
	}
	.card {
		padding: 14px 16px;
		margin-bottom: 12px;
		background-color: #ffffff;
		border-radius: 14px;
	}
	h2 {
		margin: 0 0 8px;
		font-size: 13px;
		font-weight: 600;
		color: #6b7280;
		text-transform: uppercase;
	}
	.value {
		margin: 0 0 10px;
		font-size: 17px;
	}
	.counter {
		margin: 0;
		min-width: 40px;
		font-size: 22px;
		font-weight: 700;
	}
	.buttons {
		display: flex;
		align-items: center;
		gap: 8px;
		margin-top: 10px;
	}
	.action {
		padding: 8px 14px;
		border-radius: 10px;
		background-color: #4f46e5;
		color: #ffffff;
		font-size: 15px;
		font-weight: 600;
	}
	.action.quiet {
		background-color: #e0e7ff;
		color: #3730a3;
	}
	.action[disabled] {
		opacity: 0.4;
	}
	.note {
		color: #6b7280;
		font-size: 14px;
	}
	.token {
		font-family: ui-monospace, monospace;
		font-size: 12px;
	}
	.photo {
		display: block;
		width: 100%;
		height: 200px;
		margin: 12px 0 8px;
		object-fit: cover;
		border-radius: 10px;
	}
	/* Where a mouse points (a Mac, a browser): never on a touch screen. */
	@media (hover: hover) {
		li:hover {
			background-color: #eef2ff;
		}
		.filter:hover {
			background-color: #d1d5db;
		}
	}
	/* Dark mode: the phone's (and the browser's) setting. */
	@media (prefers-color-scheme: dark) {
		:global(body),
		.app {
			background-color: #000000;
			color: #f2f3f5;
		}
		.tabs,
		.bar {
			border-bottom-color: #2c2c2e;
		}
		.tab {
			color: #8b87ff;
		}
		.tab.active {
			background-color: #5e5ce6;
		}
		.field,
		.form select,
		.form textarea {
			color: #f2f3f5;
			background-color: #1c1c1e;
			border-color: #3a3a3c;
		}
		.add {
			background-color: #5e5ce6;
		}
		.filter {
			background-color: #2c2c2e;
			color: #d1d5db;
		}
		.filter.active {
			background-color: #f2f3f5;
			color: #000000;
		}
		li,
		.row,
		.card {
			background-color: #1c1c1e;
		}
		.action.quiet {
			background-color: #2c2c54;
			color: #c7d2fe;
		}
		.check {
			border-color: #636366;
			background-color: #1c1c1e;
		}
		.done .check {
			background-color: #30d158;
			border-color: #30d158;
		}
		.row {
			border-bottom-color: #2c2c2e;
		}
		.sub,
		.note,
		h2,
		.empty,
		.count,
		.ticked .name {
			color: #8e8e93;
		}
		.done .title,
		.del,
		.num {
			color: #636366;
		}
	}
	@media (hover: hover) and (prefers-color-scheme: dark) {
		li:hover {
			background-color: #26264a;
		}
	}
</style>
