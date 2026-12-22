import { deviceInfo, native } from '../device/index.js';

/**
 * How ListGroup and ListRow look: like iOS Settings (ios, with glass for
 * iOS 26's rounder groups), like Android's Material lists (android), or
 * close to iOS in a browser (web).
 */
export type ListLook = 'ios' | 'ios glass' | 'android' | 'web';

export function listLook(): ListLook {
	if (!native) return 'web';
	const d = deviceInfo();
	if (d.platform === 'android') return 'android';
	return Number.parseInt(d.systemVersion, 10) >= 26 ? 'ios glass' : 'ios';
}
