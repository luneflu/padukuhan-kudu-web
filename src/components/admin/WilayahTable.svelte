<script lang="ts">
	import { onMount } from 'svelte';
	import Select from '../ui/Select.svelte';
	import Modal from '../ui/Modal.svelte';
	import { WilayahTable } from '../../lib/admin/wilayah.svelte';

	const vm = new WilayahTable();
	onMount(() => vm.load());
</script>

{#if vm.error}<p class="ed-alert-error mb-6" role="alert">{vm.error}</p>{/if}

<section class="space-y-5">
	<div class="ed-well p-5 flex flex-wrap items-center justify-between gap-3">
		<div class="space-y-1">
			<p class="text-base font-display font-semibold text-ink">Dukuh</p>
			<p class="text-sm text-ink-2">Nama Kepala Dukuh: <strong class="text-ink">{vm.dukuh || '—'}</strong></p>
		</div>
		<button type="button" class="ed-btn-secondary min-h-11 px-3 text-xs gap-1.5" onclick={() => vm.editDukuh()}>
			<i class="fa-solid fa-pen" aria-hidden="true"></i><span>Ubah</span>
		</button>
	</div>

	<div class="flex flex-wrap items-center justify-between gap-3">
		<h2 class="text-xl font-display font-semibold text-ink">RW &amp; RT</h2>
		<div class="flex flex-wrap gap-2">
			<button type="button" class="ed-btn-secondary min-h-11 px-4 text-sm gap-2" onclick={() => vm.editRT(null)}>
				<i class="fa-solid fa-plus" aria-hidden="true"></i>
				<span>Tambah RT</span>
			</button>
			<button type="button" class="ed-btn-primary min-h-11 px-4 text-sm gap-2" onclick={() => vm.editRW(null)}>
				<i class="fa-solid fa-plus" aria-hidden="true"></i>
				<span>Tambah RW</span>
			</button>
		</div>
	</div>

	{#if vm.loading}
		<p class="text-sm text-muted">Memuat…</p>
	{:else if vm.rws.length === 0}
		<div class="ed-well p-6 text-sm text-muted">Belum ada data wilayah.</div>
	{:else}
		{#each vm.rws as w (w.id)}
			<div class="ed-well p-5 space-y-4">
				<div class="flex flex-wrap items-center justify-between gap-3">
					<div class="space-y-1">
						<p class="text-base font-display font-semibold text-ink">RW {w.kode}</p>
						<p class="text-sm text-ink-2">
							Ketua RW: <strong class="text-ink">{w.ketua || '—'}</strong>
						</p>
					</div>
					<div class="flex flex-wrap gap-2">
						<button type="button" class="ed-btn-secondary min-h-11 px-3 text-xs gap-1.5" onclick={() => vm.editRW(w)}>
							<i class="fa-solid fa-pen" aria-hidden="true"></i><span>Ubah</span>
						</button>
						<button
							type="button"
							class="ed-btn-danger-ghost min-h-11 px-3 text-xs gap-1.5"
							onclick={() => {
								vm.confirmDelete({ kind: 'rw', id: w.id, label: `RW ${w.kode}` });
							}}
						>
							<i class="fa-solid fa-trash" aria-hidden="true"></i><span>Hapus</span>
						</button>
					</div>
				</div>

				<div class="border-t border-rule pt-3 space-y-2">
					{#each vm.rtsOf(w.id) as t (t.id)}
						<div class="flex flex-wrap items-center justify-between gap-3 py-2">
							<div class="space-y-1">
								<p class="text-base font-display font-semibold text-ink">RT {t.kode}</p>
								<p class="text-sm text-ink-2">
									Ketua RT: <strong class={t.ketua ? 'text-ink' : 'text-muted'}>{t.ketua || '—'}</strong>
								</p>
							</div>
							<div class="flex gap-2">
								<button type="button" class="ed-btn-secondary min-h-11 px-3 text-xs gap-1.5" onclick={() => vm.editRT(t)}>
									<i class="fa-solid fa-pen" aria-hidden="true"></i><span>Ubah</span>
								</button>
								<button
									type="button"
									class="ed-btn-danger-ghost min-h-11 px-3 text-xs gap-1.5"
									onclick={() => {
										vm.confirmDelete({ kind: 'rt', id: t.id, label: `RT ${t.kode}` });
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

<Modal bind:open={vm.rwOpen} title={vm.rwForm.id ? 'Ubah RW' : 'RW baru'}>
	<form id="rw-form" onsubmit={(e) => vm.saveRW(e)} class="space-y-4">
		<label class="block">
			<span class="ed-label text-base text-ink-2">Kode RW</span>
			<input bind:value={vm.rwForm.kode} required placeholder="001" class="ed-input w-full mt-1 num" />
		</label>
		<label class="block">
			<span class="ed-label text-base text-ink-2">Ketua RW</span>
			<input bind:value={vm.rwForm.ketua} class="ed-input w-full mt-1" />
		</label>
	</form>

	{#snippet footer()}
		<div class="flex justify-end gap-2">
			<button type="button" class="ed-btn-secondary min-h-11 px-4 text-sm gap-2" onclick={() => (vm.rwOpen = false)}>
				<i class="fa-solid fa-xmark" aria-hidden="true"></i><span>Batal</span>
			</button>
			<button type="submit" form="rw-form" class="ed-btn-primary min-h-11 px-4 text-sm gap-2">
				<i class="fa-solid fa-floppy-disk" aria-hidden="true"></i><span>Simpan</span>
			</button>
		</div>
	{/snippet}
</Modal>

<Modal bind:open={vm.rtOpen} title={vm.rtForm.id ? 'Ubah RT' : 'RT baru'}>
	<form id="rt-form" onsubmit={(e) => vm.saveRT(e)} class="space-y-4">
		<label class="block">
			<span class="ed-label text-base text-ink-2">Kode RT</span>
			<input bind:value={vm.rtForm.kode} required placeholder="001" class="ed-input w-full mt-1 num" />
		</label>
		<div class="block">
			<span class="ed-label text-base text-ink-2">RW</span>
			<div class="mt-1">
				<Select
					bind:value={vm.rtForm.rw_id}
					label="RW"
					options={vm.rwOpts}
					placeholder="Pilih RW"
				/>
			</div>
		</div>
		<label class="block">
			<span class="ed-label text-base text-ink-2">Ketua RT</span>
			<input bind:value={vm.rtForm.ketua} class="ed-input w-full mt-1" />
		</label>
	</form>

	{#snippet footer()}
		<div class="flex justify-end gap-2">
			<button type="button" class="ed-btn-secondary min-h-11 px-4 text-sm gap-2" onclick={() => (vm.rtOpen = false)}>
				<i class="fa-solid fa-xmark" aria-hidden="true"></i><span>Batal</span>
			</button>
			<button type="submit" form="rt-form" class="ed-btn-primary min-h-11 px-4 text-sm gap-2">
				<i class="fa-solid fa-floppy-disk" aria-hidden="true"></i><span>Simpan</span>
			</button>
		</div>
	{/snippet}
</Modal>

<Modal bind:open={vm.delOpen} title="Hapus wilayah?">
	<p class="text-base text-ink-2">
		Hapus <strong class="text-ink">{vm.delTarget?.label}</strong>?
		{#if vm.delTarget?.kind === 'rw'}Semua RT di bawahnya ikut terhapus.{/if}
	</p>

	{#snippet footer()}
		<div class="flex justify-end gap-2">
			<button type="button" class="ed-btn-secondary min-h-11 px-4 text-sm gap-2" onclick={() => (vm.delOpen = false)}>
				<i class="fa-solid fa-xmark" aria-hidden="true"></i><span>Batal</span>
			</button>
			<button type="button" class="ed-btn-danger min-h-11 px-4 text-sm gap-2" onclick={() => vm.remove()}>
				<i class="fa-solid fa-trash" aria-hidden="true"></i><span>Hapus</span>
			</button>
		</div>
	{/snippet}
</Modal>

<Modal bind:open={vm.dukuhOpen} title="Nama Kepala Dukuh">
	<form id="dukuh-form" onsubmit={(e) => vm.saveDukuh(e)} class="space-y-4">
		<label class="block">
			<span class="ed-label text-base text-ink-2">Dukuh</span>
			<input bind:value={vm.dukuhInput} class="ed-input w-full mt-1" placeholder="Nama dukuh padukuhan" />
		</label>
	</form>

	{#snippet footer()}
		<div class="flex justify-end gap-2">
			<button type="button" class="ed-btn-secondary min-h-11 px-4 text-sm gap-2" onclick={() => (vm.dukuhOpen = false)}>
				<i class="fa-solid fa-xmark" aria-hidden="true"></i><span>Batal</span>
			</button>
			<button type="submit" form="dukuh-form" class="ed-btn-primary min-h-11 px-4 text-sm gap-2">
				<i class="fa-solid fa-floppy-disk" aria-hidden="true"></i><span>Simpan</span>
			</button>
		</div>
	{/snippet}
</Modal>
