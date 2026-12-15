/**
 * Device APIs that the web has no standard for (experimental). Tern apps
 * use web standards where there are some: `navigator.vibrate`, the
 * `contextmenu` event, Pointer Events, and Tern Native implements them
 * natively. What has no web equivalent is here, with a fallback for the
 * browser. A native build resolves this module to its native version
 * (`@ternkit/tern/native`'s device.ts). See docs/native.md and ADR 0035.
 *
 * ```svelte
 * <script>
 *   import { haptics, pan } from '@ternkit/tern/device';
 * </script>
 * <button onclick={() => haptics.impact('light')}>Tap</button>
 * <div use:pan={(e) => (x = e.dx)}>Drag me</div>
 * ```
 */
export { pan } from './pan.js';
export type { PanEvent, PanHandler } from './pan.js';
export type { Haptics, ImpactStyle, NotificationType } from './types.js';
import type { Haptics } from './types.js';

/** Whether the app runs natively (Tern Native): false in a browser. */
export const native: boolean = false;

/**
 * Haptic feedback: an impact, a selection change, or the outcome of a
 * task. In a browser it does nothing (Tern Native: UIKit's feedback
 * generators on iOS, the view's haptic feedback on Android).
 */
export const haptics: Haptics = {
	impact() {},
	selection() {},
	notification() {},
};
