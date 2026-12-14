// The browser entry: the same component, mounted into the DOM.
import { mount } from 'svelte';
import App from './App.svelte';

const todos = [
	{ id: 1, title: 'Release v1.30 schreiben', done: true },
	{ id: 2, title: 'Tern Native: Phase 0', done: false },
	{ id: 3, title: 'Simulator-Screenshots', done: false },
];
mount(App, { target: document.getElementById('app'), props: { todos } });
