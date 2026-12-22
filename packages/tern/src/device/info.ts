/**
 * The device an app runs on: deviceInfo() in @ternkit/tern/device. In a
 * native app the host says it; in a browser it comes from the user
 * agent, which tells less (see parseUserAgent).
 */
export interface DeviceInfo {
	/** ios (iPhone and iPad), android, mac (a native Mac app), or web (a browser, whatever its system). */
	platform: 'ios' | 'android' | 'mac' | 'web';
	/**
	 * The model's readable name: "iPhone 15 Pro", "iPad Air 11-inch (M2)", "Google Pixel 8". An Apple
	 * device newer than Tern's table keeps its identifier ("iPhone19,1"), and a Mac's is its identifier
	 * ("Mac15,3"). In a browser: "iPhone", "iPad", "Mac" or an Android phone's model when its user agent
	 * names one, else "".
	 */
	model: string;
	/** The system: iOS, iPadOS, Android, macOS; in a browser also Windows, Linux or ChromeOS; "" when unknown. */
	systemName: string;
	/** The system's version, such as "18.2" or "15"; "" when unknown (browsers that freeze it in the user agent). */
	systemVersion: string;
	/** The app's version (CFBundleShortVersionString, versionName). Natively only. */
	appVersion?: string;
	/** The app's build (CFBundleVersion, versionCode). Natively only. */
	appBuild?: string;
}

/** The low-entropy part of navigator.userAgentData (Chromium browsers). */
export interface UADataLike {
	platform?: string;
	mobile?: boolean;
}

/**
 * What a browser's user agent and userAgentData tell about the device.
 * Browsers freeze parts of it to protect their users: Safari on a Mac
 * reports macOS 10.15.7 whatever it is, Chromium's reduced user agent
 * says "Android 10; K" on every phone, and an iPad in desktop mode looks
 * like a Mac. Frozen values are left empty rather than reported.
 */
export function parseUserAgent(ua: string, data?: UADataLike | null): DeviceInfo {
	const out: DeviceInfo = { platform: 'web', model: '', systemName: '', systemVersion: '' };
	let m: RegExpExecArray | null;
	if ((m = /\b(iPhone|iPad|iPod)\b.*?\bOS (\d+(?:_\d+)*)/.exec(ua))) {
		out.model = m[1] === 'iPod' ? 'iPod touch' : m[1]!;
		out.systemName = m[1] === 'iPad' ? 'iPadOS' : 'iOS';
		out.systemVersion = m[2]!.replace(/_/g, '.');
	} else if ((m = /\bAndroid(?: (\d+(?:\.\d+)*))?(?:; ([^;)]+))?/.exec(ua))) {
		out.systemName = 'Android';
		const model = (m[2] ?? '').replace(/\s+Build\/.*$/, '').trim();
		// "Android 10; K" is Chromium's reduced user agent: neither is real.
		if (model && model !== 'K') {
			out.model = model;
			out.systemVersion = m[1] ?? '';
		}
	} else if (/\bCrOS\b/.test(ua)) {
		out.systemName = 'ChromeOS';
	} else if (/\bMacintosh\b/.test(ua)) {
		out.model = 'Mac';
		out.systemName = 'macOS';
		const v = /Mac OS X (\d+(?:[._]\d+)*)/.exec(ua)?.[1]?.replace(/_/g, '.') ?? '';
		// Every browser on macOS 11 and later says 10.15.7.
		if (v && !v.startsWith('10.15')) out.systemVersion = v;
	} else if (/\bWindows\b/.test(ua)) {
		// "Windows NT 10.0" is Windows 10 and 11 alike.
		out.systemName = 'Windows';
	} else if (/\bLinux\b/.test(ua)) {
		out.systemName = 'Linux';
	}
	if (!out.systemName && data?.platform) {
		const p = data.platform;
		out.systemName = p === 'Chrome OS' ? 'ChromeOS' : p === 'Unknown' ? '' : p;
	}
	return out;
}
