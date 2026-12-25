<script lang="ts">
	import { onMount } from 'svelte';
	import { Upcoming } from '../lib/agenda/upcoming.svelte';

	const vm = new Upcoming();
	onMount(() => vm.load());
</script>

<div class="grid gap-6 sm:grid-cols-2">
	<a
		href="/layanan/surat-pengantar"
		class="ed-well bg-paper-2 p-6 flex flex-col gap-3 no-underline hover:border-accent transition-colors"
	>
		<i class="fa-solid fa-file-lines text-xl text-accent" aria-hidden="true"></i>
		<h3 class="text-xl font-display font-semibold text-ink m-0">Surat pengantar</h3>
		<p class="text-sm text-muted m-0 flex-1">
			Ajukan surat pengantar RT/RW tanpa datang ke balai. Isi formulir, lalu hubungi pengurus.
		</p>
		<span class="ed-btn-primary min-h-11 px-4 text-sm gap-2 self-start">
			<span>Ajukan sekarang</span>
			<i class="fa-solid fa-arrow-right" aria-hidden="true"></i>
		</span>
	</a>

	<a
		href="/agenda"
		class="ed-well bg-paper-2 p-6 flex flex-col gap-3 no-underline hover:border-accent transition-colors"
	>
		<i class="fa-regular fa-calendar text-xl text-accent" aria-hidden="true"></i>
		<h3 class="text-xl font-display font-semibold text-ink m-0">Agenda padukuhan</h3>
		<p class="text-sm text-muted m-0 flex-1">
			{#if vm.loading}
				Memuat agenda…
			{:else if vm.next}
				Terdekat: {vm.when(vm.next)} — {vm.next.judul}{vm.more ? ` (+${vm.more} acara)` : ''}.
			{:else}
				Belum ada acara mendatang. Kalender warga ada di halaman agenda.
			{/if}
		</p>
		<span class="ed-btn-secondary min-h-11 px-4 text-sm gap-2 self-start">
			<span>Lihat kalender</span>
			<i class="fa-solid fa-arrow-right" aria-hidden="true"></i>
		</span>
	</a>
</div>
