import { api } from '../api';
import { fmtDate, isoDate } from '../format';
import type { Acara, Meta, Surat } from '../types';

/** State for the admin dashboard widgets. No markup. */
export class Dashboard {
	perlu = $state(0);
	recent = $state<Surat[]>([]);
	agenda = $state<Acara[]>([]);
	loading = $state(true);
	error = $state('');

	async load() {
		this.loading = true;
		this.error = '';
		try {
			const [surat, acara] = await Promise.all([
				api<{ data: Surat[]; meta: Meta }>('/api/surat-pengantar?page=1&per_page=5', {
					auth: true,
					fallback: 'Gagal memuat surat.',
				}),
				api<{ data: Acara[] }>(`/api/acara?from=${isoDate(new Date())}`, {
					fallback: 'Gagal memuat agenda.',
				}),
			]);

			if (!surat.ok || !acara.ok) {
				this.error = surat.error || acara.error;
				return;
			}
			this.recent = surat.data?.data ?? [];
			this.perlu = surat.data?.meta.counts?.menunggu ?? 0;
			this.agenda = (acara.data?.data ?? []).slice(0, 3);
		} finally {
			this.loading = false;
		}
	}

	when(a: Acara) {
		return a.seharian ? fmtDate(a.tanggal) : `${fmtDate(a.tanggal)}, ${a.mulai}`;
	}
}
