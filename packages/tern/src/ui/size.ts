/** A control's size: its height, text and padding. */
export type ControlSize = 'sm' | 'md' | 'lg';

/** The class that sets a size for an element and the controls inside it; none inherits it. */
export function sizeClass(size: ControlSize | undefined): string {
	return size ? `tern-size-${size}` : '';
}
