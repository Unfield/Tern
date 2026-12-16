<svelte:head>
	<title>About</title>
</svelte:head>

<h1>About</h1>

<p>
	This app is one Tern project: Svelte pages with their data and form actions in Go. The same pages run in a browser
	and, with Tern Native, as an iOS and Android app with native views, tabs and navigation.
</p>

<ul>
	<li><code>src/routes/+page.svelte</code> lists the notes, which <code>page.server.go</code> loads.</li>
	<li><code>src/routes/notes/id.param.integer</code> is one note's page, <code>/notes/1</code>.</li>
	<li><code>src/routes/new</code> is the form, with its rules and action in Go.</li>
	<li><code>tern.json</code> names the app and its tabs.</li>
</ul>

<p>The app follows the system's light or dark appearance, in a browser and on a phone.</p>

<style>
	h1 {
		margin: 0 0 1rem;
	}
	ul {
		padding-left: 1.25rem;
	}
	li {
		margin: 0.25rem 0;
	}
</style>
