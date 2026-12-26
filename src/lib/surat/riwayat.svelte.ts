import { api } from '../api';
import type { Mine } from '../types';

/** Cancel flow for the public riwayat list. No markup. */
export class Riwayat {
	cancelling = $state<number | null>(null);
	confirmTarget = $state<Mine | null>(null);
	confirmOpen = $state(false);
	detail = $state<Mine | null>(null);
	detailOpen = $state(false);

	open(m: Mine) {
		this.detail = m;
		this.detailOpen = true;
	}
	error = $state('');

	ask(m: Mine) {
		this.confirmTarget = m;
		this.confirmOpen = true;
	}

	/** Deletes the targeted submission; 404 means it is already gone. */
	async confirm(): Promise<boolean> {
		if (!this.confirmTarget) return false;
		const id = this.confirmTarget.id;
		this.cancelling = id;
		this.error = '';
		try {
			const res = await api(`/api/surat-pengantar/saya/${id}`, { method: 'DELETE', silent: [404] });
			if (!res.ok && res.status !== 404) {
				this.error = res.error;
				return false;
			}
			return true;
		} finally {
			this.cancelling = null;
			this.confirmOpen = false;
			this.confirmTarget = null;
		}
	}
}
