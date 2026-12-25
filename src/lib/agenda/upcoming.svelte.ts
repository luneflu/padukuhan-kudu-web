import { api } from '../api';
import { fmtDate, isoDate } from '../format';
import type { Acara } from '../types';

/** Next upcoming acara for the landing page service card. */
export class Upcoming {
	items = $state<Acara[]>([]);
	loading = $state(true);

	async load() {
		try {
			const res = await api<{ data: Acara[] }>(`/api/acara?from=${isoDate(new Date())}`, {
				fallback: '',
			});
			this.items = (res.data?.data ?? []).slice(0, 2);
		} finally {
			this.loading = false;
		}
	}

	get next() {
		return this.items[0] ?? null;
	}

	get more() {
		return Math.max(0, this.items.length - 1);
	}

	when(a: Acara) {
		return `${fmtDate(a.tanggal)} · ${a.seharian ? 'Seharian' : a.mulai}`;
	}
}
