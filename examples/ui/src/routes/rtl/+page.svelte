<script lang="ts">
	import { Badge, Button, Field, Input, Item, Progress, Switch } from '@ternkit/tern/ui';

	// The whole app right to left: document.documentElement.dir, which
	// the native host follows with its bars and back gesture.
	let app = $state(false);
	function toggleApp() {
		app = !app;
		document.documentElement.dir = app ? 'rtl' : '';
	}
	let notify = $state(true);
</script>

<svelte:head><title>Right to left · Tern UI</title></svelte:head>

<h1>Right to left</h1>
<p class="lead">
	A section with <code>dir="rtl"</code> runs from the right: its text, rows, grids and margins. Logical properties such as <code>margin-inline-start</code> follow the
	direction.
</p>
<Button variant="secondary" onclick={toggleApp} aria-pressed={app} data-testid="rtl-app">{app ? 'Make the app left to right' : 'Make the app right to left'}</Button>

<section dir="rtl" lang="he" aria-labelledby="he-title" class="sample">
	<h2 id="he-title">הגדרות חשבון</h2>
	<p>השינויים נשמרים אוטומטית. אפשר לחזור לכאן בכל עת כדי לעדכן את הפרטים.</p>
	<div class="row">
		<Button>שמירה</Button>
		<Button variant="secondary">ביטול</Button>
		<Badge>חדש</Badge>
	</div>
	<Field label="שם מלא">
		<Input value="דנה לוי" />
	</Field>
	<Switch bind:checked={notify}>התראות בדוא״ל</Switch>
	<Progress label="מעלה גיבוי" showLabel />
	<ul class="list">
		<Item as="li" title="פרופיל" description="שם, תמונה ושפה" href="/rtl#he-title" />
		<Item as="li" title="אבטחה" description="סיסמה ומפתחות גישה" href="/rtl#he-title" />
	</ul>
</section>

<section dir="rtl" lang="ar" aria-labelledby="ar-title" class="sample">
	<h2 id="ar-title">الطلبات الأخيرة</h2>
	<p>تم شحن طلبك رقم 1042 وسيصل خلال يومين.</p>
	<div class="grid">
		<div class="cell">الحالة</div>
		<div class="cell">تم الشحن</div>
		<div class="cell">المبلغ</div>
		<div class="cell">٢٤٠ ر.س</div>
	</div>
	<p class="start">بداية السطر</p>
	<p class="end">نهاية السطر</p>
</section>

<style>
	.lead {
		color: var(--tern-muted);
	}
	.sample {
		margin-block: 1.5rem;
		padding-block: 1rem;
		padding-inline: 1rem 0.5rem;
		border-inline-start: 4px solid var(--tern-accent);
		border-radius: var(--tern-radius);
		background: var(--tern-surface-2);
	}
	.sample h2 {
		margin-block-start: 0;
	}
	.row {
		display: flex;
		gap: 0.5rem;
		align-items: center;
		margin-block: 0.75rem;
	}
	.list {
		margin: 0;
		padding: 0;
	}
	.grid {
		display: grid;
		grid-template-columns: 8rem 1fr;
		gap: 0.25rem 1rem;
	}
	.cell:nth-child(odd) {
		color: var(--tern-muted);
	}
	.start {
		text-align: start;
		margin-block-end: 0;
	}
	.end {
		text-align: end;
		margin-block-start: 0.25rem;
	}
</style>
