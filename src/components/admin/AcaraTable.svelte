<script lang="ts">
	import { onMount } from 'svelte';
	import AcaraCard from '../agenda/AcaraCard.svelte';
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
		</div>
		<button type="button" class="ed-btn-primary min-h-11 px-4 text-sm gap-2" onclick={() => vm.create()}>
			<i class="fa-solid fa-plus" aria-hidden="true"></i>
			<span>Tambah acara</span>
		</button>
	</div>

	{#if vm.error}<p class="ed-alert-error" role="alert">{vm.error}</p>{/if}

	{#if vm.loading}
		<p class="py-10 text-center text-muted">Memuat…</p>
	{:else if vm.items.length === 0}
		<div class="ed-well bg-paper-2 px-6 py-10 text-center space-y-2">
			<i class="fa-regular fa-calendar-xmark text-2xl text-muted" aria-hidden="true"></i>
			<p class="text-ink font-medium">Belum ada acara.</p>
			<p class="text-sm text-muted">Tambahkan acara agar tampil di halaman publik.</p>
		</div>
	{:else}
		<div class="space-y-7">
			{#each vm.days as day (day.iso)}
				<section class="space-y-3">
					<h3 class="border-b border-rule pb-2 font-display font-semibold text-ink capitalize">
						{vm.dayLabel(day.iso)}
					</h3>
					<ul class="grid gap-3 list-none p-0 m-0">
			{#each day.items as a (a.id)}
				<li>
					<AcaraCard acara={a} time={vm.time(a)}>
						{#snippet actions()}
							<span class="flex gap-2">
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
							</span>
						{/snippet}
					</AcaraCard>
				</li>
			{/each}
					</ul>
				</section>
			{/each}
		</div>
	{/if}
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
