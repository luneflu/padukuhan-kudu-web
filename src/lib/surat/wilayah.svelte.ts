import { api } from '../api';
import type { Option, RW, RT, Wilayah } from '../types';

// Fallback codes when the wilayah tables are empty, so the form never dies.
const FALLBACK_RT: RT[] = Array.from({ length: 10 }, (_, i) => ({
	id: -(i + 1),
	kode: String(i + 1).padStart(3, '0'),
	rw_id: 0,
	rw_kode: '001',
	ketua: '',
}));
const FALLBACK_RW: RW[] = [{ id: 0, kode: '001', ketua: '' }];

/** Public RT/RW source for the surat form. No markup. */
export class WilayahSource {
	rt = $state<RT[]>([]);
	rw = $state<RW[]>([]);
	loaded = $state(false);

	get rtSource(): RT[] {
		return this.loaded && this.rt.length > 0 ? this.rt : FALLBACK_RT;
	}

	get rwSource(): RW[] {
		return this.loaded && this.rw.length > 0 ? this.rw : FALLBACK_RW;
	}

	get rtOpts(): Option[] {
		return this.rtSource.map((t) => ({
			value: t.kode,
			label: t.ketua ? `RT ${t.kode} — ${t.ketua}` : `RT ${t.kode}`,
		}));
	}

	get rwOpts(): Option[] {
		return this.rwSource.map((w) => ({
			value: w.kode,
			label: w.ketua ? `RW ${w.kode} — ${w.ketua}` : `RW ${w.kode}`,
		}));
	}

	findRT(kode: string): RT | undefined {
		return this.rtSource.find((t) => t.kode === kode);
	}

	findRW(kode: string): RW | undefined {
		return this.rwSource.find((w) => w.kode === kode);
	}

	async load() {
		try {
			const res = await api<Wilayah>('/api/wilayah');
			if (res.ok && res.data) {
				this.rt = res.data.rt ?? [];
				this.rw = res.data.rw ?? [];
			}
		} finally {
			this.loaded = true;
		}
	}
}
