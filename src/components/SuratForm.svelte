<script lang="ts">
	import { onMount } from 'svelte';
	import Select from './admin/Select.svelte';
	import Modal from './admin/Modal.svelte';
	import BirthDateInput from './BirthDateInput.svelte';

	const start = Date.now();

	type Mine = { id: number; nomor: string; nama: string; keperluan: string; created_at: string };

	let mine = $state<Mine[]>([]);
	let mineLoading = $state(true);
	let cancelling = $state<number | null>(null);
	let confirmTarget = $state<Mine | null>(null);
	let confirmOpen = $state(false);

	const DRAFT_KEY = 'surat-pengantar-draft';

	function saveDraft() {
		try {
			localStorage.setItem(DRAFT_KEY, JSON.stringify(form));
		} catch {}
	}

	function loadDraft() {
		try {
			const raw = localStorage.getItem(DRAFT_KEY);
			if (!raw) return;
			const saved = JSON.parse(raw);
			for (const k of Object.keys(form)) {
				if (typeof saved[k] === 'string') (form as Record<string, string>)[k] = saved[k];
			}

		} catch {}
	}

	function clearDraft() {
		try {
			localStorage.removeItem(DRAFT_KEY);
		} catch {}
	}

	let saveTimer: ReturnType<typeof setTimeout> | undefined;
	$effect(() => {
		JSON.stringify(form);
		clearTimeout(saveTimer);
		saveTimer = setTimeout(saveDraft, 400);
	});

	type WilayahRW = { id: number; kode: string; ketua: string };
	type WilayahRT = { id: number; kode: string; rw_id: number; rw_kode: string; ketua: string };
	let wilayahRT = $state<WilayahRT[]>([]);
	let wilayahRW = $state<WilayahRW[]>([]);
	let wilayahLoaded = $state(false);

	// Fallback codes when wilayah tables are empty.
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
			const res = await fetch('/api/wilayah');
			if (res.ok) {
				const body = await res.json();
				wilayahRT = body.rt ?? [];
				wilayahRW = body.rw ?? [];
			}
		} finally {
			wilayahLoaded = true;
		}
	}

	const digits = (v: string) => v.replace(/\D/g, '').slice(0, 16);
	const kkInvalid = $derived(form.no_kk.length > 0 && form.no_kk.length !== 16);
	const nikInvalid = $derived(form.nik.length > 0 && form.nik.length !== 16);

	const fmtDate = (v: string) =>
		new Date(v).toLocaleDateString('id-ID', { day: '2-digit', month: 'short', year: 'numeric' });

	async function loadMine() {
		mineLoading = true;
		try {
			const res = await fetch('/api/surat-pengantar/saya');
			if (res.ok) mine = (await res.json()).data ?? [];
		} finally {
			mineLoading = false;
		}
	}

	async function confirmCancel() {
		if (!confirmTarget) return;
		const id = confirmTarget.id;
		cancelling = id;
		try {
			const res = await fetch(`/api/surat-pengantar/saya/${id}`, { method: 'DELETE' });
			if (res.ok || res.status === 404) await loadMine();
			confirmOpen = false;
			confirmTarget = null;
		} finally {
			cancelling = null;
		}
	}

	onMount(() => {
		loadDraft();
		loadWilayah();
		loadMine();
		if (new URLSearchParams(location.search).get('tab') === 'riwayat') tab = 'riwayat';
	});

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

	const opts = {
		jk: [
			{ value: 'Laki-laki', label: 'Laki-laki' },
			{ value: 'Perempuan', label: 'Perempuan' },
		],
		status: [
			{ value: 'Belum Kawin', label: 'Belum Kawin' },
			{ value: 'Kawin', label: 'Kawin' },
			{ value: 'Cerai Hidup', label: 'Cerai Hidup' },
			{ value: 'Cerai Mati', label: 'Cerai Mati' },
		],
		agama: [
			{ value: 'Islam', label: 'Islam' },
			{ value: 'Kristen', label: 'Kristen' },
			{ value: 'Katholik', label: 'Katholik' },
			{ value: 'Hindu', label: 'Hindu' },
			{ value: 'Budha', label: 'Budha' },
			{ value: 'Penghayat Kepercayaan', label: 'Penghayat Kepercayaan' },
		],
		pendidikan: [
			{ value: 'SD', label: 'SD' },
			{ value: 'SLTP', label: 'SLTP' },
			{ value: 'SLTA', label: 'SLTA' },
			{ value: 'Diploma', label: 'Diploma' },
			{ value: 'S1', label: 'S1' },
			{ value: 'S2', label: 'S2' },
			{ value: 'S3', label: 'S3' },
		],
		darah: [
			{ value: '-', label: 'Tidak tahu' },
			{ value: 'A', label: 'A' },
			{ value: 'B', label: 'B' },
			{ value: 'AB', label: 'AB' },
			{ value: 'O', label: 'O' },
		],
	};

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		error = '';
		sending = true;
		try {
			const res = await fetch('/api/surat-pengantar', {
				method: 'POST',
				headers: {
					'Content-Type': 'application/json',
					'X-Form-Start': String(start),
				},
				body: JSON.stringify(form),
			});
			const body = await res.json().catch(() => ({}));
			if (!res.ok) {
				error =
					body.error ??
					'Permohonan gagal dikirim. Periksa koneksi internet lalu coba lagi.';
				return;
			}
			nomor = body.nomor ?? '';
			clearDraft();
			await loadMine();
			tab = 'riwayat';
			window.scrollTo({ top: 0, behavior: 'smooth' });
		} finally {
			sending = false;
		}
	}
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

