<script lang="ts">
	import { onMount } from 'svelte';
	import { PushSettings, dayOptions } from '../../lib/admin/push.svelte';

	const vm = new PushSettings();
	onMount(() => vm.load());
</script>

<section class="space-y-5">
	<h2 class="text-xl font-display font-semibold text-ink">Notifikasi surat pengantar</h2>

	{#if !vm.supported}
		<div class="ed-well p-5 text-sm text-ink-2">
			Browser ini tidak mendukung notifikasi push. Gunakan Chrome, Edge, atau Firefox terbaru.
			Di iPhone, pasang aplikasi ke layar utama lebih dahulu.
		</div>
	{:else}
		<div class="ed-well p-5 space-y-5">
			<div class="space-y-2">
				<p class="ed-label text-xs text-muted">Hari pengiriman</p>
				<p class="text-sm text-muted">Kosongkan untuk menerima setiap hari.</p>
				<div class="flex flex-wrap gap-2">
					{#each dayOptions as d (d.iso)}
						<button
							type="button"
							class={vm.days.includes(d.iso) ? 'ed-btn-primary min-h-9 px-3 text-xs' : 'ed-btn-secondary min-h-9 px-3 text-xs'}
							onclick={() => vm.toggleDay(d.iso)}
							aria-pressed={vm.days.includes(d.iso)}
						>
							{d.label}
						</button>
					{/each}
				</div>
			</div>

			<label class="block max-w-[10rem]">
				<span class="ed-label text-xs text-muted">Jam</span>
				<input type="time" bind:value={vm.timeHM} class="ed-input w-full mt-1" />
			</label>

			<p class="text-sm text-muted">
				Notifikasi dikirim satu kali pada jam tersebut, hanya bila ada surat baru yang belum
				diberitahukan.
			</p>

			{#if vm.error}
				<p class="ed-alert-error" role="alert">{vm.error}</p>
			{/if}
			{#if vm.info}
				<p class="text-sm text-green" role="status">{vm.info}</p>
			{/if}

			<div class="flex flex-wrap gap-2">
				{#if !vm.enabled}
					<button
						type="button"
						class="ed-btn-primary min-h-10 px-4 text-sm gap-2"
						onclick={() => vm.enable()}
						disabled={vm.busy}
					>
						<i class="fa-solid fa-bell" aria-hidden="true"></i>
						<span>{vm.busy ? 'Memproses…' : 'Aktifkan notifikasi'}</span>
					</button>
				{:else}
					<button
						type="button"
						class="ed-btn-primary min-h-10 px-4 text-sm gap-2"
						onclick={() => vm.saveSchedule()}
						disabled={vm.busy}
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
