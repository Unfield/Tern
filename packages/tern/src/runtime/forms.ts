import type { ActionReturn } from 'svelte/action';
import { fromAction, type Attachment } from 'svelte/attachments';
import { applyAction, invalidateAll } from './router.svelte.js';
import { devAction } from './dev.js';
import type { ActionResult } from './types.js';

export interface SubmitInput {
	action: URL;
	formData: FormData;
	formElement: HTMLFormElement;
	controller: AbortController;
	submitter: HTMLElement | null;
	/** Stops the submission. */
	cancel(): void;
}

export interface SubmitResult<Success, Failure> {
	action: URL;
	formData: FormData;
	formElement: HTMLFormElement;
	result: ActionResult<Success, Failure>;
	/**
	 * Does what `use:enhance` does by default: reset the form and rerun
	 * loads after a success, then apply the result to the page.
	 */
	update(opts?: { reset?: boolean; invalidateAll?: boolean }): Promise<void>;
}

/**
 * Runs before a form is submitted. Return a function to handle the
 * result yourself; call `update()` in it to keep the default behavior.
 */
export type SubmitFunction<Success = Record<string, unknown>, Failure = Record<string, unknown>> = (
	input: SubmitInput
) =>
	| void
	| ((result: SubmitResult<Success, Failure>) => void | Promise<void>)
	| Promise<void | ((result: SubmitResult<Success, Failure>) => void | Promise<void>)>;

// Cloning a form without children reads its own action/method/enctype,
// even if it contains inputs named "action" or "method".
function attrs(form: HTMLFormElement) {
	return HTMLFormElement.prototype.cloneNode.call(form) as HTMLFormElement;
}

/** What enhance returns for a form: an action's result, which is also an attachment's cleanup. */
export type EnhancedForm<Success, Failure> = ActionReturn<SubmitFunction<Success, Failure> | undefined> & (() => void);

/**
 * Progressively enhances a form that posts to a page action. Without
 * JavaScript the form still works; with it, the page updates in place.
 *
 * ```svelte
 * <form method="POST" action="?/create" {@attach enhance}>
 * ```
 *
 * To customize it, pass a submit function: `{@attach enhance(submit)}`.
 * It is also a Svelte action, for `use:enhance` and `use:enhance={submit}`.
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
	async function defaultUpdate(
		action: URL,
		formElement: HTMLFormElement,
		result: ActionResult<Success, Failure>,
		{ reset = true, invalidateAll: invalidate = true }: { reset?: boolean; invalidateAll?: boolean } = {}
	) {
		if (result.type === 'success') {
			if (reset) HTMLFormElement.prototype.reset.call(formElement);
			if (invalidate) await invalidateAll();
		}
		const samePage = location.origin + location.pathname === action.origin + action.pathname;
		if (samePage || result.type === 'redirect' || result.type === 'error') {
			await applyAction(result as ActionResult);
		}
	}

	async function onSubmit(event: SubmitEvent) {
		const submitter = event.submitter as HTMLButtonElement | HTMLInputElement | null;
		const own = attrs(form);
		const method = submitter?.hasAttribute('formmethod') ? submitter.formMethod : own.method;
		if (method !== 'post') return;
		event.preventDefault();

		const action = new URL(submitter?.hasAttribute('formaction') ? submitter.formAction : own.action);
		const enctype = submitter?.hasAttribute('formenctype') ? submitter.formEnctype : own.enctype;
		const formData = new FormData(form, submitter);
		const controller = new AbortController();

		let cancelled = false;
		const callback = await submit({
			action,
			formData,
			formElement: form,
			controller,
			submitter,
			cancel: () => (cancelled = true)
		});
		if (cancelled) return;

		let result: ActionResult<Success, Failure>;
		try {
			const res = await fetch(action, {
				method: 'POST',
				headers: { accept: 'application/json', 'x-tern-action': 'true' },
				body:
					enctype === 'multipart/form-data'
						? formData
						: new URLSearchParams(formData as unknown as Record<string, string>),
				cache: 'no-store',
				credentials: 'same-origin',
				signal: controller.signal
			});
			if (res.headers.get('content-type')?.includes('application/json')) {
				result = await res.json();
			} else {
				result = { type: 'error', status: res.status, error: { message: res.statusText || 'Request failed' } };
			}
			if (import.meta.env?.DEV) devAction(action, result as { type: string; status?: number; data?: unknown }, res.headers.get('x-request-id') ?? '');
		} catch (err) {
			if (controller.signal.aborted) return;
			result = { type: 'error', status: 500, error: { message: err instanceof Error ? err.message : String(err) } };
		}

		const update = (opts?: { reset?: boolean; invalidateAll?: boolean }) =>
			defaultUpdate(action, form, result, opts);
		if (callback) {
			await callback({ action, formData, formElement: form, result, update });
		} else {
			await update();
		}
	}

	form.addEventListener('submit', onSubmit);
	const destroy = () => form.removeEventListener('submit', onSubmit);
	return Object.assign(() => destroy(), {
		update(next: SubmitFunction<Success, Failure> | undefined) {
			submit = next ?? (() => {});
		},
		destroy
	});
}
