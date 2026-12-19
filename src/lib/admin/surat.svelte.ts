import { api } from '../api';
import type { Meta, Surat } from '../types';

/** State + rules for the admin surat list. No markup. */
export class SuratTable {
	items = $state<Surat[]>([]);
	loading = $state(true);
	error = $state('');

	page = $state(1);
	perPage = $state(10);
	meta = $state<Meta>({ page: 1, per_page: 10, total: 0, last: 1 });

	detail = $state<Surat | null>(null);
	detailOpen = $state(false);

	deleteOpen = $state(false);
	deleting = $state(false);

	async load() {
		this.loading = true;
		this.error = '';
		try {
			const res = await api<{ data: Surat[]; meta: Meta }>(
				`/api/surat-pengantar?page=${this.page}&per_page=${this.perPage}`,
				{ auth: true, fallback: 'Gagal memuat data surat.' }
			);
			if (!res.ok) {
				this.error = res.error;
				return;
			}
			this.items = res.data?.data ?? [];
			if (res.data?.meta) this.meta = res.data.meta;
		} finally {
			this.loading = false;
		}
	}

	async go(page: number) {
		if (page < 1 || page > this.meta.last || page === this.page) return;
		this.page = page;
		await this.load();
	}

	async setPerPage(per: number) {
		if (per === this.perPage) return;
		this.perPage = per;
		this.page = 1;
		await this.load();
	}

	/** At most 5 page numbers around the current one; "…" marks skipped gaps. */
	get pages(): (number | '…')[] {
		const last = this.meta.last;
		const cur = this.meta.page;
		if (last <= 7) return Array.from({ length: last }, (_, i) => i + 1);

		let start = Math.max(2, cur - 2);
		let end = Math.min(last - 1, cur + 2);
		if (cur <= 4) {
			start = 2;
			end = 5;
		}
		if (cur >= last - 3) {
			start = last - 4;
			end = last - 1;
		}

		const out: (number | '…')[] = [1];
		if (start > 2) out.push('…');
		for (let i = start; i <= end; i++) out.push(i);
		if (end < last - 1) out.push('…');
		out.push(last);
		return out;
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
			// Step back when the last row on the page was removed.
			if (this.items.length === 1 && this.page > 1) this.page--;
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
