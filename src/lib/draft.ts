/** localStorage draft for the Surat Pengantar form. */

export function useDraft<T extends Record<string, string>>(key: string, state: () => T) {
	function save() {
		try {
			localStorage.setItem(key, JSON.stringify(state()));
		} catch {}
	}

	function load(): void {
		try {
			const raw = localStorage.getItem(key);
			if (!raw) return;
			const saved = JSON.parse(raw);
			const target = state();
			for (const k of Object.keys(target)) {
				if (typeof saved[k] === 'string') (target as Record<string, string>)[k] = saved[k];
			}
		} catch {}
	}

	function clear() {
		try {
			localStorage.removeItem(key);
		} catch {}
	}

	return { save, load, clear };
}
