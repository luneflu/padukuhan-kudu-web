<script lang="ts">
	import { onMount } from 'svelte';
	import Modal from '../ui/Modal.svelte';
	import Select from '../ui/Select.svelte';
	import { AcaraTable } from '../../lib/admin/agenda.svelte';
	import { fmtLongDate } from '../../lib/format';

	const vm = new AcaraTable();
	onMount(() => vm.load());

	// Form date is three selects, same reason as BirthDateInput: no calendar.
	const months = [
		'Januari', 'Februari', 'Maret', 'April', 'Mei', 'Juni',
		'Juli', 'Agustus', 'September', 'Oktober', 'November', 'Desember',
	];
	const thisYear = new Date().getFullYear();
	const yearOpts = Array.from({ length: 4 }, (_, i) => ({
		value: String(thisYear - 1 + i),
		label: String(thisYear - 1 + i),
	}));
	const monthOpts = months.map((m, i) => ({ value: String(i + 1).padStart(2, '0'), label: m }));
	const dayOpts = Array.from({ length: 31 }, (_, i) => ({
		value: String(i + 1).padStart(2, '0'),
		label: String(i + 1),
	}));
	const [fy, fm, fd] = $derived(vm.form.tanggal.split('-'));

	function setDate(part: 'y' | 'm' | 'd', v: string) {
		const y = part === 'y' ? v : fy;
		const m = part === 'm' ? v : fm;
		const d = part === 'd' ? v : fd;
		vm.form.tanggal = `${y}-${m}-${d}`;
	}
</script>

