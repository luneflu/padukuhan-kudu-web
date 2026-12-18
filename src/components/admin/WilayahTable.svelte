<script lang="ts">
	import { onMount } from 'svelte';
	import { navigate } from 'astro:transitions/client';
	import Select from './Select.svelte';
	import Modal from './Modal.svelte';

	type RW = { id: number; kode: string; ketua: string };
	type RT = { id: number; kode: string; rw_id: number; rw_kode: string; ketua: string };

	let rws = $state<RW[]>([]);
	let rts = $state<RT[]>([]);
	let loading = $state(true);
	let error = $state('');

	let rwOpen = $state(false);
	let rwForm = $state({ id: 0, kode: '', ketua: '' });

	let dukuh = $state('');
	let dukuhOpen = $state(false);
	let dukuhInput = $state('');

	let rtOpen = $state(false);
	let rtForm = $state({ id: 0, kode: '', rw_id: '', ketua: '' });

	let delOpen = $state(false);
	let delTarget = $state<{ kind: 'rw' | 'rt'; id: number; label: string } | null>(null);

	const api = (path: string, init?: RequestInit) =>
		fetch(path, { credentials: 'include', headers: { 'Content-Type': 'application/json' }, ...init });

	const rwOpts = $derived(rws.map((w) => ({ value: String(w.id), label: `RW ${w.kode}` })));

	async function load() {
		loading = true;
		try {
			const res = await api('/api/wilayah');
			if (res.status === 401) return void (await navigate('/admin/login'));
			if (!res.ok) {
				error = 'Gagal memuat data wilayah';
				return;
			}
			const body = await res.json();
			rws = body.rw ?? [];
			rts = body.rt ?? [];
			dukuh = body.dukuh ?? '';
		} finally {
			loading = false;
		}
	}

	function editRW(w: RW | null) {
		rwForm = w ? { id: w.id, kode: w.kode, ketua: w.ketua } : { id: 0, kode: '', ketua: '' };
		rwOpen = true;
	}

	async function saveRW(event: SubmitEvent) {
		event.preventDefault();
		error = '';
		const res = await api('/api/wilayah/rw', { method: 'POST', body: JSON.stringify(rwForm) });
		if (!res.ok) {
			error = (await res.json().catch(() => ({}))).error ?? 'Gagal menyimpan RW';
			return;
		}
		rwOpen = false;
		await load();
	}

	function editRT(t: RT | null, rwId?: number) {
		rtForm = t
			? { id: t.id, kode: t.kode, rw_id: String(t.rw_id), ketua: t.ketua }
			: { id: 0, kode: '', rw_id: String(rwId ?? rws[0]?.id ?? ''), ketua: '' };
		rtOpen = true;
	}

	async function saveRT(event: SubmitEvent) {
		event.preventDefault();
		error = '';
		const payload = { ...rtForm, rw_id: Number(rtForm.rw_id) };
		const res = await api('/api/wilayah/rt', { method: 'POST', body: JSON.stringify(payload) });
		if (!res.ok) {
			error = (await res.json().catch(() => ({}))).error ?? 'Gagal menyimpan RT';
			return;
		}
		rtOpen = false;
		await load();
	}

	function editDukuh() {
		dukuhInput = dukuh;
		dukuhOpen = true;
	}

	async function saveDukuh(event: SubmitEvent) {
		event.preventDefault();
		error = '';
		const res = await api('/api/wilayah/dukuh', { method: 'POST', body: JSON.stringify({ dukuh: dukuhInput }) });
		if (!res.ok) {
			error = (await res.json().catch(() => ({}))).error ?? 'Gagal menyimpan dukuh';
			return;
		}
		dukuhOpen = false;
		await load();
	}

	async function confirmDelete() {
		if (!delTarget) return;
		const path = delTarget.kind === 'rw' ? `/api/wilayah/rw/${delTarget.id}` : `/api/wilayah/rt/${delTarget.id}`;
		const res = await api(path, { method: 'DELETE' });
		if (!res.ok) {
			error = 'Gagal menghapus';
			return;
		}
		delOpen = false;
		delTarget = null;
		await load();
	}

	const rtsOf = (rwId: number) => rts.filter((t) => t.rw_id === rwId);

	onMount(load);
