<script lang="ts">
	import {
		Button,
		ButtonGroup,
		Combobox,
		DatePicker,
		Input,
		InputGroup,
		Menu,
		NumberInput,
		PasswordInput,
		Select,
		SelectMenu,
		TagsInput,
		Toggle,
		ToggleGroup,
		type ControlSize,
		type Option
	} from '@ternkit/tern/ui';

	const sizes: ControlSize[] = ['sm', 'md', 'lg'];
	const regions: Option[] = [
		{ value: 'eu', label: 'Europe' },
		{ value: 'us', label: 'United States' }
	];
	const actions = [{ label: 'Redeploy' }, { label: 'Copy URL' }];
</script>

<svelte:head><title>Sizes · Tern UI</title></svelte:head>

<h1>Sizes</h1>
<p class="lead">Every control comes in sm, md and lg. Each row sets its size once, with a tern-size class; the controls in it take it.</p>

{#each sizes as size (size)}
	<section aria-labelledby="size-{size}">
		<h2 id="size-{size}">{size}</h2>
		<div class="row tern-size-{size}" data-testid="row-{size}">
			<Button>Deploy</Button>
			<Button variant="secondary" href="#size-{size}">Visit</Button>
			<Menu items={actions} label="More actions, {size}">More</Menu>
			<Toggle aria-label="Follow logs, {size}">Follow</Toggle>
			<ToggleGroup label="View, {size}" options={[{ value: 'list', label: 'List' }, { value: 'grid', label: 'Grid' }]} value="list" />
			<ButtonGroup label="Pages, {size}">
				<Button variant="secondary">Previous</Button>
				<Button variant="secondary">Next</Button>
			</ButtonGroup>
		</div>
		<div class="row tern-size-{size}">
			<div class="w"><Input aria-label="Search, {size}" placeholder="Search" /></div>
			<div class="w"><Select aria-label="Region, {size}" options={regions} /></div>
			<div class="w"><SelectMenu label="Region menu, {size}" options={regions} value="eu" /></div>
			<div class="w"><Combobox label="Owner, {size}" options={regions} /></div>
			<div class="w"><DatePicker label="Date, {size}" /></div>
			<div class="w"><NumberInput aria-label="Replicas, {size}" value={2} /></div>
			<div class="w"><PasswordInput aria-label="Token, {size}" /></div>
			<div class="w">
				<InputGroup>
					{#snippet start()}https://{/snippet}
					<Input aria-label="Domain, {size}" placeholder="example.com" />
				</InputGroup>
			</div>
			<div class="w"><TagsInput label="Tags, {size}" value={['web']} /></div>
			<Button variant="secondary">Apply</Button>
		</div>
	</section>
{/each}

<style>
	.lead {
		color: var(--tern-muted);
	}
	section {
		margin-top: 2rem;
	}
	.row {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.75rem;
		margin-top: 0.75rem;
	}
	.w {
		width: 12rem;
	}
</style>
