/** How close a UsageMeter is to its limit. */
export type UsageLevel = 'ok' | 'warn' | 'critical' | 'full' | 'over';

/** The level of value against max, given the warn and critical fractions of max. */
export function usageLevel(value: number, max: number, warn = 0.8, critical = 0.95): UsageLevel {
	if (max <= 0) return value > 0 ? 'over' : 'ok';
	if (value > max) return 'over';
	if (value === max) return 'full';
	const ratio = value / max;
	if (ratio >= critical) return 'critical';
	if (ratio >= warn) return 'warn';
	return 'ok';
}
