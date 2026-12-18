<script lang="ts">
	import { onMount } from 'svelte';
	import SuratFields from './SuratFields.svelte';
	import RiwayatList from './RiwayatList.svelte';
	import { api } from '../../lib/api';
	import { useDraft } from '../../lib/draft';
	import type { Mine, RW, RT, Surat, Wilayah } from '../../lib/types';

	const start = Date.now();
	const DRAFT_KEY = 'surat-pengantar-draft';

	let form = $state({
		rt: '',
		rw: '',
		padukuhan: 'Kudu',
		desa: 'Kudu',
		kecamatan: 'Tanjungsari',
		kabupaten: 'Gunungkidul',
		agama: 'Islam',
		nama: '',
		tempat_lahir: '',
		tanggal_lahir: '',
		jenis_kelamin: 'Laki-laki',
		status_perkawinan: 'Belum Kawin',
		pendidikan: 'SLTA',
		golongan_darah: '-',
		pekerjaan: '',
		alamat: '',
		no_kk: '',
		nik: '',
		keperluan: '',
		website: '',
	});

	let sending = $state(false);
	let error = $state('');
	let nomor = $state('');
	let tab = $state<'form' | 'riwayat'>('form');

	let mine = $state<Mine[]>([]);
	let mineLoading = $state(true);

	let wilayahRT = $state<RT[]>([]);
	let wilayahRW = $state<RW[]>([]);
	let wilayahLoaded = $state(false);

	const draft = useDraft(DRAFT_KEY, () => form);

	// Fallback codes when the wilayah tables are empty.
	const fallbackRT = Array.from({ length: 10 }, (_, i) => ({
		id: -(i + 1),
		kode: String(i + 1).padStart(3, '0'),
		rw_id: 0,
		rw_kode: '001',
		ketua: '',
	}));
	const fallbackRW = [{ id: 0, kode: '001', ketua: '' }];

	const rtSource = $derived(wilayahLoaded && wilayahRT.length > 0 ? wilayahRT : fallbackRT);
	const rwSource = $derived(wilayahLoaded && wilayahRW.length > 0 ? wilayahRW : fallbackRW);

	const rtOpts = $derived(
		rtSource.map((t) => ({
			value: t.kode,
			label: t.ketua ? `RT ${t.kode} — ${t.ketua}` : `RT ${t.kode}`,
		}))
	);
	const rwOpts = $derived(
		rwSource.map((w) => ({
			value: w.kode,
			label: w.ketua ? `RW ${w.kode} — ${w.ketua}` : `RW ${w.kode}`,
		}))
	);

	const selectedRT = $derived(rtSource.find((t) => t.kode === form.rt));
	const selectedRW = $derived(rwSource.find((w) => w.kode === form.rw));

	async function loadWilayah() {
		try {
			const res = await api<Wilayah>('/api/wilayah');
			if (res.ok && res.data) {
				wilayahRT = res.data.rt ?? [];
				wilayahRW = res.data.rw ?? [];
			}
		} finally {
			wilayahLoaded = true;
		}
	}

	async function loadMine() {
		mineLoading = true;
		try {
			const res = await api<{ data: Mine[] }>('/api/surat-pengantar/saya');
			mine = res.data?.data ?? [];
		} finally {
			mineLoading = false;
		}
	}

	let saveTimer: ReturnType<typeof setTimeout> | undefined;
	$effect(() => {
		JSON.stringify(form);
		clearTimeout(saveTimer);
		saveTimer = setTimeout(draft.save, 400);
	});

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		error = '';
		sending = true;
		try {
			const res = await api<Surat>('/api/surat-pengantar', {
				method: 'POST',
				headers: {
					'Content-Type': 'application/json',
					'X-Form-Start': String(start),
				},
				body: JSON.stringify(form),
				fallback: 'Permohonan gagal dikirim. Periksa koneksi internet lalu coba lagi.',
			});
			if (!res.ok) {
				error = res.error;
				return;
			}
			nomor = res.data?.nomor ?? '';
			draft.clear();
			await loadMine();
			tab = 'riwayat';
			window.scrollTo({ top: 0, behavior: 'smooth' });
		} finally {
			sending = false;
		}
	}

	function backToForm() {
		nomor = '';
		tab = 'form';
	}

	onMount(() => {
		draft.load();
		loadWilayah();
		loadMine();
		if (new URLSearchParams(location.search).get('tab') === 'riwayat') tab = 'riwayat';
	});
</script>

<div role="tablist" aria-label="Bagian formulir surat" class="flex flex-wrap gap-2 border-b border-rule pb-4">
	<button
		type="button"
		role="tab"
		aria-selected={tab === 'form'}
		class={tab === 'form' ? 'ed-btn-primary min-h-11 px-4 text-sm gap-2' : 'ed-btn-secondary min-h-11 px-4 text-sm gap-2'}
		onclick={() => (tab = 'form')}
	>
		<i class="fa-solid fa-pen-to-square" aria-hidden="true"></i>
		<span>Ajukan surat</span>
	</button>
	<button
		type="button"
		role="tab"
		aria-selected={tab === 'riwayat'}
		class={tab === 'riwayat' ? 'ed-btn-primary min-h-11 px-4 text-sm gap-2' : 'ed-btn-secondary min-h-11 px-4 text-sm gap-2'}
		onclick={() => (tab = 'riwayat')}
	>
		<i class="fa-solid fa-clock-rotate-left" aria-hidden="true"></i>
		<span>Riwayat {mine.length > 0 ? `(${mine.length})` : ''}</span>
	</button>
</div>

<div class="mt-6">
	{#if tab === 'form'}
		<SuratFields
			bind:form
			{rtOpts}
			{rwOpts}
			{selectedRT}
			{selectedRW}
			{sending}
			{error}
			onsubmit={submit}
		/>
	{:else}
		<RiwayatList bind:items={mine} loading={mineLoading} {nomor} onBackToForm={backToForm} onChanged={loadMine} />
	{/if}
</div>
