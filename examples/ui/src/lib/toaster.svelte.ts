// The layout's Toaster takes its props from here, so the Toasts page can
// change them. Other pages get the defaults.
export type ToasterPosition = 'top-left' | 'top-center' | 'top-right' | 'bottom-left' | 'bottom-center' | 'bottom-right';

export const toaster = $state({
	position: 'bottom-right' as ToasterPosition,
	expand: false,
	richColors: false,
	closeButton: true,
	/** undefined: each toast's default; 0 keeps them until dismissed. */
	duration: undefined as number | undefined
});

export function resetToaster() {
	toaster.position = 'bottom-right';
	toaster.expand = false;
	toaster.richColors = false;
	toaster.closeButton = true;
	toaster.duration = undefined;
}
