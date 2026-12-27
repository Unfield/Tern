// Experimental: Tern Native's forms.
//
// The native counterpart of runtime/forms.ts, which the native build swaps
// in: `use:enhance` and forms without it both post to the page's action in
// the background, as an enhanced form does on the web, since a native app
// has no page to reload. The server's answer is applied the same way:
// after a success the form is reset and the page's loads run again; a
// redirect navigates; a failure sets the page's form prop.
import { fromAction, type Attachment } from 'svelte/attachments';
import type { ActionResult } from '../runtime/types.js';
import type { EnhancedForm, SubmitFunction } from '../runtime/forms.js';
import type { NativeNode } from './renderer.js';

export type { SubmitFunction, SubmitInput, SubmitResult } from '../runtime/forms.js';

// The router, loaded when a form is first posted: it imports this module.
const router = () => import('./router.svelte.js');

/** The submit functions of enhanced forms. */
const enhanced = new WeakMap<NativeNode, { submit: SubmitFunction<any, any> }>();

/**
 * enhance for native forms, as an attachment or an action: the submit function runs before posting,
 * as on the web. The form is posted when it is submitted (a submit
 * button's tap or the return key), not by this function.
 */
export function enhance<Success = Record<string, unknown>, Failure = Record<string, unknown>>(
	submit?: SubmitFunction<Success, Failure>
): Attachment<HTMLFormElement>;
export function enhance<Success = Record<string, unknown>, Failure = Record<string, unknown>>(
	form: HTMLFormElement,
	submit?: SubmitFunction<Success, Failure>
): EnhancedForm<Success, Failure>;
export function enhance<Success, Failure>(
	first?: HTMLFormElement | SubmitFunction<Success, Failure>,
	submit?: SubmitFunction<Success, Failure>
): Attachment<HTMLFormElement> | EnhancedForm<Success, Failure> {
	if (!first || typeof first === 'function') return fromAction(enhanceForm<Success, Failure>, () => first);
	return enhanceForm(first, submit);
}

function enhanceForm<Success, Failure>(
	form: HTMLFormElement,
	submit: SubmitFunction<Success, Failure> = () => {}
): EnhancedForm<Success, Failure> {
	const node = form as unknown as NativeNode;
	const entry = { submit: submit as SubmitFunction<any, any> };
	enhanced.set(node, entry);
	const destroy = () => void enhanced.delete(node);
	return Object.assign(() => destroy(), {
		update(next: SubmitFunction<Success, Failure> | undefined) {
			entry.submit = (next ?? (() => {})) as SubmitFunction<any, any>;
		},
		destroy
	});
}

// A submitter's form* attribute, or the form's own.
function attr(form: NativeNode, submitter: NativeNode | null, name: string): string {
	const own = submitter?.getAttribute('form' + name);
	return own ?? form.getAttribute(name) ?? '';
}

/**
 * Posts a form, as its submit event's default action: GET forms navigate
 * with the fields as the query; POST forms go to the action. Experimental.
 */
export async function postForm(form: NativeNode, submitter: NativeNode | null): Promise<void> {
	const r = await router();
	const method = (attr(form, submitter, 'method') || 'get').toLowerCase();
	const action = new URL(attr(form, submitter, 'action') || '', location.href);
	const formData = new FormData(form as never, submitter as never);
	// A file is sent by its name unless the form is multipart, as browsers do.
	const pairs = () => [...formData].map(([k, v]) => [k, typeof v === 'string' ? v : (v as File).name] as [string, string]);
	if (method !== 'post') {
		action.search = new URLSearchParams(pairs()).toString();
		const filtering = action.pathname === location.pathname;
		await r.goto(action, { keepFocus: filtering, noScroll: filtering, replaceState: filtering });
		return;
	}

	const controller = new AbortController();
	let cancelled = false;
	const submit = enhanced.get(form)?.submit ?? (() => {});
	const callback = await submit({
		action,
		formData: formData as never,
		formElement: form as never,
		controller,
		submitter: submitter as never,
		cancel: () => (cancelled = true)
	});
	if (cancelled) return;

	let result: ActionResult;
	try {
		const res = await fetch(action, {
			method: 'POST',
			headers: { accept: 'application/json', 'x-tern-action': 'true' },
			body: attr(form, submitter, 'enctype').toLowerCase() === 'multipart/form-data' ? formData : new URLSearchParams(pairs()),
			signal: controller.signal
		});
		if (res.headers.get('content-type')?.includes('application/json')) {
			result = (await res.json()) as ActionResult;
		} else {
			result = { type: 'error', status: res.status, error: { message: res.statusText || `The server answered ${res.status}` } };
		}
	} catch (err) {
		if (controller.signal.aborted) return;
		result = { type: 'error', status: 500, error: { message: err instanceof Error ? err.message : String(err) } };
	}

	const update = async ({ reset = true, invalidateAll: invalidate = true }: { reset?: boolean; invalidateAll?: boolean } = {}) => {
		if (result.type === 'success') {
			if (reset) form.reset();
			if (invalidate) await r.invalidateAll();
		}
		const samePage = location.origin + location.pathname === action.origin + action.pathname;
		if (samePage || result.type === 'redirect' || result.type === 'error') await r.applyAction(result);
	};
	if (callback) {
		await callback({ action, formData: formData as never, formElement: form as never, result: result as never, update });
	} else {
		await update();
	}
}
