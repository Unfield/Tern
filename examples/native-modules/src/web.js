// The browser entry: the same component with Svelte's DOM renderer, where
// the iframe is a real one and the native module isn't there.
import { mount } from 'svelte';
import App from './App.svelte';

mount(App, { target: document.getElementById('app') });
