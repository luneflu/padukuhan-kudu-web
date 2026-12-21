<script lang="ts">
	import { onMount } from 'svelte';
	import Select from '../ui/Select.svelte';
	import TimePicker from '../ui/TimePicker.svelte';
	import { PushSettings, dayOptions, presets } from '../../lib/admin/push.svelte';

	const vm = new PushSettings();
	onMount(() => vm.load());

	const presetOpts = presets.map((p) => ({ value: p.value, label: p.label }));

	let presetValue = $state('all');

	// Reflect chip changes in the Select without fighting the user.
	$effect(() => {
		presetValue = vm.preset;
	});
</script>

<section class="space-y-5">
	<h2 class="text-xl font-display font-semibold text-ink">Notifikasi surat pengantar</h2>

	{#if !vm.supported}
		<div class="ed-well p-5 text-sm text-ink-2">
			Browser ini tidak mendukung notifikasi push. Gunakan Chrome, Edge, atau Firefox terbaru. Di
			iPhone, pasang aplikasi ke layar utama lebih dahulu.
		</div>
	{:else}
		<div class="ed-well p-6 space-y-6">
			<div class="space-y-2">
				<span class="ed-label text-xs text-muted">Kapan</span>
				<div class="max-w-xs">
					<Select
						bind:value={presetValue}
						options={presetOpts}
						label="Pilihan hari"
						placeholder="Pilih"
						onchange={(v) => vm.applyPreset(v)}
					/>
				</div>
			</div>

			<div class="space-y-2">
				<span class="ed-label text-xs text-muted">Hari</span>
				<div class="flex flex-wrap gap-2">
					{#each dayOptions as d (d.iso)}
						<button
							type="button"
							class={vm.days.includes(d.iso)
								? 'ed-btn-primary min-h-11 min-w-12 px-0 flex-1 text-xs'
								: 'ed-btn-secondary min-h-11 min-w-12 px-0 flex-1 text-xs'}
							onclick={() => vm.toggleDay(d.iso)}
							aria-pressed={vm.days.includes(d.iso)}
						>
							{d.label}
						</button>
					{/each}
				</div>
			</div>

			<div class="space-y-2">
				<span class="ed-label text-xs text-muted">Rentang jam pengiriman</span>
				<div class="flex flex-wrap items-center gap-2">
					<div class="w-28">
						<TimePicker bind:value={vm.timeHM} label="Jam mulai" />
					</div>
					<span class="text-sm text-muted">sampai</span>
					<div class="w-28">
						<TimePicker bind:value={vm.endHM} label="Jam selesai" />
					</div>
					<span class="text-sm text-muted">
						{Intl.DateTimeFormat().resolvedOptions().timeZone === 'Asia/Jakarta' ? 'WIB' : ''}
					</span>
				</div>
				{#if vm.rangeInvalid}
					<p class="text-sm text-error">Jam selesai harus setelah jam mulai.</p>
				{/if}
			</div>

			<div class="rounded-[var(--radius-card)] bg-paper-3 px-4 py-3 space-y-1">
				<p class="text-sm text-ink">
					<i class="fa-solid fa-clock text-muted mr-1.5" aria-hidden="true"></i>
					{vm.summary}
				</p>
				<p class="text-xs text-muted">
					Satu notifikasi dikirim bila ada surat baru yang belum diberitahukan.
				</p>
			</div>

			{#if vm.error}
				<p class="ed-alert-error" role="alert">{vm.error}</p>
			{/if}
			{#if vm.info}
				<p class="text-sm text-green" role="status">{vm.info}</p>
			{/if}

			<div class="flex flex-wrap gap-2 pt-1 border-t border-rule">
				{#if !vm.enabled}
					<button
						type="button"
						class="ed-btn-primary min-h-10 px-4 text-sm gap-2"
						onclick={() => vm.enable()}
						disabled={vm.busy || vm.rangeInvalid}
					>
						<i class="fa-solid fa-bell" aria-hidden="true"></i>
						<span>{vm.busy ? 'Memproses…' : 'Aktifkan notifikasi'}</span>
					</button>
				{:else}
					<button
						type="button"
						class="ed-btn-primary min-h-10 px-4 text-sm gap-2"
						onclick={() => vm.saveSchedule()}
						disabled={vm.busy || vm.rangeInvalid}
					>
						<i class="fa-solid fa-floppy-disk" aria-hidden="true"></i>
						<span>Simpan jadwal</span>
					</button>
					<button
						type="button"
						class="ed-btn-secondary min-h-10 px-4 text-sm gap-2"
						onclick={() => vm.sendTest()}
						disabled={vm.busy}
					>
						<i class="fa-solid fa-paper-plane" aria-hidden="true"></i>
						<span>Kirim uji</span>
					</button>
					<button
						type="button"
						class="ed-btn-danger-ghost min-h-10 px-4 text-sm gap-2"
						onclick={() => vm.disable()}
						disabled={vm.busy}
					>
						<i class="fa-solid fa-bell-slash" aria-hidden="true"></i>
						<span>Matikan</span>
					</button>
				{/if}
			</div>
		</div>
	{/if}
</section>
