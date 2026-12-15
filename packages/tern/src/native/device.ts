// @ternkit/tern/device in a native build: nativeModules (build.ts)
// resolves the web's module to this one. The API is the same.
import { record } from './renderer.js';
import type { Haptics, ImpactStyle, NotificationType } from '../device/types.js';

export { pan } from '../device/pan.js';
export type { PanEvent, PanHandler } from '../device/pan.js';
export type { Haptics, ImpactStyle, NotificationType } from '../device/types.js';

/** Whether the app runs natively (Tern Native): true here. */
export const native: boolean = true;

/** Haptic feedback, played by the host (see @ternkit/tern/device). */
export const haptics: Haptics = {
	impact(style: ImpactStyle = 'medium') {
		record([19, 0, style === 'light' || style === 'heavy' ? style : 'medium']);
	},
	selection() {
		record([19, 0, 'selection']);
	},
	notification(type: NotificationType = 'success') {
		record([19, 0, type === 'warning' || type === 'error' ? type : 'success']);
	},
};