{#if tab === 'form'}
	<form onsubmit={submit} class="space-y-8 mt-6">
		{#if error}
			<p class="ed-alert-error" role="alert">{error}</p>
		{/if}

		<fieldset class="space-y-4">
			<legend class="ed-label text-base text-ink-2 uppercase tracking-wide">Wilayah</legend>
			<div class="grid gap-4 sm:grid-cols-2">
				<div class="block">
					<span class="ed-label text-base text-ink-2">Pilih RT</span>
					<div class="mt-1">
						<Select bind:value={form.rt} options={rtOpts} label="RT" placeholder="Pilih RT" />
					</div>
					{#if selectedRT?.ketua}
						<p class="text-sm text-muted mt-1">Ketua RT: {selectedRT.ketua}</p>
					{/if}
				</div>
				<div class="block">
					<span class="ed-label text-base text-ink-2">Pilih RW</span>
					<div class="mt-1">
						<Select bind:value={form.rw} options={rwOpts} label="RW" placeholder="Pilih RW" />
					</div>
					{#if selectedRW?.ketua}
						<p class="text-sm text-muted mt-1">Ketua RW: {selectedRW.ketua}</p>
					{/if}
				</div>
			</div>
		</fieldset>

		<fieldset class="space-y-4">
			<legend class="ed-label text-base text-ink-2 uppercase tracking-wide">Data pemohon</legend>
			<div class="grid gap-4 sm:grid-cols-2">
				<label class="block sm:col-span-2">
					<span class="ed-label text-base text-ink-2">Nama</span>
					<input bind:value={form.nama} required class="ed-input w-full mt-1" />
				</label>
				<label class="block">
					<span class="ed-label text-base text-ink-2">Tempat lahir</span>
					<input bind:value={form.tempat_lahir} required class="ed-input w-full mt-1" />
				</label>
				<div class="block">
					<span class="ed-label text-base text-ink-2">Tanggal lahir</span>
					<div class="mt-1"><BirthDateInput bind:value={form.tanggal_lahir} label="Tanggal lahir" /></div>
				</div>
				<div class="block">
					<span class="ed-label text-base text-ink-2">Jenis kelamin</span>
					<div class="mt-1"><Select bind:value={form.jenis_kelamin} options={opts.jk} label="Jenis kelamin" /></div>
				</div>
				<div class="block">
					<span class="ed-label text-base text-ink-2">Status perkawinan</span>
					<div class="mt-1"><Select bind:value={form.status_perkawinan} options={opts.status} label="Status perkawinan" /></div>
				</div>
				<div class="block">
					<span class="ed-label text-base text-ink-2">Agama</span>
					<div class="mt-1"><Select bind:value={form.agama} options={opts.agama} label="Agama" /></div>
				</div>
				<div class="block">
					<span class="ed-label text-base text-ink-2">Pendidikan</span>
					<div class="mt-1"><Select bind:value={form.pendidikan} options={opts.pendidikan} label="Pendidikan" /></div>
				</div>
				<div class="block">
					<span class="ed-label text-base text-ink-2">Golongan darah</span>
					<div class="mt-1"><Select bind:value={form.golongan_darah} options={opts.darah} label="Golongan darah" /></div>
				</div>
				<label class="block">
					<span class="ed-label text-base text-ink-2">Pekerjaan</span>
					<input bind:value={form.pekerjaan} required class="ed-input w-full mt-1" />
				</label>
				<label class="block sm:col-span-2">
					<span class="ed-label text-base text-ink-2">Alamat</span>
					<textarea bind:value={form.alamat} required rows="3" class="ed-input ed-textarea w-full mt-1"></textarea>
				</label>
				<label class="block">
					<span class="ed-label text-base text-ink-2">
						No. KK
						<span class="text-muted num font-normal">({form.no_kk.length}/16)</span>
					</span>
					<input
						bind:value={form.no_kk}
						oninput={(e) => (form.no_kk = digits(e.currentTarget.value))}
						required
						inputmode="numeric"
						maxlength="16"
						placeholder="16 angka sesuai KK"
						class="ed-input w-full mt-1 num"
						class:border-error={kkInvalid}
						aria-invalid={kkInvalid}
						aria-describedby="kk-help"
					/>
					{#if kkInvalid}
						<p id="kk-help" class="text-sm text-error mt-1">Nomor KK harus 16 angka.</p>
					{/if}
				</label>
				<label class="block">
					<span class="ed-label text-base text-ink-2">
						NIK
						<span class="text-muted num font-normal">({form.nik.length}/16)</span>
					</span>
					<input
						bind:value={form.nik}
						oninput={(e) => (form.nik = digits(e.currentTarget.value))}
						required
						inputmode="numeric"
						maxlength="16"
						placeholder="16 angka sesuai KTP"
						class="ed-input w-full mt-1 num"
						class:border-error={nikInvalid}
						aria-invalid={nikInvalid}
						aria-describedby="nik-help"
					/>
					{#if nikInvalid}
						<p id="nik-help" class="text-sm text-error mt-1">NIK harus 16 angka.</p>
					{/if}
				</label>
				<label class="block sm:col-span-2">
					<span class="ed-label text-base text-ink-2">Keperluan</span>
					<textarea bind:value={form.keperluan} required rows="3" class="ed-input ed-textarea w-full mt-1"></textarea>
				</label>
			</div>
		</fieldset>

		<!-- honeypot -->
		<div class="hidden" aria-hidden="true">
			<label>Website <input bind:value={form.website} tabindex="-1" autocomplete="off" /></label>
		</div>

		<div class="flex flex-wrap items-center justify-between gap-3 pt-2 border-t border-rule">
			<p class="text-xs text-muted ed-label">
				<i class="fa-solid fa-lock mr-1" aria-hidden="true"></i>
				Data hanya dipakai untuk pembuatan surat. Butuh bantuan? Hubungi balai padukuhan.
			</p>
			<button type="submit" class="ed-btn-primary min-h-10 px-5 text-sm gap-2" disabled={sending}>
				<i class="fa-solid fa-paper-plane" aria-hidden="true"></i>
				<span>{sending ? 'Mengirim…' : 'Kirim permohonan'}</span>
			</button>
		</div>
	</form>
{:else}
	{#if nomor}
		<div class="ed-well p-6 space-y-3 mt-6">
			<h2 class="text-xl font-display font-semibold text-ink">
				<i class="fa-solid fa-circle-check text-green mr-2" aria-hidden="true"></i>
				Permohonan terkirim
			</h2>
			<p class="text-base text-ink-2">
				Nomor surat Anda: <strong class="text-ink num">{nomor}</strong>
			</p>
			<p class="text-sm text-muted">
				Silakan hubungi pengurus RT atau balai padukuhan untuk mengambil surat yang sudah
				ditandatangani.
			</p>
			<button
				type="button"
				class="ed-btn-primary min-h-11 px-4 text-sm gap-2"
				onclick={() => {
					nomor = '';
					tab = 'form';
				}}
			>
				<i class="fa-solid fa-plus" aria-hidden="true"></i>
				<span>Ajukan surat lain</span>
			</button>
		</div>
	{/if}

	<section class="space-y-4 mt-6">
		<h2 class="text-lg font-display font-semibold text-ink">Riwayat permohonan</h2>
		<p class="text-sm text-muted">
			Permohonan yang dikirim dari perangkat ini. Batalkan bila salah isi.
		</p>
		{#if mineLoading}
			<p class="text-sm text-muted">Memuat…</p>
		{:else if mine.length === 0}
			<div class="ed-well p-6 space-y-3">
				<p class="text-base text-ink-2">Belum ada permohonan dari perangkat ini.</p>
				<button
					type="button"
					class="ed-btn-primary min-h-11 px-4 text-sm gap-2"
					onclick={() => (tab = 'form')}
				>
					<i class="fa-solid fa-pen-to-square" aria-hidden="true"></i>
					<span>Ajukan surat</span>
				</button>
			</div>
		{/if}
		<ul class="space-y-2 list-none p-0 m-0">
			{#each mine as m (m.id)}
				<li class="ed-well p-4 flex flex-wrap items-center justify-between gap-3">
					<div class="space-y-0.5">
						<p class="text-sm text-ink num">{m.nomor}</p>
						<p class="text-xs text-muted">
							{m.nama} · {m.keperluan} · {fmtDate(m.created_at)}
						</p>
					</div>
					<button
						type="button"
						class="ed-btn-danger-ghost min-h-9 px-3 text-xs gap-1.5"
						onclick={() => {
							confirmTarget = m;
							confirmOpen = true;
						}}
						disabled={cancelling === m.id}
					>
						<i class="fa-solid fa-trash" aria-hidden="true"></i>
						<span>{cancelling === m.id ? 'Membatalkan…' : 'Batalkan'}</span>
					</button>
				</li>
			{/each}
		</ul>
	</section>
{/if}

<Modal bind:open={confirmOpen} title="Batalkan permohonan?">
	{#if confirmTarget}
		<p class="text-base text-ink-2">
			Permohonan <strong class="text-ink num">{confirmTarget.nomor}</strong> atas nama
			<strong class="text-ink">{confirmTarget.nama}</strong> akan dihapus dan tidak bisa
			dikembalikan.
		</p>
	{/if}
	<div class="flex flex-wrap justify-end gap-2">
		<button
			type="button"
			class="ed-btn-secondary min-h-11 px-4 text-sm gap-2"
			onclick={() => (confirmOpen = false)}
		>
			<i class="fa-solid fa-arrow-left" aria-hidden="true"></i>
			<span>Jangan hapus</span>
		</button>
		<button
			type="button"
			class="ed-btn-danger min-h-11 px-4 text-sm gap-2"
			onclick={confirmCancel}
			disabled={cancelling !== null}
		>
			<i class="fa-solid fa-trash" aria-hidden="true"></i>
			<span>{cancelling !== null ? 'Menghapus…' : 'Ya, batalkan'}</span>
		</button>
	</div>
</Modal>