<section class="space-y-5">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div class="space-y-1">
			<h2 class="text-xl font-display font-semibold text-ink">Agenda</h2>
			<p class="text-sm text-muted ed-label">Acara yang tampil di halaman publik /agenda.</p>
		</div>
		<button type="button" class="ed-btn-primary min-h-11 px-4 text-sm gap-2" onclick={() => vm.create()}>
			<i class="fa-solid fa-plus" aria-hidden="true"></i>
			<span>Tambah acara</span>
		</button>
	</div>

	{#if vm.error}<p class="ed-alert-error" role="alert">{vm.error}</p>{/if}

	<div class="ed-well overflow-x-auto">
		<table class="w-full text-sm">
			<thead>
				<tr class="border-b border-rule text-left ed-label text-xs text-muted">
					<th class="px-4 py-3 font-medium">Tanggal</th>
					<th class="px-4 py-3 font-medium">Waktu</th>
					<th class="px-4 py-3 font-medium">Acara</th>
					<th class="px-4 py-3 font-medium">Tampil</th>
					<th class="px-4 py-3 font-medium text-right">Aksi</th>
				</tr>
			</thead>
			<tbody>
				{#if vm.loading}
					<tr><td colspan="5" class="px-4 py-8 text-center text-muted">Memuat…</td></tr>
				{:else if vm.items.length === 0}
					<tr><td colspan="5" class="px-4 py-8 text-center text-muted">Belum ada acara.</td></tr>
				{:else}
					{#each vm.items as a (a.id)}
						<tr class="border-b border-rule/60 last:border-0">
							<td class="px-4 py-3 capitalize text-ink">{fmtLongDate(a.tanggal)}</td>
							<td class="px-4 py-3 num text-muted">{vm.time(a)}</td>
							<td class="px-4 py-3 text-ink">
								<span class="block">{a.judul}</span>
								{#if a.lokasi}<span class="block text-xs text-muted">{a.lokasi}</span>{/if}
							</td>
							<td class="px-4 py-3">
								<button
									type="button"
									class="min-h-11 px-3 text-xs flex items-center gap-2 cursor-pointer"
									onclick={() => vm.togglePublish(a)}
									aria-pressed={a.published}
									aria-label={`Tampilkan ${a.judul} di halaman publik`}
								>
									{#if a.published}
										<span class="ed-tag">Tampil</span>
									{:else}
										<span class="ed-tag-warm">Draf</span>
									{/if}
								</button>
							</td>
							<td class="px-4 py-3">
								<div class="flex justify-end gap-2">
									<button
										type="button"
										class="ed-btn-secondary min-h-11 px-3 text-xs gap-1.5"
										onclick={() => vm.edit(a)}
									>
										<i class="fa-solid fa-pen" aria-hidden="true"></i>
										<span>Ubah</span>
									</button>
									<button
										type="button"
										class="ed-btn-danger-ghost min-h-11 px-3 text-xs gap-1.5"
										onclick={() => vm.confirmDelete(a)}
									>
										<i class="fa-solid fa-trash" aria-hidden="true"></i>
										<span>Hapus</span>
									</button>
								</div>
							</td>
						</tr>
					{/each}
				{/if}
			</tbody>
		</table>
	</div>
</section>

<Modal bind:open={vm.formOpen} title={vm.editing ? 'Ubah acara' : 'Tambah acara'}>
	<form id="acara-form" class="space-y-4" onsubmit={(e) => vm.save(e)}>
		<div>
			<label class="ed-label text-xs text-muted" for="acara-judul">Judul acara</label>
			<input
				id="acara-judul"
				class="ed-input w-full mt-1"
				bind:value={vm.form.judul}
				required
				maxlength="120"
				placeholder="Contoh: Kerja bakti lingkungan"
			/>
		</div>

		<div class="space-y-2">
			<span class="ed-label text-xs text-muted">Tanggal</span>
			<div class="grid grid-cols-3 gap-2">
				<Select value={fd} options={dayOpts} label="Tanggal" onchange={(v) => setDate('d', v)} />
				<Select value={fm} options={monthOpts} label="Bulan" onchange={(v) => setDate('m', v)} />
				<Select value={fy} options={yearOpts} label="Tahun" onchange={(v) => setDate('y', v)} />
			</div>
		</div>

		<label class="flex items-center gap-3 min-h-11">
			<input type="checkbox" class="h-5 w-5" bind:checked={vm.form.seharian} />
			<span class="text-sm text-ink">Seharian</span>
		</label>

		{#if !vm.form.seharian}
			<div class="grid grid-cols-2 gap-3">
				<div>
					<label class="ed-label text-xs text-muted" for="acara-mulai">Mulai</label>
					<input id="acara-mulai" type="time" class="ed-input w-full mt-1" bind:value={vm.form.mulai} />
				</div>
				<div>
					<label class="ed-label text-xs text-muted" for="acara-selesai">Selesai</label>
					<input id="acara-selesai" type="time" class="ed-input w-full mt-1" bind:value={vm.form.selesai} />
				</div>
			</div>
		{/if}

		<div>
			<label class="ed-label text-xs text-muted" for="acara-lokasi">Lokasi</label>
			<input
				id="acara-lokasi"
				class="ed-input w-full mt-1"
				bind:value={vm.form.lokasi}
				maxlength="120"
				placeholder="Contoh: Balai padukuhan"
			/>
		</div>

		<div>
			<label class="ed-label text-xs text-muted" for="acara-deskripsi">Keterangan</label>
			<textarea
				id="acara-deskripsi"
				class="ed-input ed-textarea w-full mt-1"
				bind:value={vm.form.deskripsi}
				rows="3"
				maxlength="500"
			></textarea>
		</div>

		<label class="flex items-center gap-3 min-h-11">
			<input type="checkbox" class="h-5 w-5" bind:checked={vm.form.published} />
			<span class="text-sm text-ink">Tampilkan di halaman publik</span>
		</label>
	</form>

	{#snippet footer()}
		<div class="flex flex-wrap justify-end gap-2">
			<button
				type="button"
				class="ed-btn-secondary min-h-11 px-4 text-sm gap-2"
				onclick={() => (vm.formOpen = false)}
			>
				<i class="fa-solid fa-xmark" aria-hidden="true"></i>
				<span>Batal</span>
			</button>
			<button
				type="submit"
				form="acara-form"
				class="ed-btn-primary min-h-11 px-4 text-sm gap-2"
				disabled={vm.saving}
			>
				<i class="fa-solid fa-floppy-disk" aria-hidden="true"></i>
				<span>{vm.saving ? 'Menyimpan…' : 'Simpan'}</span>
			</button>
		</div>
	{/snippet}
</Modal>

<Modal bind:open={vm.deleteOpen} title="Hapus acara">
	<p class="text-sm text-ink-2">
		Hapus acara <strong class="text-ink">{vm.deleteTarget?.judul}</strong> pada
		<strong class="text-ink">{vm.deleteTarget ? fmtLongDate(vm.deleteTarget.tanggal) : ''}</strong>?
	</p>

	{#snippet footer()}
		<div class="flex flex-wrap justify-end gap-2">
			<button
				type="button"
				class="ed-btn-secondary min-h-11 px-4 text-sm gap-2"
				onclick={() => (vm.deleteOpen = false)}
			>
				<i class="fa-solid fa-xmark" aria-hidden="true"></i>
				<span>Batal</span>
			</button>
			<button
				type="button"
				class="ed-btn-danger min-h-11 px-4 text-sm gap-2"
				onclick={() => vm.remove()}
				disabled={vm.deleting}
			>
				<i class="fa-solid fa-trash" aria-hidden="true"></i>
				<span>{vm.deleting ? 'Menghapus…' : 'Hapus'}</span>
			</button>
		</div>
	{/snippet}
</Modal>
