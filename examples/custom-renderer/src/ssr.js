// The same component through Svelte's server output, as Tern renders
// pages today: for comparing with mounting it through the renderer.
import { render } from 'svelte/server';
import Board from './Board.svelte';

globalThis.ssr = (props) => render(Board, { props: JSON.parse(props) }).body;
