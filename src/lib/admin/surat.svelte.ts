import { api } from '../api';
import type { Surat } from '../types';

/** State + rules for the admin surat list. No markup. */
export class SuratTable {
	items = $state<Surat[]>([]);
	loading = $state(true);
	error = $state('');

	detail = $state<Surat | null>(null);
	detailOpen = $state(false);

	deleteOpen = $state(false);
	deleting = $state(false);

	async load() {
		this.loading = true;
		this.error = '';
		try {
			const res = await api<{ data: Surat[] }>('/api/surat-pengantar', {
				auth: true,
				fallback: 'Gagal memuat data surat.',
			});
			if (!res.ok) {
				this.error = res.error;
				return;
			}
			this.items = res.data?.data ?? [];
		} finally {
			this.loading = false;
		}
	}

	open(s: Surat) {
		this.detail = s;
		this.detailOpen = true;
	}

	confirmDelete() {
		this.deleteOpen = true;
	}

	async remove() {
		if (!this.detail) return;
		this.deleting = true;
		try {
			const res = await api(`/api/surat-pengantar/${this.detail.id}`, { method: 'DELETE', auth: true });
			if (!res.ok) {
				this.error = res.error;
				return;
			}
			this.deleteOpen = false;
			this.detailOpen = false;
			this.detail = null;
			await this.load();
		} finally {
			this.deleting = false;
		}
	}

	/** 1234567890123456 -> 1234••••••••3456 */
	mask(v: string) {
		return v ? v.slice(0, 4) + '••••••••' + v.slice(-4) : '—';
	}
}
