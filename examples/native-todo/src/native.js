// The native entry: what the Go host (core/) calls (globalThis.__tern_app: mount,
// event, unmount). Built by build.mjs for the native renderer and compiled
// to Go by Tern's native compiler, so no JavaScript engine runs on the device.
import { createNativeApp } from '@ternkit/tern/native';
import App from './App.svelte';

createNativeApp(App);