</script>

{#if error}<p class="ed-alert-error mb-6" role="alert">{error}</p>{/if}

<section class="space-y-5">
	<div class="ed-well p-5 flex flex-wrap items-center justify-between gap-3">
		<div class="space-y-1">
			<p class="text-base font-display font-semibold text-ink">Dukuh</p>
			<p class="text-sm text-ink-2">Nama dukuh: <strong class="text-ink">{dukuh || '—'}</strong></p>
		</div>
		<button type="button" class="ed-btn-secondary min-h-9 px-3 text-xs gap-1.5" onclick={editDukuh}>
			<i class="fa-solid fa-pen" aria-hidden="true"></i><span>Ubah</span>
		</button>
	</div>

	<div class="flex flex-wrap items-center justify-between gap-3">
		<h2 class="text-xl font-display font-semibold text-ink">RW &amp; RT</h2>
		<div class="flex flex-wrap gap-2">
			<button type="button" class="ed-btn-secondary min-h-10 px-4 text-sm gap-2" onclick={() => editRT(null)}>
				<i class="fa-solid fa-plus" aria-hidden="true"></i>
				<span>Tambah RT</span>
			</button>
			<button type="button" class="ed-btn-primary min-h-10 px-4 text-sm gap-2" onclick={() => editRW(null)}>
				<i class="fa-solid fa-plus" aria-hidden="true"></i>
				<span>Tambah RW</span>
			</button>
		</div>
	</div>

	{#if loading}
		<p class="text-sm text-muted">Memuat…</p>
	{:else if rws.length === 0}
		<div class="ed-well p-6 text-sm text-muted">Belum ada data wilayah.</div>
	{:else}
		{#each rws as w (w.id)}
			<div class="ed-well p-5 space-y-4">
				<div class="flex flex-wrap items-center justify-between gap-3">
					<div class="space-y-1">
						<p class="text-base font-display font-semibold text-ink">RW {w.kode}</p>
						<p class="text-sm text-ink-2">
							Ketua RW: <strong class="text-ink">{w.ketua || '—'}</strong>
						</p>
					</div>
					<div class="flex flex-wrap gap-2">
						<button type="button" class="ed-btn-secondary min-h-9 px-3 text-xs gap-1.5" onclick={() => editRW(w)}>
							<i class="fa-solid fa-pen" aria-hidden="true"></i><span>Ubah</span>
						</button>
						<button
							type="button"
							class="ed-btn-danger-ghost min-h-9 px-3 text-xs gap-1.5"
							onclick={() => {
								delTarget = { kind: 'rw', id: w.id, label: `RW ${w.kode}` };
								delOpen = true;
							}}
						>
							<i class="fa-solid fa-trash" aria-hidden="true"></i><span>Hapus</span>
						</button>
					</div>
				</div>

				<div class="border-t border-rule pt-3 space-y-2">
					{#each rtsOf(w.id) as t (t.id)}
						<div class="flex flex-wrap items-center justify-between gap-3 py-2">
							<div class="space-y-1">
								<p class="text-base font-display font-semibold text-ink">RT {t.kode}</p>
								<p class="text-sm text-ink-2">
									Ketua RT: <strong class={t.ketua ? 'text-ink' : 'text-muted'}>{t.ketua || '—'}</strong>
								</p>
							</div>
							<div class="flex gap-2">
								<button type="button" class="ed-btn-secondary min-h-9 px-3 text-xs gap-1.5" onclick={() => editRT(t)}>
									<i class="fa-solid fa-pen" aria-hidden="true"></i><span>Ubah</span>
								</button>
								<button
									type="button"
									class="ed-btn-danger-ghost min-h-9 px-3 text-xs gap-1.5"
									onclick={() => {
										delTarget = { kind: 'rt', id: t.id, label: `RT ${t.kode}` };
										delOpen = true;
									}}
								>
									<i class="fa-solid fa-trash" aria-hidden="true"></i><span>Hapus</span>
								</button>
							</div>
						</div>
					{/each}
				</div>
			</div>
		{/each}
	{/if}
</section>

<Modal bind:open={rwOpen} title={rwForm.id ? 'Ubah RW' : 'RW baru'}>
	<form onsubmit={saveRW} class="space-y-4">
		<label class="block">
			<span class="ed-label text-base text-ink-2">Kode RW</span>
			<input bind:value={rwForm.kode} required placeholder="001" class="ed-input w-full mt-1 num" />
		</label>
		<label class="block">
			<span class="ed-label text-base text-ink-2">Ketua RW</span>
			<input bind:value={rwForm.ketua} class="ed-input w-full mt-1" />
		</label>
		<div class="flex justify-end gap-2 pt-1">
			<button type="button" class="ed-btn-secondary min-h-10 px-4 text-sm gap-2" onclick={() => (rwOpen = false)}>
				<i class="fa-solid fa-xmark" aria-hidden="true"></i><span>Batal</span>
			</button>
			<button type="submit" class="ed-btn-primary min-h-10 px-4 text-sm gap-2">
				<i class="fa-solid fa-floppy-disk" aria-hidden="true"></i><span>Simpan</span>
			</button>
		</div>
	</form>
</Modal>

<Modal bind:open={rtOpen} title={rtForm.id ? 'Ubah RT' : 'RT baru'}>
	<form onsubmit={saveRT} class="space-y-4">
		<label class="block">
			<span class="ed-label text-base text-ink-2">Kode RT</span>
			<input bind:value={rtForm.kode} required placeholder="001" class="ed-input w-full mt-1 num" />
		</label>
		<div class="block">
			<span class="ed-label text-base text-ink-2">RW</span>
			<div class="mt-1">
				<Select
					bind:value={rtForm.rw_id}
					label="RW"
					options={rwOpts}
					placeholder="Pilih RW"
				/>
			</div>
		</div>
		<label class="block">
			<span class="ed-label text-base text-ink-2">Ketua RT</span>
			<input bind:value={rtForm.ketua} class="ed-input w-full mt-1" />
		</label>
		<div class="flex justify-end gap-2 pt-1">
			<button type="button" class="ed-btn-secondary min-h-10 px-4 text-sm gap-2" onclick={() => (rtOpen = false)}>
				<i class="fa-solid fa-xmark" aria-hidden="true"></i><span>Batal</span>
			</button>
			<button type="submit" class="ed-btn-primary min-h-10 px-4 text-sm gap-2">
				<i class="fa-solid fa-floppy-disk" aria-hidden="true"></i><span>Simpan</span>
			</button>
		</div>
	</form>
</Modal>

<Modal bind:open={delOpen} title="Hapus wilayah?">
	<p class="text-base text-ink-2">
		Hapus <strong class="text-ink">{delTarget?.label}</strong>?
		{#if delTarget?.kind === 'rw'}Semua RT di bawahnya ikut terhapus.{/if}
	</p>
	<div class="flex justify-end gap-2">
		<button type="button" class="ed-btn-secondary min-h-10 px-4 text-sm gap-2" onclick={() => (delOpen = false)}>
			<i class="fa-solid fa-xmark" aria-hidden="true"></i><span>Batal</span>
		</button>
		<button type="button" class="ed-btn-danger min-h-10 px-4 text-sm gap-2" onclick={confirmDelete}>
			<i class="fa-solid fa-trash" aria-hidden="true"></i><span>Hapus</span>
		</button>
	</div>
</Modal>

<Modal bind:open={dukuhOpen} title="Nama Dukuh">
	<form onsubmit={saveDukuh} class="space-y-4">
		<label class="block">
			<span class="ed-label text-base text-ink-2">Dukuh</span>
			<input bind:value={dukuhInput} class="ed-input w-full mt-1" placeholder="Nama dukuh padukuhan" />
		</label>
		<div class="flex justify-end gap-2 pt-1">
			<button type="button" class="ed-btn-secondary min-h-10 px-4 text-sm gap-2" onclick={() => (dukuhOpen = false)}>
				<i class="fa-solid fa-xmark" aria-hidden="true"></i><span>Batal</span>
			</button>
			<button type="submit" class="ed-btn-primary min-h-10 px-4 text-sm gap-2">
				<i class="fa-solid fa-floppy-disk" aria-hidden="true"></i><span>Simpan</span>
			</button>
		</div>
	</form>
</Modal>
